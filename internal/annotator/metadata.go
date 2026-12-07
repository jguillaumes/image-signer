package annotator

import (
	"fmt"
	"os"
	"strings"
)

// ReadMetadata returns supported metadata values found in a FITS or TIFF image.
// Missing metadata is left empty so callers can retain manual values or defaults.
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

	// FITS and TIFF have metadata readers; JPEG is supported as an output format only.
	switch format {
	case "fits":
		return readFITSMeta(path)
	case "tiff":
		return readTIFFMetadata(path)
	default:
		return Metadata{}, fmt.Errorf("unsupported image format %q", format)
	}
}
