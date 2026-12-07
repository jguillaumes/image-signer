package annotator

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"os"
)

const defaultJPEGQuality = 80

func annotateJPEG(input, output string, cfg Config) error {
	inputFormat, err := imageFormat(input)
	if err != nil {
		return err
	}

	var source image.Image
	switch inputFormat {
	case "tiff":
		file, err := os.Open(input)
		if err != nil {
			return fmt.Errorf("open TIFF: %w", err)
		}
		decoded, _, decodeErr := image.Decode(file)
		closeErr := file.Close()
		if decodeErr != nil {
			return fmt.Errorf("decode TIFF: %w", decodeErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close TIFF: %w", closeErr)
		}
		source = decoded
	case "fits":
		width, height, depth, _, pixels, err := readFITSPixels(input)
		if err != nil {
			return err
		}
		source, err = fitsDisplayImage(width, height, depth, pixels)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("JPEG output is not supported for %s input", inputFormat)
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
		encodeErr := jpeg.Encode(result, canvas, &jpeg.Options{Quality: cfg.JPEGQuality})
		closeErr := result.Close()
		if encodeErr != nil {
			return fmt.Errorf("encode JPEG: %w", encodeErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close JPEG output: %w", closeErr)
		}
		return nil
	})
}

func fitsDisplayImage(width, height, depth int, pixels []float64) (*image.NRGBA, error) {
	if width <= 0 || height <= 0 || width > maxInt()/height ||
		(depth != 1 && depth != 3) || width*height > maxInt()/depth ||
		len(pixels) != width*height*depth {
		return nil, fmt.Errorf("FITS data cannot be rendered as JPEG (dimensions %dx%d, depth %d)", width, height, depth)
	}

	minimum, maximum := math.Inf(1), math.Inf(-1)
	for _, value := range pixels {
		if !math.IsNaN(value) && !math.IsInf(value, 0) {
			minimum = math.Min(minimum, value)
			maximum = math.Max(maximum, value)
		}
	}
	if math.IsInf(minimum, 1) || maximum <= minimum {
		return nil, errors.New("FITS image has no finite pixel range for JPEG rendering")
	}

	sliceCount := width * height
	result := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		fitsY := height - 1 - y
		for x := 0; x < width; x++ {
			var channels [3]uint8
			for channel := 0; channel < 3; channel++ {
				plane := 0
				if depth == 3 {
					plane = channel
				}
				value := pixels[plane*sliceCount+fitsY*width+x]
				if !math.IsNaN(value) && !math.IsInf(value, 0) {
					stretched := (value - minimum) / (maximum - minimum) * 255
					channels[channel] = uint8(math.Round(stretched))
				}
			}
			if depth == 1 {
				channels[1], channels[2] = channels[0], channels[0]
			}
			result.SetNRGBA(x, y, color.NRGBA{
				R: channels[0], G: channels[1], B: channels[2], A: 255,
			})
		}
	}
	return result, nil
}
