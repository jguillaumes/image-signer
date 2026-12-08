// Package annotator reads image metadata and writes annotated TIFF, PNG, or JPEG copies.
package annotator

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"log"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Metadata contains the optional values rendered in the textbox.
// Empty values are skipped when the annotation is drawn.
type Metadata struct {
	Title      string
	DateTime   string
	Location   string
	Instrument string
	Exposure   string
	Processing string
	Author     string
	Copyright  string
}

// Config describes one annotation operation.
type Config struct {
	Input  string // Source image path.
	Output string // New image path; it must differ from Input.
	Corner string // One of the four image corners.
	// OutputFormat selects the output encoding: "tiff", "png", or "jpeg".
	// An empty value is treated as "jpeg".
	OutputFormat string
	// JPEGQuality is the JPEG encoder quality from 10 to 100 in steps of 10.
	// Zero selects the default quality. Only used when OutputFormat is "jpeg".
	JPEGQuality int

	FontSize  int         // Requested text size in points.
	FontColor color.Color // Color used for the rendered text.
	// BoxWidthPercent is the maximum textbox width as a percent of image width.
	// Zero selects the Medium (20%) default.
	BoxWidthPercent int
	// Overwrite permits replacing an existing Output, but never editing Input in place.
	Overwrite bool
	Metadata  Metadata // Values to print in the textbox.
}

// Annotate adds the configured metadata textbox and writes a new image file.
// It validates paths and options before sending the image to its format writer.
func Annotate(cfg Config) error {
	if cfg.Input == "" || cfg.Output == "" {
		return errors.New("both input and output paths are required")
	}
	if cfg.FontSize < 7 || cfg.FontSize > 48 {
		return errors.New("font size must be between 7 and 48")
	}
	if cfg.BoxWidthPercent < 0 || cfg.BoxWidthPercent > 100 {
		return errors.New("textbox width must be between 1 and 100 percent")
	}
	outputFormat := cfg.OutputFormat
	if outputFormat == "" {
		outputFormat = "jpeg"
	}
	switch outputFormat {
	case "tiff", "png", "jpeg":
	default:
		return fmt.Errorf("unsupported output format %q (expected tiff, png, or jpeg)", outputFormat)
	}
	if outputFormat == "jpeg" {
		quality, err := normalizeJPEGQuality(cfg.JPEGQuality)
		if err != nil {
			return err
		}
		cfg.JPEGQuality = quality
	}
	switch cfg.Corner {
	case "top-left", "top-right", "bottom-left", "bottom-right":
	default:
		return fmt.Errorf("unsupported corner %q", cfg.Corner)
	}

	input, err := filepath.Abs(cfg.Input)
	if err != nil {
		return fmt.Errorf("resolve input path: %w", err)
	}
	output, err := filepath.Abs(cfg.Output)
	if err != nil {
		return fmt.Errorf("resolve output path: %w", err)
	}
	if input == output {
		return errors.New("input and output paths must be different")
	}
	if _, err := os.Stat(input); err != nil {
		return fmt.Errorf("read input: %w", err)
	}
	// Lstat also treats a dangling symlink as an existing destination.
	if _, err := os.Lstat(output); err == nil && !cfg.Overwrite {
		return fmt.Errorf("output already exists: %s", output)
	} else if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("check output path: %w", err)
	}

	inputFormat, err := imageFormat(input)
	if err != nil {
		return err
	}
	if err := validateOutputExtension(output, outputFormat); err != nil {
		return err
	}

	// Extract or synthesise EXIF, then merge the final user-visible metadata.
	blob, err := buildExifBlob(input, inputFormat, cfg.Metadata)
	if err != nil {
		// EXIF errors are non-fatal: log and proceed without metadata.
		log.Printf("image-signer: skipping EXIF metadata: %v", err)
		blob = nil
	}

	switch inputFormat {
	case "tiff":
		switch outputFormat {
		case "tiff":
			return annotateTIFF(input, output, cfg, blob)
		case "png":
			return annotatePNG(input, output, cfg, blob)
		case "jpeg":
			return annotateJPEG(input, output, cfg, blob)
		}
	case "fits":
		switch outputFormat {
		case "jpeg":
			return annotateJPEG(input, output, cfg, blob)
		case "png":
			return annotatePNG(input, output, cfg, blob)
		default:
			return fmt.Errorf("FITS input only supports JPEG or PNG output")
		}
	case "jpeg":
		switch outputFormat {
		case "jpeg":
			return annotateJPEG(input, output, cfg, blob)
		case "png":
			return annotatePNG(input, output, cfg, blob)
		default:
			return fmt.Errorf("JPEG input only supports JPEG or PNG output")
		}
	}
	return fmt.Errorf("unsupported input format %q", inputFormat)
}

// buildExifBlob extracts or synthesises an exifBlob for the given input,
// then merges the final Metadata values into the user-visible tags.
func buildExifBlob(input, inputFormat string, meta Metadata) (*exifBlob, error) {
	var blob *exifBlob
	var err error
	switch inputFormat {
	case "fits":
		_, numeric, fitsErr := readFITSMetaWithNumeric(input)
		if fitsErr != nil {
			return nil, fitsErr
		}
		blob, err = synthesiseFITSExif(numeric)
	default:
		blob, err = extractExifBlob(input)
	}
	if err != nil || blob == nil {
		return blob, err
	}
	return blob, mergeMetadataIntoExif(blob, meta)
}

// validateOutputExtension checks that the output file extension matches the chosen format.
func validateOutputExtension(output, format string) error {
	ext := strings.ToLower(filepath.Ext(output))
	switch format {
	case "tiff":
		if ext != ".tif" && ext != ".tiff" {
			return errors.New("TIFF output path must use a .tif or .tiff extension")
		}
	case "png":
		if ext != ".png" {
			return errors.New("PNG output path must use a .png extension")
		}
	case "jpeg":
		if ext != ".jpg" && ext != ".jpeg" {
			return errors.New("JPEG output path must use a .jpg or .jpeg extension")
		}
	}
	return nil
}

func normalizeJPEGQuality(quality int) (int, error) {
	if quality == 0 {
		return defaultJPEGQuality, nil
	}
	if quality < 10 || quality > 100 || quality%10 != 0 {
		return 0, fmt.Errorf("JPEG quality must be from 10 to 100 in increments of 10, got %d", quality)
	}
	return quality, nil
}

// DefaultOutputPath returns the input path with "_annotated" and the given format extension.
func DefaultOutputPath(input, format string) string {
	ext := filepath.Ext(input)
	base := strings.TrimSuffix(input, ext)
	switch format {
	case "tiff":
		return base + "_annotated" + ext
	case "png":
		return base + "_annotated.png"
	default: // "jpeg"
		return base + "_annotated.jpg"
	}
}

// imageFormat returns the input format for a supported source file extension.
func imageFormat(path string) (string, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".tif", ".tiff":
		return "tiff", nil
	case ".fits", ".fit", ".fts":
		return "fits", nil
	case ".jpg", ".jpeg":
		return "jpeg", nil
	default:
		return "", fmt.Errorf("unsupported input format %q (expected TIFF, FITS, or JPEG)", filepath.Ext(path))
	}
}

// metadataLines turns non-empty fields into the lines shown in the textbox.
func metadataLines(metadata Metadata) []string {
	copyright := strings.TrimSpace(metadata.Copyright)
	if copyright != "" && !strings.HasPrefix(copyright, "©") {
		copyright = "© " + copyright
	}
	var lines []string
	if title := strings.TrimSpace(metadata.Title); title != "" {
		lines = append(lines, title)
	}
	fields := []struct {
		label string
		value string
	}{
		{"Date/time", metadata.DateTime},
		{"Location", metadata.Location},
		{"Instrument", metadata.Instrument},
		{"Exposure", metadata.Exposure},
		{"Processing", metadata.Processing},
		{"Author", metadata.Author},
		{"Copyright", copyright},
	}
	for _, field := range fields {
		value := strings.TrimSpace(field.value)
		if value != "" {
			lines = append(lines, field.label+": "+value)
		}
	}
	return lines
}

// makeOverlay draws transparent text and returns its position within the image.
// BoxWidthPercent limits line wrapping; the resulting box only uses as much
// space as the text needs.
func makeOverlay(width, height int, cfg Config) (*image.NRGBA, image.Rectangle, error) {
	regularMetadata := cfg.Metadata
	title := strings.TrimSpace(regularMetadata.Title)
	regularMetadata.Title = ""
	regularContent := metadataLines(regularMetadata)
	if title == "" && len(regularContent) == 0 {
		return nil, image.Rectangle{}, errors.New("enter at least one metadata field")
	}
	type overlayLine struct {
		text string
		bold bool
	}
	var content []overlayLine
	if title != "" {
		content = append(content, overlayLine{text: title, bold: true})
	}
	for _, line := range regularContent {
		content = append(content, overlayLine{text: line})
	}
	const margin, padding = 8, 6
	availableWidth := width - 2*margin
	availableHeight := height - 2*margin
	if availableWidth <= 2*padding || availableHeight <= 0 {
		return nil, image.Rectangle{}, errors.New("image is too small for a textbox")
	}
	fontColor := cfg.FontColor
	if fontColor == nil {
		fontColor = color.White
	}
	boxWidthPercent := cfg.BoxWidthPercent
	if boxWidthPercent == 0 {
		boxWidthPercent = 20
	}
	// Reserve the image margin and text padding before wrapping any lines.
	maxBoxWidth := min(availableWidth, width*boxWidthPercent/100)
	maxWidth := maxBoxWidth - 2*padding
	if maxWidth <= 0 {
		return nil, image.Rectangle{}, errors.New("image is too small for the selected textbox width")
	}
	typeface, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return nil, image.Rectangle{}, fmt.Errorf("parse textbox font: %w", err)
	}
	boldTypeface, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil, image.Rectangle{}, fmt.Errorf("parse textbox bold font: %w", err)
	}

	// Try smaller faces until the wrapped textbox fits within the image bounds.
	for size := cfg.FontSize; size >= 7; size-- {
		face, err := opentype.NewFace(typeface, &opentype.FaceOptions{
			Size:    float64(size),
			DPI:     72,
			Hinting: font.HintingFull,
		})
		if err != nil {
			return nil, image.Rectangle{}, fmt.Errorf("create textbox font: %w", err)
		}
		boldFace, err := opentype.NewFace(boldTypeface, &opentype.FaceOptions{
			Size:    float64(size),
			DPI:     72,
			Hinting: font.HintingFull,
		})
		if err != nil {
			face.Close()
			return nil, image.Rectangle{}, fmt.Errorf("create textbox bold font: %w", err)
		}

		var lines []overlayLine
		for _, line := range content {
			lineFace := face
			if line.bold {
				lineFace = boldFace
			}
			wrapped, err := wrapContent(lineFace, []string{line.text}, maxWidth)
			if err != nil {
				face.Close()
				boldFace.Close()
				return nil, image.Rectangle{}, err
			}
			for _, text := range wrapped {
				lines = append(lines, overlayLine{text: text, bold: line.bold})
			}
		}
		metrics := face.Metrics()
		lineHeight := metrics.Height.Ceil()
		textHeight := len(lines) * lineHeight
		textWidth := 0
		for _, line := range lines {
			lineFace := face
			if line.bold {
				lineFace = boldFace
			}
			textWidth = max(textWidth, font.MeasureString(lineFace, line.text).Ceil())
		}
		boxWidth := textWidth + 2*padding
		boxHeight := textHeight + 2*padding
		if boxWidth <= maxBoxWidth && boxHeight <= availableHeight {
			overlay := image.NewNRGBA(image.Rect(0, 0, boxWidth, boxHeight))
			y := padding + metrics.Ascent.Ceil()
			for _, line := range lines {
				lineFace := face
				if line.bold {
					lineFace = boldFace
				}
				drawer := font.Drawer{Dst: overlay, Src: image.NewUniform(fontColor), Face: lineFace}
				drawer.Dot = fixed.P(padding, y)
				drawer.DrawString(line.text)
				y += lineHeight
			}
			face.Close()
			boldFace.Close()

			x := margin
			y = margin
			if strings.HasSuffix(cfg.Corner, "right") {
				x = width - margin - boxWidth
			}
			if strings.HasPrefix(cfg.Corner, "bottom") {
				y = height - margin - boxHeight
			}
			return overlay, image.Rect(x, y, x+boxWidth, y+boxHeight), nil
		}
		face.Close()
		boldFace.Close()
	}
	return nil, image.Rectangle{}, errors.New("textbox does not fit in the image, even at the minimum font size")
}

// wrapContent breaks fields into lines that fit maxWidth without merging fields.
func wrapContent(face font.Face, content []string, maxWidth int) ([]string, error) {
	var result []string
	// Wrap each metadata field independently so field boundaries remain visible.
	for _, text := range content {
		words := strings.Fields(text)
		if len(words) == 0 {
			continue
		}
		line := words[0]
		if font.MeasureString(face, line).Ceil() > maxWidth {
			parts := splitLongWord(face, line, maxWidth)
			result = append(result, parts...)
			line = ""
		}
		for _, word := range words[1:] {
			candidate := word
			if line != "" {
				candidate = line + " " + word
			}
			if font.MeasureString(face, candidate).Ceil() <= maxWidth {
				line = candidate
				continue
			}
			if line != "" {
				result = append(result, line)
			}
			if font.MeasureString(face, word).Ceil() > maxWidth {
				parts := splitLongWord(face, word, maxWidth)
				result = append(result, parts[:len(parts)-1]...)
				line = parts[len(parts)-1]
			} else {
				line = word
			}
		}
		if line != "" {
			result = append(result, line)
		}
	}
	if len(result) == 0 {
		return nil, errors.New("enter at least one metadata field")
	}
	return result, nil
}

// splitLongWord handles values such as URLs that have no spaces to wrap at.
func splitLongWord(face font.Face, text string, maxWidth int) []string {
	var parts []string
	var current string
	for _, r := range text {
		candidate := current + string(r)
		if current != "" && font.MeasureString(face, candidate).Ceil() > maxWidth {
			parts = append(parts, current)
			current = string(r)
		} else {
			current = candidate
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}
