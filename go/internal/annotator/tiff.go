package annotator

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"

	"golang.org/x/image/tiff"
)

// annotateTIFF decodes the TIFF, draws the transparent overlay, and saves a
// new TIFF. EXIF metadata is not currently injected into TIFF output; use
// JPEG or PNG output to carry EXIF.
func annotateTIFF(input, output string, cfg Config, _ *exifBlob) error {
	source, err := decodeInputImage(input)
	if err != nil {
		return err
	}
	// Use white background so compositeAnnotation produces fully opaque pixels.
	// golang.org/x/image/tiff encodes *image.NRGBA with ExtraSamples=alpha,
	// which many decoders reject; toRGBA converts to plain 3-channel RGB TIFF.
	canvas, err := compositeAnnotation(source, cfg, color.White)
	if err != nil {
		return err
	}
	rgbaCanvas := toRGBA(canvas)

	return writeNewOutput(output, cfg.Overwrite, func(temporaryPath string) error {
		result, err := os.OpenFile(temporaryPath, os.O_WRONLY|os.O_TRUNC, 0)
		if err != nil {
			return fmt.Errorf("create TIFF output: %w", err)
		}
		encodeErr := tiff.Encode(result, rgbaCanvas, &tiff.Options{Compression: tiff.Deflate})
		closeErr := result.Close()
		if encodeErr != nil {
			return fmt.Errorf("encode TIFF: %w", encodeErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close TIFF output: %w", closeErr)
		}
		return nil
	})
}

// toRGBA converts any image to *image.RGBA, which tiff.Encode writes as plain
// RGB without an ExtraSamples tag.
func toRGBA(src *image.NRGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Src)
	return dst
}

func compositeAnnotation(source image.Image, cfg Config, background color.Color) (*image.NRGBA, error) {
	bounds := source.Bounds()
	overlay, placement, err := makeOverlay(bounds.Dx(), bounds.Dy(), cfg)
	if err != nil {
		return nil, err
	}
	canvas := image.NewNRGBA(bounds)
	if background != nil {
		draw.Draw(canvas, bounds, &image.Uniform{C: background}, image.Point{}, draw.Src)
		draw.Draw(canvas, bounds, source, bounds.Min, draw.Over)
	} else {
		draw.Draw(canvas, bounds, source, bounds.Min, draw.Src)
	}
	placement = placement.Add(bounds.Min)
	draw.Draw(canvas, placement, overlay, image.Point{}, draw.Over)
	return canvas, nil
}

// writeNewOutput writes to a temporary file beside the destination, then publishes
// it only after encoding succeeds. A hard link prevents accidental replacement
// when overwrite is false; explicit overwrites use rename instead.
func writeNewOutput(output string, overwrite bool, write func(temporaryPath string) error) error {
	directory := filepath.Dir(output)
	temporary, err := os.CreateTemp(directory, ".image-signer-*")
	if err != nil {
		return fmt.Errorf("create temporary output: %w", err)
	}
	temporaryPath := temporary.Name()
	if err := temporary.Close(); err != nil {
		_ = os.Remove(temporaryPath)
		return fmt.Errorf("close temporary output: %w", err)
	}
	defer os.Remove(temporaryPath)

	if err := write(temporaryPath); err != nil {
		return err
	}
	if overwrite {
		if err := os.Rename(temporaryPath, output); err != nil {
			return fmt.Errorf("replace output: %w", err)
		}
		return nil
	}
	if err := os.Link(temporaryPath, output); err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("output already exists: %s", output)
		}
		return fmt.Errorf("publish output: %w", err)
	}
	return nil
}
