package annotator

import (
	"bytes"
	"encoding/binary"
	"testing"

	exif "github.com/dsoprea/go-exif/v3"
	exifcommon "github.com/dsoprea/go-exif/v3/common"
)

func TestParseRawExifPreservesUndefinedTag(t *testing.T) {
	payload := make([]byte, 588)
	for index := range payload {
		payload[index] = byte(index)
	}

	const ifdOffset = 8
	const entryOffset = ifdOffset + 2
	const payloadOffset = entryOffset + 12 + 4
	rawExif := make([]byte, payloadOffset+len(payload))
	copy(rawExif, "II")
	binary.LittleEndian.PutUint16(rawExif[2:4], 42)
	binary.LittleEndian.PutUint32(rawExif[4:8], ifdOffset)
	binary.LittleEndian.PutUint16(rawExif[ifdOffset:ifdOffset+2], 1)
	entry := rawExif[entryOffset : entryOffset+12]
	binary.LittleEndian.PutUint16(entry[0:2], 34675)
	binary.LittleEndian.PutUint16(entry[2:4], uint16(exifcommon.TypeUndefined))
	binary.LittleEndian.PutUint32(entry[4:8], uint32(len(payload)))
	binary.LittleEndian.PutUint32(entry[8:12], payloadOffset)
	copy(rawExif[payloadOffset:], payload)

	blob, err := parseRawExif(rawExif)
	if err != nil {
		t.Fatalf("parseRawExif(): %v", err)
	}
	if blob == nil {
		t.Fatal("parseRawExif() returned no EXIF blob")
	}
	tag, err := blob.rootIb.FindTag(34675)
	if err != nil {
		t.Fatalf("find undefined tag: %v", err)
	}
	if got := tag.Value().Bytes(); !bytes.Equal(got, payload) {
		t.Fatalf("builder tag bytes differ from source: got %d bytes, want %d", len(got), len(payload))
	}

	encoded, err := serialiseExif(blob)
	if err != nil {
		t.Fatalf("serialiseExif(): %v", err)
	}
	mapping, err := exifcommon.NewIfdMappingWithStandard()
	if err != nil {
		t.Fatal(err)
	}
	tagIndex := exif.NewTagIndex()
	if err := exif.LoadStandardTags(tagIndex); err != nil {
		t.Fatal(err)
	}
	_, index, err := exif.Collect(mapping, tagIndex, encoded)
	if err != nil {
		t.Fatalf("parse serialized EXIF: %v", err)
	}
	for tagIndex, entry := range index.RootIfd.Entries() {
		if entry.TagId() != 34675 {
			continue
		}
		if entry.TagType() != exifcommon.TypeUndefined {
			t.Fatalf("serialized tag type = %v, want undefined", entry.TagType())
		}
		got, err := rawUndefinedTagBytes(encoded, index.RootIfd, tagIndex, entry)
		if err != nil {
			t.Fatalf("read serialized undefined tag: %v", err)
		}
		if !bytes.Equal(got, payload) {
			t.Fatalf("serialized tag bytes differ from source: got %d bytes, want %d", len(got), len(payload))
		}
		return
	}
	t.Fatal("serialized EXIF is missing ICC Profile tag")
}
