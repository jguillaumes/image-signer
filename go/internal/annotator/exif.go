package annotator

// exif.go owns EXIF metadata extraction, synthesis, and injection.
//
// Flow:
//   1. extractExifBlob(inputPath) → *exifBlob    (read raw EXIF from input)
//   2. synthesiseFITSExif(meta, numeric) → *exifBlob  (build from FITS headers)
//   3. mergeMetadataIntoExif(blob, meta)          (overwrite user-visible tags)
//   4. injectExifIntoJPEG / injectExifIntoTIFF / injectExifIntoPNG (write)
//
// The exifBlob carries both the original raw IFD chain (for verbatim tag
// preservation) and a mutable IfdBuilder chain for tag updates. When a source
// has no EXIF the blob is nil and writers skip injection silently.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"os"
	"strings"
	"time"

	exif "github.com/dsoprea/go-exif/v3"
	exifcommon "github.com/dsoprea/go-exif/v3/common"
)

// exifBlob holds a parsed and mutable EXIF IFD builder chain plus the byte
// order of the original data.
type exifBlob struct {
	rootIb    *exif.IfdBuilder
	byteOrder binary.ByteOrder
}

// ----------------------------------------------------------------------------
// Extraction
// ----------------------------------------------------------------------------

// extractExifBlob reads the raw EXIF from a JPEG or TIFF file and returns a
// mutable blob ready for tag updates. Returns nil without error when no EXIF
// is present.
func extractExifBlob(path string) (*exifBlob, error) {
	format, err := imageFormat(path)
	if err != nil {
		return nil, err
	}
	switch format {
	case "jpeg":
		return extractJPEGExif(path)
	case "tiff":
		return extractTIFFExif(path)
	default:
		// FITS has no embedded EXIF; caller synthesises it instead.
		return nil, nil
	}
}

func extractJPEGExif(path string) (*exifBlob, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read JPEG for EXIF: %w", err)
	}
	rawExif, err := exif.SearchAndExtractExif(data)
	if err != nil {
		if errors.Is(err, exif.ErrNoExif) {
			return nil, nil
		}
		return nil, fmt.Errorf("extract JPEG EXIF: %w", err)
	}
	return parseRawExif(rawExif)
}

func extractTIFFExif(path string) (*exifBlob, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read TIFF for EXIF: %w", err)
	}
	// TIFF files are themselves an IFD structure; EXIF lives at IFD0.
	rawExif, err := exif.SearchAndExtractExif(data)
	if err != nil {
		if errors.Is(err, exif.ErrNoExif) {
			return nil, nil
		}
		return nil, fmt.Errorf("extract TIFF EXIF: %w", err)
	}
	return parseRawExif(rawExif)
}

func parseRawExif(rawExif []byte) (*exifBlob, error) {
	im, err := exifcommon.NewIfdMappingWithStandard()
	if err != nil {
		return nil, fmt.Errorf("create IFD mapping: %w", err)
	}
	ti := exif.NewTagIndex()
	if err := exif.LoadStandardTags(ti); err != nil {
		return nil, fmt.Errorf("load EXIF tag index: %w", err)
	}
	eh, index, err := exif.Collect(im, ti, rawExif)
	if err != nil {
		if errors.Is(err, exif.ErrNoExif) {
			return nil, nil
		}
		return nil, fmt.Errorf("parse EXIF: %w", err)
	}
	rootIb, err := copyIfdBuilder(index.RootIfd, rawExif, im, ti)
	if err != nil {
		return nil, fmt.Errorf("copy EXIF IFD chain: %w", err)
	}
	return &exifBlob{rootIb: rootIb, byteOrder: eh.ByteOrder}, nil
}

func copyIfdBuilder(ifd *exif.Ifd, rawExif []byte, mapping *exifcommon.IfdMapping, tagIndex *exif.TagIndex) (*exif.IfdBuilder, error) {
	if ifd == nil {
		return nil, errors.New("EXIF has no root IFD")
	}

	builder := exif.NewIfdBuilder(mapping, tagIndex, ifd.IfdIdentity(), ifd.ByteOrder())

	thumbnail, err := ifd.Thumbnail()
	if err == nil {
		if err := builder.SetThumbnail(thumbnail); err != nil {
			return nil, fmt.Errorf("copy thumbnail: %w", err)
		}
	} else if !errors.Is(err, exif.ErrNoThumbnail) {
		return nil, fmt.Errorf("read thumbnail: %w", err)
	}

	childrenByTagIndex := make(map[int]*exif.Ifd, len(ifd.Children()))
	for _, child := range ifd.Children() {
		childrenByTagIndex[child.ParentTagIndex()] = child
	}

	for index, entry := range ifd.Entries() {
		if entry.IsThumbnailOffset() || entry.IsThumbnailSize() {
			continue
		}

		if entry.ChildIfdPath() != "" {
			child := childrenByTagIndex[index]
			if child == nil {
				return nil, fmt.Errorf("missing child IFD for tag 0x%04x at %s", entry.TagId(), entry.IfdPath())
			}
			childBuilder, err := copyIfdBuilder(child, rawExif, mapping, tagIndex)
			if err != nil {
				return nil, fmt.Errorf("copy child IFD for tag 0x%04x: %w", entry.TagId(), err)
			}
			if err := builder.AddChildIb(childBuilder); err != nil {
				return nil, fmt.Errorf("add child IFD for tag 0x%04x: %w", entry.TagId(), err)
			}
			continue
		}

		var rawValue []byte
		if entry.TagType() == exifcommon.TypeUndefined {
			rawValue, err = rawUndefinedTagBytes(rawExif, ifd, index, entry)
		} else {
			rawValue, err = entry.GetRawBytes()
		}
		if err != nil {
			return nil, fmt.Errorf("read raw value for tag 0x%04x at %s: %w", entry.TagId(), entry.IfdPath(), err)
		}

		tag := exif.NewBuilderTag(
			ifd.IfdIdentity().UnindexedString(),
			entry.TagId(),
			entry.TagType(),
			exif.NewIfdBuilderTagValueFromBytes(rawValue),
			ifd.ByteOrder(),
		)
		if err := builder.Add(tag); err != nil {
			return nil, fmt.Errorf("copy tag 0x%04x at %s: %w", entry.TagId(), entry.IfdPath(), err)
		}
	}

	if nextIfd := ifd.NextIfd(); nextIfd != nil {
		nextBuilder, err := copyIfdBuilder(nextIfd, rawExif, mapping, tagIndex)
		if err != nil {
			return nil, fmt.Errorf("copy next IFD: %w", err)
		}
		if err := builder.SetNextIb(nextBuilder); err != nil {
			return nil, fmt.Errorf("link next IFD: %w", err)
		}
	}

	return builder, nil
}

func rawUndefinedTagBytes(rawExif []byte, ifd *exif.Ifd, index int, entry *exif.IfdTagEntry) ([]byte, error) {
	const (
		ifdEntrySize = 12
		ifdEntryHead = 2
		valueField   = 8
		valueFieldSz = 4
	)
	entryOffset := uint64(ifd.Offset()) + ifdEntryHead + uint64(index)*ifdEntrySize
	if entryOffset+ifdEntrySize > uint64(len(rawExif)) {
		return nil, errors.New("IFD entry extends beyond EXIF data")
	}
	rawEntry := rawExif[int(entryOffset):int(entryOffset+ifdEntrySize)]
	byteOrder := ifd.ByteOrder()
	if byteOrder.Uint16(rawEntry[:2]) != entry.TagId() ||
		byteOrder.Uint16(rawEntry[2:4]) != uint16(exifcommon.TypeUndefined) ||
		byteOrder.Uint32(rawEntry[4:8]) != entry.UnitCount() {
		return nil, errors.New("IFD entry does not match parsed undefined tag")
	}

	valueSize := uint64(entry.UnitCount())
	if valueSize <= valueFieldSz {
		return append([]byte(nil), rawEntry[valueField:valueField+int(valueSize)]...), nil
	}

	valueOffset := uint64(byteOrder.Uint32(rawEntry[valueField : valueField+valueFieldSz]))
	if valueOffset > uint64(len(rawExif)) || valueSize > uint64(len(rawExif))-valueOffset {
		return nil, errors.New("undefined tag value extends beyond EXIF data")
	}
	return append([]byte(nil), rawExif[int(valueOffset):int(valueOffset+valueSize)]...), nil
}

// ----------------------------------------------------------------------------
// Synthesis from FITS headers
// ----------------------------------------------------------------------------

// synthesiseFITSExif builds an exifBlob from FITS metadata.
// meta holds the human-readable fields (some may have been overridden by the
// user); numeric holds the raw values needed for EXIF rational encoding.
// The resulting blob is then passed through mergeMetadataIntoExif so that
// user-visible tags reflect the final Config.Metadata values.
func synthesiseFITSExif(numeric fitsNumericData) (*exifBlob, error) {
	im, err := exifcommon.NewIfdMappingWithStandard()
	if err != nil {
		return nil, fmt.Errorf("create IFD mapping for FITS EXIF: %w", err)
	}
	ti := exif.NewTagIndex()
	if err := exif.LoadStandardTags(ti); err != nil {
		return nil, fmt.Errorf("load EXIF tag index for FITS: %w", err)
	}
	rootIb := exif.NewIfdBuilder(im, ti, exifcommon.IfdStandardIfdIdentity, binary.BigEndian)

	// Exposure: total = nStack × expTime (or expTime alone).
	if totalSecs, ok := numeric.totalExposureSeconds(); ok && totalSecs > 0 {
		// Encode as a rational with microsecond precision.
		num, den := floatToRational(totalSecs)
		if err := rootIb.AddStandardWithName("ExposureTime", []exifcommon.Rational{{Numerator: num, Denominator: den}}); err != nil {
			return nil, fmt.Errorf("set FITS ExposureTime: %w", err)
		}
	}

	// GPS coordinates.
	if numeric.hasLatitude || numeric.hasLongitude {
		gpsIb, err := exif.GetOrCreateIbFromRootIb(rootIb, "IFD/GPSInfo")
		if err != nil {
			return nil, fmt.Errorf("create GPS IFD for FITS: %w", err)
		}
		if numeric.hasLatitude {
			if err := setGPSCoordinate(gpsIb, numeric.latitude, true); err != nil {
				return nil, err
			}
		}
		if numeric.hasLongitude {
			if err := setGPSCoordinate(gpsIb, numeric.longitude, false); err != nil {
				return nil, err
			}
		}
	}

	return &exifBlob{rootIb: rootIb, byteOrder: binary.BigEndian}, nil
}

// ----------------------------------------------------------------------------
// Merge user metadata into the blob
// ----------------------------------------------------------------------------

// mergeMetadataIntoExif overwrites the user-visible EXIF string tags with the
// final values from meta. Non-empty meta fields always win; empty fields leave
// existing tags untouched. All other EXIF tags are preserved verbatim.
func mergeMetadataIntoExif(blob *exifBlob, meta Metadata) error {
	if blob == nil {
		return nil
	}
	ib := blob.rootIb
	type stringTag struct {
		name  string
		value string
	}
	tags := []stringTag{
		{"Artist", meta.Author},
		{"Copyright", meta.Copyright},
	}
	// ImageDescription gets the title if present.
	if title := strings.TrimSpace(meta.Title); title != "" {
		tags = append(tags, stringTag{"ImageDescription", title})
	}
	// Software gets the instrument if present (best available fit in EXIF).
	if instr := strings.TrimSpace(meta.Instrument); instr != "" {
		tags = append(tags, stringTag{"Model", instr})
	}
	for _, tag := range tags {
		if strings.TrimSpace(tag.value) == "" {
			continue
		}
		if err := setOrReplaceStringTag(ib, tag.name, tag.value); err != nil {
			return err
		}
	}

	// DateTimeOriginal in the Exif sub-IFD.
	if dt := strings.TrimSpace(meta.DateTime); dt != "" {
		exifIb, err := exif.GetOrCreateIbFromRootIb(ib, "IFD/Exif")
		if err != nil {
			return fmt.Errorf("get Exif sub-IFD: %w", err)
		}
		exifTime := normaliseExifDateTime(dt)
		if err := setOrReplaceStringTagInIb(exifIb, "DateTimeOriginal", exifTime); err != nil {
			return err
		}
		if err := setOrReplaceStringTagInIb(exifIb, "DateTimeDigitized", exifTime); err != nil {
			return err
		}
	}
	return nil
}

// ----------------------------------------------------------------------------
// Injection into output formats
// ----------------------------------------------------------------------------

// serialiseExif encodes the IFD builder chain to raw EXIF bytes (without the
// "Exif\x00\x00" APP1 header prefix — that is added by the JPEG injector).
func serialiseExif(blob *exifBlob) ([]byte, error) {
	ibe := exif.NewIfdByteEncoder()
	raw, err := ibe.EncodeToExif(blob.rootIb)
	if err != nil {
		return nil, fmt.Errorf("encode EXIF: %w", err)
	}
	return raw, nil
}

// injectExifIntoJPEG writes a JPEG image to w with an APP1/EXIF segment
// prepended after the SOI marker. If blob is nil the image is written without
// EXIF. encode fills a *bytes.Buffer with an ordinary JFIF JPEG.
func injectExifIntoJPEG(w io.Writer, blob *exifBlob, encode func(*bytes.Buffer) error) error {
	// encode() writes a standard JFIF JPEG to a buffer; we then splice the
	// APP1 marker in after the SOI.
	var buf bytes.Buffer
	if err := encode(&buf); err != nil {
		return err
	}
	if blob == nil {
		_, err := w.Write(buf.Bytes())
		return err
	}

	raw, err := serialiseExif(blob)
	if err != nil {
		return err
	}

	// JPEG structure: FF D8 (SOI) [APP0 / APP1 ...] image data
	// We insert our APP1 immediately after the SOI bytes.
	jpegBytes := buf.Bytes()
	if len(jpegBytes) < 2 || jpegBytes[0] != 0xFF || jpegBytes[1] != 0xD8 {
		return errors.New("encoded JPEG does not begin with SOI marker")
	}

	// Build APP1 segment: FF E1, 2-byte length (including length field, excluding marker),
	// "Exif\x00\x00", raw EXIF bytes.
	const exifHeader = "Exif\x00\x00"
	app1Length := 2 + len(exifHeader) + len(raw) // length field + header + data
	if app1Length > 0xFFFF {
		return errors.New("EXIF data is too large for a JPEG APP1 segment")
	}
	app1 := make([]byte, 2+2+len(exifHeader)+len(raw))
	app1[0] = 0xFF
	app1[1] = 0xE1
	binary.BigEndian.PutUint16(app1[2:4], uint16(app1Length))
	copy(app1[4:], exifHeader)
	copy(app1[4+len(exifHeader):], raw)

	// Write: SOI + APP1 + rest of JPEG (skipping any existing APP0/APP1).
	if _, err := w.Write(jpegBytes[:2]); err != nil {
		return err
	}
	if _, err := w.Write(app1); err != nil {
		return err
	}
	// Skip any existing APP0 (FF E0) or APP1 (FF E1) segments that the
	// standard encoder may have written.
	rest := jpegBytes[2:]
	for len(rest) >= 4 && rest[0] == 0xFF && (rest[1] == 0xE0 || rest[1] == 0xE1) {
		segLen := int(binary.BigEndian.Uint16(rest[2:4]))
		if segLen < 2 || 2+segLen > len(rest) {
			break
		}
		rest = rest[2+segLen:]
	}
	_, err = w.Write(rest)
	return err
}

// injectExifIntoPNG writes a PNG image with an eXIf chunk carrying the EXIF
// data. The eXIf chunk is inserted immediately after the IHDR chunk per the
// PNG 1.6 specification. If blob is nil the image is written without EXIF.
func injectExifIntoPNG(w io.Writer, encode func(*bytes.Buffer) error, blob *exifBlob) error {
	var buf bytes.Buffer
	if err := encode(&buf); err != nil {
		return err
	}
	if blob == nil {
		_, err := w.Write(buf.Bytes())
		return err
	}
	raw, err := serialiseExif(blob)
	if err != nil {
		return err
	}

	pngBytes := buf.Bytes()
	const pngSig = 8         // 8-byte PNG signature
	const chunkHeaderLen = 8 // 4-byte length + 4-byte type
	const chunkCRCLen = 4

	if len(pngBytes) < pngSig+chunkHeaderLen+chunkCRCLen {
		return errors.New("encoded PNG is too short to inject EXIF")
	}

	// Build eXIf chunk: length (4 bytes BE) + "eXIf" + raw EXIF + CRC32.
	exifChunk := buildPNGChunk([]byte("eXIf"), raw)

	// Write: PNG signature + IHDR chunk + eXIf chunk + rest.
	ihdrLen := int(binary.BigEndian.Uint32(pngBytes[pngSig : pngSig+4]))
	ihdrEnd := pngSig + chunkHeaderLen + ihdrLen + chunkCRCLen

	if _, err := w.Write(pngBytes[:ihdrEnd]); err != nil {
		return err
	}
	if _, err := w.Write(exifChunk); err != nil {
		return err
	}
	_, err = w.Write(pngBytes[ihdrEnd:])
	return err
}

// injectExifIntoTIFF writes a TIFF file from an already-encoded TIFF byte
// slice, re-encoding with the EXIF IFD attached. Because golang.org/x/image/tiff
// has no EXIF write API we append the EXIF sub-IFD to the main IFD0 chain.
// If blob is nil the bytes are written unchanged.
func injectExifIntoTIFF(w io.Writer, tiffBytes []byte, blob *exifBlob) error {
	if blob == nil {
		_, err := w.Write(tiffBytes)
		return err
	}
	// Encode the EXIF IFD chain to raw bytes.
	raw, err := serialiseExif(blob)
	if err != nil {
		return err
	}
	// Append the EXIF payload after the existing TIFF data and record its
	// offset in a new IFD0 ExifIFD pointer tag (0x8769).
	// This is a minimal append approach: safe because we always write a fresh
	// annotated file (not patching in place).
	exifOffset := uint32(len(tiffBytes))

	// Determine byte order from TIFF header.
	if len(tiffBytes) < 4 {
		return errors.New("TIFF data too short to determine byte order")
	}
	var order binary.ByteOrder
	switch string(tiffBytes[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return errors.New("cannot determine TIFF byte order for EXIF injection")
	}

	// Locate IFD0 offset from TIFF header bytes 4-8.
	ifd0Offset := order.Uint32(tiffBytes[4:8])
	if int(ifd0Offset)+2 > len(tiffBytes) {
		return errors.New("TIFF IFD0 offset out of range")
	}
	entryCount := int(order.Uint16(tiffBytes[ifd0Offset : ifd0Offset+2]))
	const ifdEntrySize = 12

	// Check whether ExifIFD pointer (0x8769) already exists; if so skip.
	const exifIFDTag = uint16(0x8769)
	for i := 0; i < entryCount; i++ {
		entryOff := int(ifd0Offset) + 2 + i*ifdEntrySize
		if order.Uint16(tiffBytes[entryOff:entryOff+2]) == exifIFDTag {
			// Already has EXIF; write unchanged to preserve existing data.
			_, err := w.Write(tiffBytes)
			return err
		}
	}

	// Build the new IFD entry for the ExifIFD pointer.
	newEntry := make([]byte, ifdEntrySize)
	order.PutUint16(newEntry[0:2], exifIFDTag)
	order.PutUint16(newEntry[2:4], 4)                            // type LONG
	order.PutUint32(newEntry[4:8], 1)                            // count 1
	order.PutUint32(newEntry[8:12], exifOffset+uint32(len(raw))) // value = offset to EXIF payload
	// The EXIF payload starts right after tiffBytes; the entry points to that.
	order.PutUint32(newEntry[8:12], exifOffset)

	// Reconstruct IFD0: bump entry count, insert new entry (sorted by tag),
	// rewrite next-IFD offset.
	newEntryCount := make([]byte, 2)
	order.PutUint16(newEntryCount, uint16(entryCount+1))

	var out bytes.Buffer
	out.Write(tiffBytes[:ifd0Offset])
	out.Write(newEntryCount)
	// Copy existing IFD entries, inserting new entry in sorted position.
	inserted := false
	for i := 0; i < entryCount; i++ {
		entryOff := int(ifd0Offset) + 2 + i*ifdEntrySize
		tagID := order.Uint16(tiffBytes[entryOff : entryOff+2])
		if !inserted && tagID > exifIFDTag {
			out.Write(newEntry)
			inserted = true
		}
		out.Write(tiffBytes[entryOff : entryOff+ifdEntrySize])
	}
	if !inserted {
		out.Write(newEntry)
	}
	// Copy next-IFD offset and everything after IFD0.
	out.Write(tiffBytes[ifd0End(ifd0Offset, entryCount):])
	// Append raw EXIF payload.
	out.Write(raw)
	_, err = w.Write(out.Bytes())
	return err
}

// ifd0End returns the byte offset just past the IFD0 next-IFD pointer.
func ifd0End(ifd0Offset uint32, entryCount int) int {
	return int(ifd0Offset) + 2 + entryCount*12 + 4
}

// ----------------------------------------------------------------------------
// JPEG metadata reading
// ----------------------------------------------------------------------------

// readJPEGMetadata extracts EXIF tags from a JPEG file and maps them to Metadata.
func readJPEGMetadata(path string) (Metadata, error) {
	blob, err := extractJPEGExif(path)
	if err != nil || blob == nil {
		return Metadata{}, err
	}
	return exifBlobToMetadata(blob)
}

// exifBlobToMetadata maps EXIF IFD tags to the Metadata struct fields.
func exifBlobToMetadata(blob *exifBlob) (Metadata, error) {
	var meta Metadata

	// Encode to raw bytes, then re-parse with GetFlatExifData for easy iteration.
	raw, err := serialiseExif(blob)
	if err != nil {
		return meta, err
	}
	tags, _, err := exif.GetFlatExifData(raw, nil)
	if err != nil {
		return meta, fmt.Errorf("read EXIF tags: %w", err)
	}
	for _, tag := range tags {
		switch tag.TagName {
		case "Artist":
			meta.Author = strings.TrimSpace(fmt.Sprintf("%v", tag.Value))
		case "Copyright":
			meta.Copyright = strings.TrimSpace(fmt.Sprintf("%v", tag.Value))
		case "ImageDescription":
			meta.Title = strings.TrimSpace(fmt.Sprintf("%v", tag.Value))
		case "Model":
			meta.Instrument = strings.TrimSpace(fmt.Sprintf("%v", tag.Value))
		case "DateTimeOriginal":
			meta.DateTime = strings.TrimSpace(fmt.Sprintf("%v", tag.Value))
		case "ExposureTime":
			meta.Exposure = formatExifExposure(tag.Value)
		case "GPSLatitude", "GPSLongitude":
			// Handled below once both ref and value are seen.
		}
	}
	// Extract GPS as a combined location string.
	meta.Location = extractGPSLocation(tags)
	return meta, nil
}

// ----------------------------------------------------------------------------
// Helpers
// ----------------------------------------------------------------------------

// setOrReplaceStringTag deletes any existing tag with the given name and adds
// the new value. go-exif's IfdBuilder.SetStandard does not exist; we must
// delete then add.
func setOrReplaceStringTag(ib *exif.IfdBuilder, name, value string) error {
	return setOrReplaceStringTagInIb(ib, name, value)
}

func setOrReplaceStringTagInIb(ib *exif.IfdBuilder, name, value string) error {
	// FindTagWithName returns an error when the tag is absent; ignore it.
	_, findErr := ib.FindTagWithName(name)
	if findErr == nil {
		// Delete all copies before re-adding.
		ti := exif.NewTagIndex()
		_ = exif.LoadStandardTags(ti)
		ii := ib.IfdIdentity()
		indexedTag, lookupErr := ti.GetWithName(ii, name)
		if lookupErr == nil {
			_, _ = ib.DeleteAll(indexedTag.Id)
		}
	}
	return ib.AddStandardWithName(name, value)
}

// floatToRational converts a floating-point number to a Rational with
// microsecond precision (denominator up to 1,000,000).
func floatToRational(f float64) (uint32, uint32) {
	if f <= 0 {
		return 0, 1
	}
	const maxDen = 1_000_000
	for den := uint32(1); den <= maxDen; den *= 10 {
		num := uint32(math.Round(f * float64(den)))
		if math.Abs(float64(num)/float64(den)-f) < 1e-9 {
			return num, den
		}
	}
	return uint32(math.Round(f * float64(maxDen))), maxDen
}

// setGPSCoordinate writes latitude or longitude DMS rationals and the
// corresponding Ref tag into a GPS sub-IFD builder.
func setGPSCoordinate(gpsIb *exif.IfdBuilder, degrees float64, isLatitude bool) error {
	abs := degrees
	if abs < 0 {
		abs = -abs
	}
	d := math.Floor(abs)
	m := math.Floor((abs - d) * 60)
	s := (abs - d - m/60) * 3600

	dms := []exifcommon.Rational{
		{Numerator: uint32(d), Denominator: 1},
		{Numerator: uint32(m), Denominator: 1},
		{Numerator: uint32(math.Round(s * 1000)), Denominator: 1000},
	}

	if isLatitude {
		ref := "N"
		if degrees < 0 {
			ref = "S"
		}
		if err := gpsIb.AddStandardWithName("GPSLatitudeRef", ref); err != nil {
			return fmt.Errorf("set GPSLatitudeRef: %w", err)
		}
		if err := gpsIb.AddStandardWithName("GPSLatitude", dms); err != nil {
			return fmt.Errorf("set GPSLatitude: %w", err)
		}
	} else {
		ref := "E"
		if degrees < 0 {
			ref = "W"
		}
		if err := gpsIb.AddStandardWithName("GPSLongitudeRef", ref); err != nil {
			return fmt.Errorf("set GPSLongitudeRef: %w", err)
		}
		if err := gpsIb.AddStandardWithName("GPSLongitude", dms); err != nil {
			return fmt.Errorf("set GPSLongitude: %w", err)
		}
	}
	return nil
}

// normaliseExifDateTime converts common datetime string formats to the EXIF
// canonical form "YYYY:MM:DD HH:MM:SS".
func normaliseExifDateTime(dt string) string {
	formats := []string{
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006:01:02 15:04:05",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, dt); err == nil {
			return t.Format("2006:01:02 15:04:05")
		}
	}
	return dt // return as-is if no format matched
}

// formatExifExposure formats an EXIF ExposureTime rational value as a human string.
func formatExifExposure(value interface{}) string {
	switch v := value.(type) {
	case []exifcommon.Rational:
		if len(v) == 0 || v[0].Denominator == 0 {
			return ""
		}
		secs := float64(v[0].Numerator) / float64(v[0].Denominator)
		if secs >= 1 {
			return fmt.Sprintf("%.6g s", secs)
		}
		return fmt.Sprintf("1/%d s", uint32(math.Round(float64(v[0].Denominator)/float64(v[0].Numerator))))
	}
	return fmt.Sprintf("%v", value)
}

// buildPNGChunk constructs a PNG chunk: 4-byte length + chunkType + data + CRC32.
func buildPNGChunk(chunkType, data []byte) []byte {
	crcVal := crc32.ChecksumIEEE(append(chunkType, data...))
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(data)))
	crcBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(crcBytes, crcVal)
	chunk := make([]byte, 0, 4+len(chunkType)+len(data)+4)
	chunk = append(chunk, length...)
	chunk = append(chunk, chunkType...)
	chunk = append(chunk, data...)
	chunk = append(chunk, crcBytes...)
	return chunk
}

// extractGPSLocation builds a human-readable location string from EXIF GPS tags.
func extractGPSLocation(tags []exif.ExifTag) string {
	var latRef, lonRef string
	var lat, lon []exifcommon.Rational
	for _, tag := range tags {
		switch tag.TagName {
		case "GPSLatitudeRef":
			latRef = fmt.Sprintf("%v", tag.Value)
		case "GPSLongitudeRef":
			lonRef = fmt.Sprintf("%v", tag.Value)
		case "GPSLatitude":
			if v, ok := tag.Value.([]exifcommon.Rational); ok {
				lat = v
			}
		case "GPSLongitude":
			if v, ok := tag.Value.([]exifcommon.Rational); ok {
				lon = v
			}
		}
	}
	latDeg := rationalsToDegrees(lat)
	lonDeg := rationalsToDegrees(lon)
	if lat == nil && lon == nil {
		return ""
	}
	var parts []string
	if lat != nil && latRef != "" {
		parts = append(parts, fmt.Sprintf("%s %f", latRef, latDeg))
	}
	if lon != nil && lonRef != "" {
		parts = append(parts, fmt.Sprintf("%s %f", lonRef, lonDeg))
	}
	return strings.Join(parts, ", ")
}

func rationalsToDegrees(rats []exifcommon.Rational) float64 {
	if len(rats) < 3 {
		return 0
	}
	d := float64(rats[0].Numerator) / float64(rats[0].Denominator)
	m := float64(rats[1].Numerator) / float64(rats[1].Denominator)
	s := float64(rats[2].Numerator) / float64(rats[2].Denominator)
	return d + m/60 + s/3600
}
