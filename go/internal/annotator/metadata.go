package annotator

import (
	"fmt"
	"os"
	"strings"
)

// ReadMetadata returns supported metadata values found in a FITS, TIFF, or JPEG image.
// Missing metadata is left empty so callers can retain manual values or defaults.
// JPEG files return only the fields extractable from EXIF; metadata not present is empty.
func ReadMetadata(path string) (Metadata, error) {
	if strings.TrimSpace(path) == "" {
		return Metadata{}, fmt.Errorf("input path is required")
	}
	format, err := imageFormat(path)
	if err != nil {
		return Metadata{}, err
	}
	if _, err := os.Stat(path); err != nil {
		return Metadata{}, fmt.Errorf("read input: %w", err)
	}

	// FITS and TIFF have metadata readers; PNG and JPEG are output formats only.
	switch format {
	case "fits":
		meta, _, err := readFITSMeta(path)
		return meta, err
	case "tiff":
		return readTIFFMetadata(path)
	case "jpeg":
		return readJPEGMetadata(path)
	default:
		return Metadata{}, fmt.Errorf("unsupported input format %q", format)
	}
}

// readFITSMetaWithNumeric is the internal variant used by exif synthesis.
// It returns both the human-readable Metadata and the raw numeric values.
func readFITSMetaWithNumeric(path string) (Metadata, fitsNumericData, error) {
	return readFITSMeta(path)
}
