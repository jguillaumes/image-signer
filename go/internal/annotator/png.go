package annotator

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
)

// annotatePNG decodes the input (TIFF, FITS, or JPEG), draws the transparent overlay,
// and encodes the result as a lossless PNG with EXIF metadata preserved in an eXIf chunk.
func annotatePNG(input, output string, cfg Config, blob *exifBlob) error {
	source, err := decodeInputImage(input)
	if err != nil {
		return err
	}
	// A nil background preserves alpha; FITS images decoded by decodeInputImage
	// are already opaque NRGBA so no special treatment is needed.
	canvas, err := compositeAnnotation(source, cfg, nil)
	if err != nil {
		return err
	}
	return writeNewOutput(output, cfg.Overwrite, func(temporaryPath string) error {
		result, err := os.OpenFile(temporaryPath, os.O_WRONLY|os.O_TRUNC, 0)
		if err != nil {
			return fmt.Errorf("create PNG output: %w", err)
		}
		writeErr := injectExifIntoPNG(result, func(buf *bytes.Buffer) error {
			return png.Encode(buf, canvas)
		}, blob)
		closeErr := result.Close()
		if writeErr != nil {
			return fmt.Errorf("write PNG output: %w", writeErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close PNG output: %w", closeErr)
		}
		return nil
	})
}
