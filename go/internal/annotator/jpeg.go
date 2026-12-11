package annotator

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
)

const defaultJPEGQuality = 80

func annotateJPEG(input, output string, cfg Config, blob *exifBlob) error {
	source, err := decodeInputImage(input)
	if err != nil {
		return err
	}
	canvas, err := compositeAnnotation(source, cfg, color.White)
	if err != nil {
		return err
	}
	return writeNewOutput(output, cfg.Overwrite, func(temporaryPath string) error {
		result, err := os.OpenFile(temporaryPath, os.O_WRONLY|os.O_TRUNC, 0)
		if err != nil {
			return fmt.Errorf("create JPEG output: %w", err)
		}
		writeErr := injectExifIntoJPEG(result, blob, func(buf *bytes.Buffer) error {
			return jpeg.Encode(buf, canvas, &jpeg.Options{Quality: cfg.JPEGQuality})
		})
		closeErr := result.Close()
		if writeErr != nil {
			return fmt.Errorf("encode JPEG: %w", writeErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close JPEG output: %w", closeErr)
		}
		return nil
	})
}

// decodeInputImage loads a TIFF, FITS, or JPEG file into an image ready for compositing.
// FITS images are linearly stretched to 8-bit; transparent TIFF pixels are retained as-is.
func decodeInputImage(input string) (image.Image, error) {
	inputFormat, err := imageFormat(input)
	if err != nil {
		return nil, err
	}
	switch inputFormat {
	case "tiff", "jpeg":
		file, err := os.Open(input)
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", inputFormat, err)
		}
		decoded, _, decodeErr := image.Decode(file)
		closeErr := file.Close()
		if decodeErr != nil {
			return nil, fmt.Errorf("decode %s: %w", inputFormat, decodeErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close %s: %w", inputFormat, closeErr)
		}
		return decoded, nil
	case "fits":
		width, height, depth, _, pixels, err := readFITSPixels(input)
		if err != nil {
			return nil, err
		}
		return fitsDisplayImage(width, height, depth, pixels)
	default:
		return nil, fmt.Errorf("unsupported input format %q", inputFormat)
	}
}
