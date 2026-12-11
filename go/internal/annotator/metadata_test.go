package annotator

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestReadFITSMetadata(t *testing.T) {
	path := filepath.Join(t.TempDir(), "source.fits")
	writeTestFITS(t, path, 12, 10, fmt.Sprintf("%-8s= '%s'", "LOCATION", "Observatory Test"))

	metadata, err := ReadMetadata(path)
	if err != nil {
		t.Fatal(err)
	}
	if metadata.DateTime != "2025-01-02T03:04:05" {
		t.Errorf("DateTime = %q", metadata.DateTime)
	}
	if metadata.Location != "Observatory Test" {
		t.Errorf("Location = %q", metadata.Location)
	}
	if metadata.Instrument != "Test Camera" {
		t.Errorf("Instrument = %q", metadata.Instrument)
	}
	if metadata.Exposure != "30 s" {
		t.Errorf("Exposure = %q", metadata.Exposure)
	}
	if metadata.Author != "Test Observer" {
		t.Errorf("Author = %q", metadata.Author)
	}
	if metadata.Copyright != "Copyright 2025" {
		t.Errorf("Copyright = %q", metadata.Copyright)
	}
}

func TestReadFITSMetadataFormatsStackExposure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stacked.fits")
	writeTestFITS(t, path, 12, 10,
		fmt.Sprintf("%-8s= %20d", "NSTACK", 9),
	)

	metadata, err := ReadMetadata(path)
	if err != nil {
		t.Fatal(err)
	}
	if metadata.Exposure != "9 subs of 30 seconds" {
		t.Errorf("Exposure = %q, want %q", metadata.Exposure, "9 subs of 30 seconds")
	}
}

func TestReadFITSMetadataWithoutEXPTIME(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing-exptime.fits")
	writeFITSWithoutEXPTIME(t, path, 12, 10)

	metadata, err := ReadMetadata(path)
	if err != nil {
		t.Fatal(err)
	}
	if metadata.Exposure != "" {
		t.Errorf("Exposure = %q, want empty when EXPTIME is missing", metadata.Exposure)
	}
}

func TestReadFITSMetadataUsesCoordinatesWhenPlaceNameIsMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "coordinates.fits")
	writeTestFITS(t, path, 12, 10,
		fmt.Sprintf("%-8s= %20s", "SITELAT", "34.5"),
		fmt.Sprintf("%-8s= %20s", "SITELONG", "-117.2"),
	)

	metadata, err := ReadMetadata(path)
	if err != nil {
		t.Fatal(err)
	}
	if metadata.Location != "34.5 deg lat, -117.2 deg lon" {
		t.Errorf("Location = %q", metadata.Location)
	}
}

func TestReadTIFFMetadata(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		byteOrder binary.ByteOrder
		marker    string
	}{
		{name: "little endian", byteOrder: binary.LittleEndian, marker: "II"},
		{name: "big endian", byteOrder: binary.BigEndian, marker: "MM"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "source.tif")
			writeTIFFMetadataFixture(t, path, testCase.byteOrder, testCase.marker)

			metadata, err := ReadMetadata(path)
			if err != nil {
				t.Fatal(err)
			}
			if metadata.DateTime != "2024:02:03 04:05:06" {
				t.Errorf("DateTime = %q", metadata.DateTime)
			}
			if metadata.Location != "N 19.500000, W 155.250000" {
				t.Errorf("Location = %q", metadata.Location)
			}
			if metadata.Instrument != "Optics Co Camera X" {
				t.Errorf("Instrument = %q", metadata.Instrument)
			}
			if metadata.Exposure != "0.03333333333333333 s" {
				t.Errorf("Exposure = %q", metadata.Exposure)
			}
			if metadata.Author != "Jane Astronomer" {
				t.Errorf("Author = %q", metadata.Author)
			}
			if metadata.Copyright != "Copyright 2024" {
				t.Errorf("Copyright = %q", metadata.Copyright)
			}
		})
	}
}

func writeFITSWithoutEXPTIME(t *testing.T, path string, width, height int) {
	t.Helper()
	cards := []string{
		fmt.Sprintf("%-8s= %20s", "SIMPLE", "T"),
		fmt.Sprintf("%-8s= %20d", "BITPIX", -64),
		fmt.Sprintf("%-8s= %20d", "NAXIS", 2),
		fmt.Sprintf("%-8s= %20d", "NAXIS1", width),
		fmt.Sprintf("%-8s= %20d", "NAXIS2", height),
		fmt.Sprintf("%-8s= %20d", "NSTACK", 9),
		fmt.Sprintf("%-8s", "END"),
	}
	var data bytes.Buffer
	for _, card := range cards {
		data.WriteString(fmt.Sprintf("%-80s", card))
	}
	for data.Len()%2880 != 0 {
		data.WriteByte(' ')
	}
	for range width * height {
		if err := binary.Write(&data, binary.BigEndian, float64(1)); err != nil {
			t.Fatal(err)
		}
	}
	for data.Len()%2880 != 0 {
		data.WriteByte(0)
	}
	if err := os.WriteFile(path, data.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeTIFFMetadataFixture(t *testing.T, path string, order binary.ByteOrder, marker string) {
	t.Helper()
	mainStrings := []struct {
		tag   uint16
		value string
	}{
		{tag: tiffTagDateTime, value: "2020:01:01 00:00:00"},
		{tag: tiffTagArtist, value: "Jane Astronomer"},
		{tag: tiffTagCopyright, value: "Copyright 2024"},
		{tag: tiffTagMake, value: "Optics Co"},
		{tag: tiffTagModel, value: "Camera X"},
	}

	const mainIFDOffset = 8
	mainIFDEnd := mainIFDOffset + 2 + 12*(len(mainStrings)+2) + 4
	mainPayloadOffset := mainIFDEnd
	payloadOffsets := make([]int, len(mainStrings))
	payloadSize := 0
	for index, entry := range mainStrings {
		payloadOffsets[index] = mainPayloadOffset + payloadSize
		payloadSize += len(entry.value) + 1
	}

	exifIFDOffset := mainPayloadOffset + payloadSize
	exifIFDEnd := exifIFDOffset + 2 + 2*12 + 4
	originalDate := append([]byte("2024:02:03 04:05:06"), 0)
	dateOffset := exifIFDEnd
	exposureOffset := dateOffset + len(originalDate)
	gpsIFDOffset := exposureOffset + 8
	gpsIFDEnd := gpsIFDOffset + 2 + 4*12 + 4
	gpsValuesOffset := gpsIFDEnd
	data := make([]byte, gpsValuesOffset+6*8)
	copy(data[:2], marker)
	order.PutUint16(data[2:4], 42)
	order.PutUint32(data[4:8], mainIFDOffset)

	writeEntry := func(offset int, tag, typeID uint16, count, value uint32) {
		order.PutUint16(data[offset:offset+2], tag)
		order.PutUint16(data[offset+2:offset+4], typeID)
		order.PutUint32(data[offset+4:offset+8], count)
		order.PutUint32(data[offset+8:offset+12], value)
	}
	order.PutUint16(data[mainIFDOffset:mainIFDOffset+2], uint16(len(mainStrings)+2))
	for index, entry := range mainStrings {
		entryOffset := mainIFDOffset + 2 + index*12
		value := append([]byte(entry.value), 0)
		writeEntry(entryOffset, entry.tag, 2, uint32(len(value)), uint32(payloadOffsets[index]))
		copy(data[payloadOffsets[index]:], value)
	}
	exifPointerOffset := mainIFDOffset + 2 + len(mainStrings)*12
	writeEntry(exifPointerOffset, tiffTagExifIFD, 4, 1, uint32(exifIFDOffset))
	gpsPointerOffset := exifPointerOffset + 12
	writeEntry(gpsPointerOffset, tiffTagGPSIFD, 4, 1, uint32(gpsIFDOffset))

	order.PutUint16(data[exifIFDOffset:exifIFDOffset+2], 2)
	writeEntry(exifIFDOffset+2, exifTagDateTimeOriginal, 2, uint32(len(originalDate)), uint32(dateOffset))
	writeEntry(exifIFDOffset+14, exifTagExposureTime, 5, 1, uint32(exposureOffset))
	copy(data[dateOffset:], originalDate)
	order.PutUint32(data[exposureOffset:exposureOffset+4], 1)
	order.PutUint32(data[exposureOffset+4:exposureOffset+8], 30)

	order.PutUint16(data[gpsIFDOffset:gpsIFDOffset+2], 4)
	writeEntry(gpsIFDOffset+2, gpsTagLatitudeRef, 2, 2, 0)
	copy(data[gpsIFDOffset+10:gpsIFDOffset+12], []byte{'N', 0})
	writeEntry(gpsIFDOffset+14, gpsTagLatitude, 5, 3, uint32(gpsValuesOffset))
	writeEntry(gpsIFDOffset+26, gpsTagLongitudeRef, 2, 2, 0)
	copy(data[gpsIFDOffset+34:gpsIFDOffset+36], []byte{'W', 0})
	writeEntry(gpsIFDOffset+38, gpsTagLongitude, 5, 3, uint32(gpsValuesOffset+24))
	for index, coordinate := range []uint32{19, 30, 0, 155, 15, 0} {
		order.PutUint32(data[gpsValuesOffset+index*8:gpsValuesOffset+index*8+4], coordinate)
		order.PutUint32(data[gpsValuesOffset+index*8+4:gpsValuesOffset+index*8+8], 1)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReadMetadataRejectsInvalidTIFF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.tif")
	if err := os.WriteFile(path, []byte("not a TIFF"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadMetadata(path); err == nil {
		t.Fatal("expected invalid TIFF metadata to fail")
	}
}

func TestReadFITSMetadataHandlesStringTypedEXPTIME(t *testing.T) {
	// Some FITS writers store EXPTIME as a quoted string keyword rather than a
	// bare numeric. Both image_signer_read_exposure_key and image_signer_read_double_key
	// must fall back to TSTRING parsing in that case.
	path := filepath.Join(t.TempDir(), "string-exptime.fits")
	writeTestFITSWithStringEXPTIME(t, path, 12, 10)

	metadata, err := ReadMetadata(path)
	if err != nil {
		t.Fatal(err)
	}
	if metadata.Exposure != "120 s" {
		t.Errorf("Exposure = %q, want %q", metadata.Exposure, "120 s")
	}
}

// writeTestFITSWithStringEXPTIME creates a FITS file where EXPTIME is stored as
// a quoted string value (e.g. '120') rather than a bare float.
func writeTestFITSWithStringEXPTIME(t *testing.T, path string, width, height int) {
	t.Helper()
	var data bytes.Buffer
	cards := []string{
		fmt.Sprintf("%-8s= %20s", "SIMPLE", "T"),
		fmt.Sprintf("%-8s= %20d", "BITPIX", -64),
		fmt.Sprintf("%-8s= %20d", "NAXIS", 2),
		fmt.Sprintf("%-8s= %20d", "NAXIS1", width),
		fmt.Sprintf("%-8s= %20d", "NAXIS2", height),
		// EXPTIME as a quoted string, as written by some acquisition software.
		fmt.Sprintf("%-8s= '%-8s'", "EXPTIME", "120"),
		fmt.Sprintf("%-8s", "END"),
	}
	for _, card := range cards {
		data.WriteString(fmt.Sprintf("%-80s", card))
	}
	for data.Len()%2880 != 0 {
		data.WriteByte(' ')
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if err := binary.Write(&data, binary.BigEndian, float64(1+x+y)); err != nil {
				t.Fatal(err)
			}
		}
	}
	for data.Len()%2880 != 0 {
		data.WriteByte(0)
	}
	if err := os.WriteFile(path, data.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

