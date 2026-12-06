package annotator

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestReadFITSMetadata(t *testing.T) {
	path := filepath.Join(t.TempDir(), "source.fits")
	writeTestFITS(t, path, 12, 10)

	metadata, err := ReadMetadata(path)
	if err != nil {
		t.Fatal(err)
	}
	if metadata.DateTime != "2025-01-02T03:04:05" {
		t.Errorf("DateTime = %q", metadata.DateTime)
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
	mainIFDEnd := mainIFDOffset + 2 + 12*(len(mainStrings)+1) + 4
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
	data := make([]byte, exposureOffset+8)
	copy(data[:2], marker)
	order.PutUint16(data[2:4], 42)
	order.PutUint32(data[4:8], mainIFDOffset)

	writeEntry := func(offset int, tag, typeID uint16, count, value uint32) {
		order.PutUint16(data[offset:offset+2], tag)
		order.PutUint16(data[offset+2:offset+4], typeID)
		order.PutUint32(data[offset+4:offset+8], count)
		order.PutUint32(data[offset+8:offset+12], value)
	}
	order.PutUint16(data[mainIFDOffset:mainIFDOffset+2], uint16(len(mainStrings)+1))
	for index, entry := range mainStrings {
		entryOffset := mainIFDOffset + 2 + index*12
		value := append([]byte(entry.value), 0)
		writeEntry(entryOffset, entry.tag, 2, uint32(len(value)), uint32(payloadOffsets[index]))
		copy(data[payloadOffsets[index]:], value)
	}
	exifPointerOffset := mainIFDOffset + 2 + len(mainStrings)*12
	writeEntry(exifPointerOffset, tiffTagExifIFD, 4, 1, uint32(exifIFDOffset))

	order.PutUint16(data[exifIFDOffset:exifIFDOffset+2], 2)
	writeEntry(exifIFDOffset+2, exifTagDateTimeOriginal, 2, uint32(len(originalDate)), uint32(dateOffset))
	writeEntry(exifIFDOffset+14, exifTagExposureTime, 5, 1, uint32(exposureOffset))
	copy(data[dateOffset:], originalDate)
	order.PutUint32(data[exposureOffset:exposureOffset+4], 1)
	order.PutUint32(data[exposureOffset+4:exposureOffset+8], 30)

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
