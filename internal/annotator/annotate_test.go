package annotator

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/image/tiff"
)

func TestMakeOverlayPlacesTextboxInSelectedCorner(t *testing.T) {
	cfg := Config{
		Corner:    "bottom-right",
		FontSize:  11,
		FontColor: color.NRGBA{R: 255, A: 255},
		Metadata:  Metadata{Author: "A. Observer"},
	}
	overlay, bounds, err := makeOverlay(400, 240, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if bounds.Max.X != 392 || bounds.Max.Y != 232 {
		t.Fatalf("textbox is not bottom-right aligned: bounds=%v", bounds)
	}
	if overlay.Bounds().Dx() != bounds.Dx() || overlay.Bounds().Dy() != bounds.Dy() {
		t.Fatalf("overlay dimensions do not match placement: overlay=%v bounds=%v", overlay.Bounds(), bounds)
	}
	if overlay.NRGBAAt(0, 0).A != 0 {
		t.Fatal("textbox background should be fully transparent")
	}
	foundColoredGlyph := false
	for y := 0; y < overlay.Bounds().Dy(); y++ {
		for x := 0; x < overlay.Bounds().Dx(); x++ {
			pixel := overlay.NRGBAAt(x, y)
			if pixel.A > 0 && pixel.R > 0 && pixel.G == 0 && pixel.B == 0 {
				foundColoredGlyph = true
				break
			}
		}
	}
	if !foundColoredGlyph {
		t.Fatal("expected rendered text to use the configured font color")
	}

	defaultOverlay, _, err := makeOverlay(400, 240, Config{
		Corner: "bottom-right", FontSize: 11, Metadata: Metadata{Author: "A. Observer"},
	})
	if err != nil {
		t.Fatal(err)
	}
	foundWhiteGlyph := false
	for y := 0; y < defaultOverlay.Bounds().Dy(); y++ {
		for x := 0; x < defaultOverlay.Bounds().Dx(); x++ {
			pixel := defaultOverlay.NRGBAAt(x, y)
			if pixel.A > 0 {
				foundWhiteGlyph = pixel.R == 255 && pixel.G == 255 && pixel.B == 255
				if foundWhiteGlyph {
					break
				}
			}
		}
		if foundWhiteGlyph {
			break
		}
	}
	if !foundWhiteGlyph {
		t.Fatal("default font color should be white")
	}
	if len(metadataLines(Metadata{})) != 0 {
		t.Fatal("empty metadata should not produce textbox content")
	}
}

func TestMetadataLinesIncludesLocationAndProcessing(t *testing.T) {
	lines := metadataLines(Metadata{
		Location:   "Observatory",
		Processing: "Calibrated",
	})
	if len(lines) != 2 || lines[0] != "Location: Observatory" || lines[1] != "Processing: Calibrated" {
		t.Fatalf("metadata lines = %#v", lines)
	}
}

func TestMetadataLinesIncludesTitleAsFirstLine(t *testing.T) {
	lines := metadataLines(Metadata{
		Title:      "NGC 2026",
		Location:   "Observatory",
		Processing: "Calibrated",
	})
	if len(lines) != 3 || lines[0] != "NGC 2026" || lines[1] != "Location: Observatory" || lines[2] != "Processing: Calibrated" {
		t.Fatalf("metadata lines = %#v", lines)
	}
}

func TestMetadataLinesCopyrightSymbol(t *testing.T) {
	tests := []struct {
		copyright string
		want      string
	}{
		{copyright: "2026 Example", want: "Copyright: © 2026 Example"},
		{copyright: "© 2026 Example", want: "Copyright: © 2026 Example"},
	}
	for _, test := range tests {
		lines := metadataLines(Metadata{Copyright: test.copyright})
		if len(lines) != 1 || lines[0] != test.want {
			t.Errorf("metadataLines(copyright=%q) = %#v, want [%q]", test.copyright, lines, test.want)
		}
	}
}

func TestDefaultOutputPath(t *testing.T) {
	tests := []struct {
		input  string
		format string
		want   string
	}{
		{input: filepath.Join("images", "source.tif"), format: "tiff", want: filepath.Join("images", "source_annotated.tif")},
		{input: filepath.Join("images", "source.fits"), format: "jpeg", want: filepath.Join("images", "source_annotated.jpg")},
		{input: filepath.Join("images", "source.tif"), format: "png", want: filepath.Join("images", "source_annotated.png")},
		{input: filepath.Join("images", "source.jpg"), format: "jpeg", want: filepath.Join("images", "source_annotated.jpg")},
	}
	for _, test := range tests {
		if got := DefaultOutputPath(test.input, test.format); got != test.want {
			t.Errorf("DefaultOutputPath(%q, %q) = %q, want %q", test.input, test.format, got, test.want)
		}
	}
}

func TestNormalizeJPEGQuality(t *testing.T) {
	if got, err := normalizeJPEGQuality(0); err != nil || got != 80 {
		t.Fatalf("normalizeJPEGQuality(0) = %d, %v; want 80, nil", got, err)
	}
	for _, quality := range []int{10, 20, 80, 100} {
		if got, err := normalizeJPEGQuality(quality); err != nil || got != quality {
			t.Errorf("normalizeJPEGQuality(%d) = %d, %v; want %d, nil", quality, got, err, quality)
		}
	}
	for _, quality := range []int{-10, 9, 11, 101} {
		if _, err := normalizeJPEGQuality(quality); err == nil {
			t.Errorf("normalizeJPEGQuality(%d) succeeded, want error", quality)
		}
	}
}

func TestMakeOverlayRespectsWidthPercent(t *testing.T) {
	widths := make([]int, 0, 3)
	for _, percent := range []int{10, 17, 20, 30} {
		_, bounds, err := makeOverlay(1000, 1000, Config{
			Corner: "bottom-right", FontSize: 11, BoxWidthPercent: percent,
			Metadata: Metadata{Author: strings.Repeat("W", 1000)},
		})
		if err != nil {
			t.Fatalf("makeOverlay at %d%%: %v", percent, err)
		}
		if bounds.Dx() > 1000*percent/100 {
			t.Errorf("textbox width at %d%% = %d, exceeds %d", percent, bounds.Dx(), 1000*percent/100)
		}
		widths = append(widths, bounds.Dx())
	}
	if !(widths[0] < widths[1] && widths[1] < widths[2] && widths[2] < widths[3]) {
		t.Errorf("textbox widths for 10%%, 17%%, 20%%, and 30%% = %v, want increasing widths", widths)
	}

	_, defaultBounds, err := makeOverlay(1000, 1000, Config{
		Corner: "bottom-right", FontSize: 11,
		Metadata: Metadata{Author: strings.Repeat("W", 1000)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if defaultBounds.Dx() != widths[2] {
		t.Errorf("default textbox width = %d, medium width = %d", defaultBounds.Dx(), widths[2])
	}
}

func TestAnnotateTIFFCreatesSameFormatCopy(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.tif")
	output := filepath.Join(directory, "annotated.tif")

	source := image.NewRGBA(image.Rect(0, 0, 240, 160))
	draw.Draw(source, source.Bounds(), &image.Uniform{C: color.RGBA{R: 80, G: 100, B: 120, A: 255}}, image.Point{}, draw.Src)
	file, err := os.Create(input)
	if err != nil {
		t.Fatal(err)
	}
	if err := tiff.Encode(file, source, nil); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}

	cfg := Config{
		Input: input, Output: output, Corner: "bottom-right", FontSize: 11,
		OutputFormat: "tiff",
		Metadata:     Metadata{Author: "A. Observer", Instrument: "Test Cam"},
	}
	err = Annotate(cfg)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(original, after) {
		t.Fatal("input TIFF was modified")
	}

	annotatedFile, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	annotated, _, err := image.Decode(annotatedFile)
	closeErr := annotatedFile.Close()
	if err != nil {
		t.Fatalf("decode annotated output: %v", err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if annotated.Bounds() != source.Bounds() {
		t.Fatalf("output dimensions changed: got %v, want %v", annotated.Bounds(), source.Bounds())
	}
	foundChangedPixel := false
	for y := source.Bounds().Min.Y; y < source.Bounds().Max.Y && !foundChangedPixel; y++ {
		for x := source.Bounds().Min.X; x < source.Bounds().Max.X; x++ {
			gotR, gotG, gotB, gotA := annotated.At(x, y).RGBA()
			wantR, wantG, wantB, wantA := source.At(x, y).RGBA()
			if gotR != wantR || gotG != wantG || gotB != wantB || gotA != wantA {
				foundChangedPixel = true
				break
			}
		}
	}
	if !foundChangedPixel {
		t.Fatal("expected annotation pixels to differ from the input")
	}

	beforeOverwrite, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Metadata.Author = "Replacement author"
	if err := Annotate(cfg); err == nil || !strings.Contains(err.Error(), "output already exists") {
		t.Fatalf("expected existing output to be rejected by default, got %v", err)
	}
	afterRejectedOverwrite, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(beforeOverwrite, afterRejectedOverwrite) {
		t.Fatal("output changed without overwrite permission")
	}

	cfg.Overwrite = true
	if err := Annotate(cfg); err != nil {
		t.Fatalf("annotate with overwrite enabled: %v", err)
	}
	afterOverwrite, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(beforeOverwrite, afterOverwrite) {
		t.Fatal("expected overwrite to replace the existing output")
	}
}

func TestAnnotateTIFFCreatesJPEG(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.tif")
	output := filepath.Join(directory, "annotated.jpg")
	source := image.NewRGBA(image.Rect(0, 0, 240, 160))
	draw.Draw(source, source.Bounds(), &image.Uniform{C: color.RGBA{R: 80, G: 100, B: 120, A: 255}}, image.Point{}, draw.Src)
	file, err := os.Create(input)
	if err != nil {
		t.Fatal(err)
	}
	if err := tiff.Encode(file, source, nil); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	cfg := Config{
		Input: input, Output: output, Corner: "bottom-right", FontSize: 11,
		OutputFormat: "jpeg", JPEGQuality: 100, Metadata: Metadata{Author: "A. Observer"},
	}
	if err := Annotate(cfg); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	annotated, err := jpeg.Decode(encoded)
	closeErr := encoded.Close()
	if err != nil {
		t.Fatalf("decode JPEG output: %v", err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if annotated.Bounds() != source.Bounds() {
		t.Fatalf("output dimensions changed: got %v, want %v", annotated.Bounds(), source.Bounds())
	}
	highQualitySize, err := os.Stat(output)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Output = filepath.Join(directory, "low-quality.jpg")
	cfg.JPEGQuality = 10
	if err := Annotate(cfg); err != nil {
		t.Fatal(err)
	}
	lowQualitySize, err := os.Stat(cfg.Output)
	if err != nil {
		t.Fatal(err)
	}
	if highQualitySize.Size() <= lowQualitySize.Size() {
		t.Errorf("quality-100 JPEG size = %d, quality-10 size = %d; expected higher quality to retain more detail",
			highQualitySize.Size(), lowQualitySize.Size())
	}
}

func TestAnnotateTIFFCreatesPNG(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.tif")
	output := filepath.Join(directory, "annotated.png")
	source := image.NewRGBA(image.Rect(0, 0, 240, 160))
	draw.Draw(source, source.Bounds(), &image.Uniform{C: color.RGBA{R: 80, G: 100, B: 120, A: 255}}, image.Point{}, draw.Src)
	file, err := os.Create(input)
	if err != nil {
		t.Fatal(err)
	}
	if err := tiff.Encode(file, source, nil); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	cfg := Config{
		Input: input, Output: output, Corner: "bottom-right", FontSize: 11,
		OutputFormat: "png", Metadata: Metadata{Author: "A. Observer"},
	}
	if err := Annotate(cfg); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	annotated, err := png.Decode(encoded)
	closeErr := encoded.Close()
	if err != nil {
		t.Fatalf("decode PNG output: %v", err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if annotated.Bounds() != source.Bounds() {
		t.Fatalf("output dimensions changed: got %v, want %v", annotated.Bounds(), source.Bounds())
	}
}

func TestAnnotateJPEGInputCreatesJPEG(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.jpg")
	output := filepath.Join(directory, "annotated.jpg")
	source := image.NewRGBA(image.Rect(0, 0, 240, 160))
	draw.Draw(source, source.Bounds(), &image.Uniform{C: color.RGBA{R: 80, G: 100, B: 120, A: 255}}, image.Point{}, draw.Src)
	file, err := os.Create(input)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(file, source, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	cfg := Config{
		Input: input, Output: output, Corner: "bottom-right", FontSize: 11,
		OutputFormat: "jpeg", JPEGQuality: 80, Metadata: Metadata{Author: "A. Observer"},
	}
	if err := Annotate(cfg); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	annotated, err := jpeg.Decode(encoded)
	closeErr := encoded.Close()
	if err != nil {
		t.Fatalf("decode JPEG output: %v", err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if annotated.Bounds() != source.Bounds() {
		t.Fatalf("output dimensions changed: got %v, want %v", annotated.Bounds(), source.Bounds())
	}
}

func TestAnnotateJPEGInputCreatesPNG(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.jpg")
	output := filepath.Join(directory, "annotated.png")
	source := image.NewRGBA(image.Rect(0, 0, 240, 160))
	draw.Draw(source, source.Bounds(), &image.Uniform{C: color.RGBA{R: 80, G: 100, B: 120, A: 255}}, image.Point{}, draw.Src)
	file, err := os.Create(input)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(file, source, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	cfg := Config{
		Input: input, Output: output, Corner: "bottom-right", FontSize: 11,
		OutputFormat: "png", Metadata: Metadata{Author: "A. Observer"},
	}
	if err := Annotate(cfg); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	annotated, err := png.Decode(encoded)
	closeErr := encoded.Close()
	if err != nil {
		t.Fatalf("decode PNG output: %v", err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if annotated.Bounds() != source.Bounds() {
		t.Fatalf("output dimensions changed: got %v, want %v", annotated.Bounds(), source.Bounds())
	}
}

func TestFitsDisplayImageUsesLinearStretchAndFITSRowOrder(t *testing.T) {
	grayscale, err := fitsDisplayImage(2, 2, 1, []float64{0, 1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	if got := grayscale.NRGBAAt(0, 0); got.R != 170 || got.G != got.R || got.B != got.R {
		t.Errorf("top-left grayscale pixel = %#v, want 170 gray", got)
	}
	if got := grayscale.NRGBAAt(0, 1); got.R != 0 {
		t.Errorf("bottom-left grayscale pixel = %#v, want black", got)
	}

	rgb, err := fitsDisplayImage(2, 1, 3, []float64{0, 1, 2, 3, 4, 5})
	if err != nil {
		t.Fatal(err)
	}
	if got := rgb.NRGBAAt(0, 0); got.R != 0 || got.G != 102 || got.B != 204 {
		t.Errorf("first RGB pixel = %#v, want (0, 102, 204)", got)
	}
}

func TestAnnotateFITSCreatesJPEG(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.fits")
	output := filepath.Join(directory, "annotated.jpg")
	writeTestFITS(t, input, 180, 130)

	err := Annotate(Config{
		Input: input, Output: output, Corner: "bottom-right", FontSize: 11,
		OutputFormat: "jpeg", Metadata: Metadata{Author: "A. Observer"},
	})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	annotated, err := jpeg.Decode(encoded)
	closeErr := encoded.Close()
	if err != nil {
		t.Fatalf("decode JPEG output: %v", err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if annotated.Bounds() != image.Rect(0, 0, 180, 130) {
		t.Fatalf("output dimensions = %v, want (0,0)-(180,130)", annotated.Bounds())
	}
}

func TestAnnotateFITSCreatesPNG(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.fits")
	output := filepath.Join(directory, "annotated.png")
	writeTestFITS(t, input, 180, 130)

	err := Annotate(Config{
		Input: input, Output: output, Corner: "bottom-right", FontSize: 11,
		OutputFormat: "png", Metadata: Metadata{Author: "A. Observer"},
	})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	annotated, err := png.Decode(encoded)
	closeErr := encoded.Close()
	if err != nil {
		t.Fatalf("decode PNG output: %v", err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if annotated.Bounds() != image.Rect(0, 0, 180, 130) {
		t.Fatalf("output dimensions = %v, want (0,0)-(180,130)", annotated.Bounds())
	}
}

func TestAnnotateFITSTIFFOutputRejected(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.fits")
	output := filepath.Join(directory, "output.tif")
	writeTestFITS(t, input, 24, 16)
	err := Annotate(Config{
		Input: input, Output: output, Corner: "bottom-right", FontSize: 11,
		OutputFormat: "tiff", Metadata: Metadata{Author: "A"},
	})
	if err == nil || !strings.Contains(err.Error(), "FITS input only supports") {
		t.Fatalf("expected FITS→TIFF to be rejected, got %v", err)
	}
}

func TestReadFITSRGBCubePreservesChannelDepth(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "rgb.fits")
	writeTestFITSRGB(t, path, 24, 16)

	width, height, depth, hdu, pixels, err := readFITSPixels(path)
	if err != nil {
		t.Fatal(err)
	}
	if width != 24 || height != 16 {
		t.Fatalf("dimensions = %dx%d, want 24x16", width, height)
	}
	if depth != 3 {
		t.Fatalf("depth = %d, want 3 RGB planes", depth)
	}
	if hdu != 1 {
		t.Fatalf("HDU = %d, want 1", hdu)
	}
	if len(pixels) != 24*16*3 {
		t.Fatalf("pixel count = %d, want %d", len(pixels), 24*16*3)
	}
}

func TestReadFITSRejectsBayerPattern2DImage(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "bayer.fits")
	writeTestFITS(t, path, 24, 16, fmt.Sprintf("%-8s= '%s'", "BAYERPAT", "RGGB"))

	_, _, _, _, _, err := readFITSPixels(path)
	if err == nil {
		t.Fatal("expected 2D Bayer FITS image to be rejected")
	}
	if !strings.Contains(err.Error(), "Bayer-pattern (CFA)") {
		t.Fatalf("unexpected Bayer rejection: %v", err)
	}
}

func TestReadFITSFindsTwoDimensionalImageExtension(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "extension.fits")
	writeTestFITSExtension(t, path, 24, 16)

	width, height, depth, hdu, pixels, err := readFITSPixels(path)
	if err != nil {
		t.Fatal(err)
	}
	if width != 24 || height != 16 {
		t.Fatalf("dimensions = %dx%d, want 24x16", width, height)
	}
	if hdu != 2 {
		t.Fatalf("HDU = %d, want 2", hdu)
	}
	if depth != 1 {
		t.Fatalf("depth = %d, want 1", depth)
	}
	if len(pixels) != 24*16 {
		t.Fatalf("pixel count = %d, want %d", len(pixels), 24*16)
	}
}

func TestAnnotateRejectsFormatMismatchAndSamePath(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.tif")
	source := image.NewRGBA(image.Rect(0, 0, 20, 20))
	file, err := os.Create(input)
	if err != nil {
		t.Fatal(err)
	}
	if err := tiff.Encode(file, source, nil); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	// TIFF→FITS is not a valid output format
	if err := Annotate(Config{
		Input: input, Output: filepath.Join(directory, "output.fits"), Corner: "bottom-right",
		FontSize: 11, OutputFormat: "tiff", Metadata: Metadata{Author: "A"},
	}); err == nil || !strings.Contains(err.Error(), "extension") {
		t.Fatalf("expected extension mismatch error for .fits with format tiff, got %v", err)
	}
	// PNG output requires .png extension
	if err := Annotate(Config{
		Input: input, Output: filepath.Join(directory, "output.tif"), Corner: "bottom-right",
		FontSize: 11, OutputFormat: "png", Metadata: Metadata{Author: "A"},
	}); err == nil || !strings.Contains(err.Error(), "PNG output path") {
		t.Fatalf("expected PNG extension error, got %v", err)
	}
	// Same input/output path
	if err := Annotate(Config{
		Input: input, Output: input, Corner: "bottom-right", FontSize: 11,
		OutputFormat: "tiff", Overwrite: true, Metadata: Metadata{Author: "A"},
	}); err == nil || !strings.Contains(err.Error(), "different") {
		t.Fatalf("expected same-path error, got %v", err)
	}
}

func writeTestFITS(t *testing.T, path string, width, height int, extraHeaderCards ...string) {
	t.Helper()
	cards := []string{
		fmt.Sprintf("%-8s= %20s", "SIMPLE", "T"),
		fmt.Sprintf("%-8s= %20d", "BITPIX", -64),
		fmt.Sprintf("%-8s= %20d", "NAXIS", 2),
		fmt.Sprintf("%-8s= %20d", "NAXIS1", width),
		fmt.Sprintf("%-8s= %20d", "NAXIS2", height),
		fmt.Sprintf("%-8s= '%s'", "DATE-OBS", "2025-01-02T03:04:05"),
		fmt.Sprintf("%-8s= '%s'", "INSTRUME", "Test Camera"),
		fmt.Sprintf("%-8s= %20s", "EXPTIME", "30.0"),
		fmt.Sprintf("%-8s= '%s'", "OBSERVER", "Test Observer"),
		fmt.Sprintf("%-8s= '%s'", "COPYRIGHT", "Copyright 2025"),
		fmt.Sprintf("%-8s", "END"),
	}
	cards = append(cards[:len(cards)-1], extraHeaderCards...)
	cards = append(cards, fmt.Sprintf("%-8s", "END"))
	var data bytes.Buffer
	for _, card := range cards {
		data.WriteString(fmt.Sprintf("%-80s", card))
	}
	for data.Len()%2880 != 0 {
		data.WriteByte(' ')
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			value := math.Float64bits(float64(10 + x + y))
			if err := binary.Write(&data, binary.BigEndian, value); err != nil {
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

func writeTestFITSRGB(t *testing.T, path string, width, height int) {
	t.Helper()
	cards := []string{
		fmt.Sprintf("%-8s= %20s", "SIMPLE", "T"),
		fmt.Sprintf("%-8s= %20d", "BITPIX", -64),
		fmt.Sprintf("%-8s= %20d", "NAXIS", 3),
		fmt.Sprintf("%-8s= %20d", "NAXIS1", width),
		fmt.Sprintf("%-8s= %20d", "NAXIS2", height),
		fmt.Sprintf("%-8s= %20d", "NAXIS3", 3),
		fmt.Sprintf("%-8s", "END"),
	}
	var data bytes.Buffer
	for _, card := range cards {
		data.WriteString(fmt.Sprintf("%-80s", card))
	}
	for data.Len()%2880 != 0 {
		data.WriteByte(' ')
	}
	for plane := 0; plane < 3; plane++ {
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				if err := binary.Write(&data, binary.BigEndian, float64(10+plane*100+x+y)); err != nil {
					t.Fatal(err)
				}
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

func writeTestFITSExtension(t *testing.T, path string, width, height int) {
	t.Helper()
	var data bytes.Buffer
	writeCards := func(cards []string) {
		for _, card := range cards {
			data.WriteString(fmt.Sprintf("%-80s", card))
		}
		for data.Len()%2880 != 0 {
			data.WriteByte(' ')
		}
	}

	writeCards([]string{
		fmt.Sprintf("%-8s= %20s", "SIMPLE", "T"),
		fmt.Sprintf("%-8s= %20d", "BITPIX", 8),
		fmt.Sprintf("%-8s= %20d", "NAXIS", 0),
		fmt.Sprintf("%-8s= %20s", "EXTEND", "T"),
		fmt.Sprintf("%-8s", "END"),
	})
	writeCards([]string{
		fmt.Sprintf("%-8s= '%s'", "XTENSION", "IMAGE"),
		fmt.Sprintf("%-8s= %20d", "BITPIX", -64),
		fmt.Sprintf("%-8s= %20d", "NAXIS", 2),
		fmt.Sprintf("%-8s= %20d", "NAXIS1", width),
		fmt.Sprintf("%-8s= %20d", "NAXIS2", height),
		fmt.Sprintf("%-8s= %20d", "PCOUNT", 0),
		fmt.Sprintf("%-8s= %20d", "GCOUNT", 1),
		fmt.Sprintf("%-8s", "END"),
	})
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if err := binary.Write(&data, binary.BigEndian, float64(10+x+y)); err != nil {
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
