package annotator

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

const (
	// These tag numbers come from the TIFF, EXIF, and GPS specifications.
	tiffTagMake             = 271
	tiffTagModel            = 272
	tiffTagDateTime         = 306
	tiffTagArtist           = 315
	tiffTagCopyright        = 33432
	tiffTagExifIFD          = 34665
	tiffTagGPSIFD           = 34853
	exifTagExposureTime     = 33434
	exifTagDateTimeOriginal = 36867
	gpsTagLatitudeRef       = 1
	gpsTagLatitude          = 2
	gpsTagLongitudeRef      = 3
	gpsTagLongitude         = 4
	maxTIFFMetadataEntries  = 4096
	maxTIFFMetadataBytes    = 1 << 20
)

// A TIFF directory entry stores small values inline and larger values by offset.
type tiffEntry struct {
	typeID uint16
	count  uint32
	value  [4]byte
}

type tiffMetadataReader struct {
	file      *os.File
	byteOrder binary.ByteOrder
	fileSize  uint64
}

// readTIFFMetadata follows the TIFF, EXIF, and GPS directories to fill fields
// that have standard tags. Unsupported or absent tags are left empty.
func readTIFFMetadata(path string) (Metadata, error) {
	file, err := os.Open(path)
	if err != nil {
		return Metadata{}, fmt.Errorf("open TIFF metadata: %w", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return Metadata{}, fmt.Errorf("inspect TIFF metadata: %w", err)
	}
	if info.Size() < 8 {
		return Metadata{}, errors.New("invalid TIFF metadata: file is shorter than its header")
	}

	reader := &tiffMetadataReader{file: file, fileSize: uint64(info.Size())}
	header := make([]byte, 8)
	if _, err := file.ReadAt(header, 0); err != nil {
		return Metadata{}, fmt.Errorf("read TIFF header: %w", err)
	}
	// TIFF can store multi-byte numbers in either little-endian or big-endian order.
	switch string(header[:2]) {
	case "II":
		reader.byteOrder = binary.LittleEndian
	case "MM":
		reader.byteOrder = binary.BigEndian
	default:
		return Metadata{}, errors.New("invalid TIFF metadata: unknown byte order")
	}
	switch reader.byteOrder.Uint16(header[2:4]) {
	case 42:
		// Classic TIFF uses a 32-bit offset to its first image directory.
	case 43:
		return Metadata{}, errors.New("BigTIFF metadata is not supported")
	default:
		return Metadata{}, errors.New("invalid TIFF metadata: invalid magic number")
	}

	// The first image directory holds the common tags and pointers to EXIF/GPS data.
	mainIFD, err := reader.readIFD(uint64(reader.byteOrder.Uint32(header[4:8])))
	if err != nil {
		return Metadata{}, fmt.Errorf("read TIFF image directory: %w", err)
	}

	metadata := Metadata{
		DateTime:  reader.stringValue(mainIFD[tiffTagDateTime]),
		Author:    reader.stringValue(mainIFD[tiffTagArtist]),
		Copyright: reader.stringValue(mainIFD[tiffTagCopyright]),
	}
	makeName := reader.stringValue(mainIFD[tiffTagMake])
	model := reader.stringValue(mainIFD[tiffTagModel])
	switch {
	case makeName != "" && model != "" && !strings.EqualFold(makeName, model):
		metadata.Instrument = makeName + " " + model
	case model != "":
		metadata.Instrument = model
	default:
		metadata.Instrument = makeName
	}

	if exifOffset, ok := reader.unsignedValue(mainIFD[tiffTagExifIFD]); ok && exifOffset != 0 {
		exifIFD, err := reader.readIFD(uint64(exifOffset))
		if err != nil {
			return Metadata{}, fmt.Errorf("read TIFF EXIF directory: %w", err)
		}
		if dateTime := reader.stringValue(exifIFD[exifTagDateTimeOriginal]); dateTime != "" {
			metadata.DateTime = dateTime
		}
		if seconds, ok := reader.rationalValue(exifIFD[exifTagExposureTime]); ok && seconds >= 0 && !math.IsInf(seconds, 0) && !math.IsNaN(seconds) {
			metadata.Exposure = strconv.FormatFloat(seconds, 'g', -1, 64) + " s"
		}
	}
	if gpsOffset, ok := reader.unsignedValue(mainIFD[tiffTagGPSIFD]); ok && gpsOffset != 0 {
		gpsIFD, err := reader.readIFD(uint64(gpsOffset))
		if err != nil {
			return Metadata{}, fmt.Errorf("read TIFF GPS directory: %w", err)
		}
		metadata.Location = reader.gpsLocation(gpsIFD)
	}
	return metadata, nil
}

// readIFD reads one TIFF directory after checking that its table fits in the file.
func (reader *tiffMetadataReader) readIFD(offset uint64) (map[uint16]tiffEntry, error) {
	var countBytes [2]byte
	if err := reader.readAt(countBytes[:], offset); err != nil {
		return nil, err
	}
	entryCount := reader.byteOrder.Uint16(countBytes[:])
	if entryCount > maxTIFFMetadataEntries {
		return nil, fmt.Errorf("directory has too many entries: %d", entryCount)
	}
	tableSize := uint64(entryCount)*12 + 4
	if offset > reader.fileSize || uint64(len(countBytes))+tableSize > reader.fileSize-offset {
		return nil, errors.New("directory extends beyond end of file")
	}

	entries := make(map[uint16]tiffEntry)
	for index := uint16(0); index < entryCount; index++ {
		var raw [12]byte
		entryOffset := offset + 2 + uint64(index)*12
		if err := reader.readAt(raw[:], entryOffset); err != nil {
			return nil, err
		}
		tag := reader.byteOrder.Uint16(raw[:2])
		if !isMetadataTag(tag) {
			continue
		}
		entries[tag] = tiffEntry{
			typeID: reader.byteOrder.Uint16(raw[2:4]),
			count:  reader.byteOrder.Uint32(raw[4:8]),
			value:  [4]byte{raw[8], raw[9], raw[10], raw[11]},
		}
	}
	return entries, nil
}

// readAt rejects offsets outside the file before asking the OS to read bytes.
func (reader *tiffMetadataReader) readAt(buffer []byte, offset uint64) error {
	if offset > reader.fileSize || uint64(len(buffer)) > reader.fileSize-offset {
		return errors.New("metadata value extends beyond end of file")
	}
	if _, err := reader.file.ReadAt(buffer, int64(offset)); err != nil {
		return err
	}
	return nil
}

// valueBytes reads a tag's bytes, whether they are stored inline or at an offset.
func (reader *tiffMetadataReader) valueBytes(entry tiffEntry) ([]byte, bool) {
	unitSize := tiffTypeSize(entry.typeID)
	if unitSize == 0 || entry.count == 0 || uint64(entry.count) > uint64(maxTIFFMetadataBytes)/unitSize {
		return nil, false
	}
	valueSize := uint64(entry.count) * unitSize
	if valueSize <= uint64(len(entry.value)) {
		return append([]byte(nil), entry.value[:valueSize]...), true
	}
	offset := uint64(reader.byteOrder.Uint32(entry.value[:]))
	value := make([]byte, int(valueSize))
	if err := reader.readAt(value, offset); err != nil {
		return nil, false
	}
	return value, true
}

// stringValue returns an ASCII tag, or an empty string for other TIFF types.
func (reader *tiffMetadataReader) stringValue(entry tiffEntry) string {
	if entry.typeID != 2 {
		return ""
	}
	value, ok := reader.valueBytes(entry)
	if !ok {
		return ""
	}
	return strings.TrimSpace(strings.TrimRight(string(value), "\x00"))
}

// unsignedValue reads a single unsigned SHORT or LONG value from a directory entry.
func (reader *tiffMetadataReader) unsignedValue(entry tiffEntry) (uint32, bool) {
	if entry.count != 1 {
		return 0, false
	}
	switch entry.typeID {
	case 3:
		return uint32(reader.byteOrder.Uint16(entry.value[:2])), true
	case 4:
		return reader.byteOrder.Uint32(entry.value[:]), true
	default:
		return 0, false
	}
}

// rationalValue decodes one TIFF RATIONAL, stored as numerator/denominator.
func (reader *tiffMetadataReader) rationalValue(entry tiffEntry) (float64, bool) {
	if entry.typeID != 5 || entry.count != 1 {
		return 0, false
	}
	value, ok := reader.valueBytes(entry)
	if !ok || len(value) != 8 {
		return 0, false
	}
	numerator := reader.byteOrder.Uint32(value[:4])
	denominator := reader.byteOrder.Uint32(value[4:])
	if denominator == 0 {
		return 0, false
	}
	return float64(numerator) / float64(denominator), true
}

// rationalValues decodes the three RATIONAL values used for GPS degrees,
// minutes, and seconds.
func (reader *tiffMetadataReader) rationalValues(entry tiffEntry) ([]float64, bool) {
	if entry.typeID != 5 || entry.count != 3 {
		return nil, false
	}
	value, ok := reader.valueBytes(entry)
	if !ok || len(value) != 24 {
		return nil, false
	}
	values := make([]float64, 3)
	for index := range values {
		offset := index * 8
		numerator := reader.byteOrder.Uint32(value[offset : offset+4])
		denominator := reader.byteOrder.Uint32(value[offset+4 : offset+8])
		if denominator == 0 {
			return nil, false
		}
		values[index] = float64(numerator) / float64(denominator)
	}
	return values, true
}

// gpsLocation converts TIFF GPS degrees/minutes/seconds and compass directions
// into a readable coordinate string.
func (reader *tiffMetadataReader) gpsLocation(entries map[uint16]tiffEntry) string {
	latitudeRef := strings.ToUpper(reader.stringValue(entries[gpsTagLatitudeRef]))
	longitudeRef := strings.ToUpper(reader.stringValue(entries[gpsTagLongitudeRef]))
	if (latitudeRef != "N" && latitudeRef != "S") || (longitudeRef != "E" && longitudeRef != "W") {
		return ""
	}
	latitudeParts, latitudeOK := reader.rationalValues(entries[gpsTagLatitude])
	longitudeParts, longitudeOK := reader.rationalValues(entries[gpsTagLongitude])
	if !latitudeOK || !longitudeOK {
		return ""
	}
	latitude := latitudeParts[0] + latitudeParts[1]/60 + latitudeParts[2]/3600
	longitude := longitudeParts[0] + longitudeParts[1]/60 + longitudeParts[2]/3600
	if latitudeParts[0] > 90 || latitudeParts[1] >= 60 || latitudeParts[2] >= 60 ||
		longitudeParts[0] > 180 || longitudeParts[1] >= 60 || longitudeParts[2] >= 60 {
		return ""
	}
	if latitudeRef == "S" {
		latitude = -latitude
	}
	if longitudeRef == "W" {
		longitude = -longitude
	}
	return fmt.Sprintf("%s %.6f, %s %.6f", latitudeRef, math.Abs(latitude), longitudeRef, math.Abs(longitude))
}

// tiffTypeSize reports the byte size of a TIFF value type, or zero if unknown.
func tiffTypeSize(typeID uint16) uint64 {
	switch typeID {
	case 1, 2, 6, 7:
		return 1
	case 3, 8:
		return 2
	case 4, 9, 11:
		return 4
	case 5, 10, 12:
		return 8
	default:
		return 0
	}
}

// isMetadataTag keeps the parser focused on tags used by Image Signer.
func isMetadataTag(tag uint16) bool {
	switch tag {
	case tiffTagMake, tiffTagModel, tiffTagDateTime, tiffTagArtist, tiffTagCopyright,
		tiffTagExifIFD, tiffTagGPSIFD, exifTagExposureTime, exifTagDateTimeOriginal,
		gpsTagLatitudeRef, gpsTagLatitude, gpsTagLongitudeRef, gpsTagLongitude:
		return true
	default:
		return false
	}
}
