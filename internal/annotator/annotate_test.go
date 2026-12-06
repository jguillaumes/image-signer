package annotator

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/image/tiff"
)

func TestMakeOverlayPlacesTextboxInSelectedCorner(t *testing.T) {
	cfg := Config{
		Corner:   "bottom-right",
		FontSize: 11,
		Metadata: Metadata{Author: "A. Observer"},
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
	if len(metadataLines(Metadata{})) != 0 {
		t.Fatal("empty metadata should not produce textbox content")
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

	err = Annotate(Config{
		Input: input, Output: output, Corner: "bottom-right", FontSize: 11,
		Metadata: Metadata{Author: "A. Observer", Instrument: "Test Cam"},
	})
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
	gotR, gotG, gotB, gotA := annotated.At(200, 130).RGBA()
	wantR, wantG, wantB, wantA := source.At(200, 130).RGBA()
	if gotR == wantR && gotG == wantG && gotB == wantB && gotA == wantA {
		t.Fatal("expected annotation pixels to differ from the input")
	}
}

func TestAnnotateFITSCreatesSameFormatCopy(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.fits")
	output := filepath.Join(directory, "annotated.fits")
	writeTestFITS(t, input, 180, 130)

	_, _, _, original, err := readFITSPixels(input)
	if err != nil {
		t.Fatal(err)
	}
	err = Annotate(Config{
		Input: input, Output: output, Corner: "bottom-right", FontSize: 11,
		Metadata: Metadata{Author: "A. Observer", Exposure: "30 s"},
	})
	if err != nil {
		t.Fatal(err)
	}
	width, height, _, annotated, err := readFITSPixels(output)
	if err != nil {
		t.Fatal(err)
	}
	if width != 180 || height != 130 {
		t.Fatalf("output dimensions changed: got %dx%d", width, height)
	}
	if len(annotated) != len(original) {
		t.Fatalf("output pixel count changed: got %d, want %d", len(annotated), len(original))
	}
	changed := 0
	for i := range original {
		if original[i] != annotated[i] {
			changed++
		}
	}
	if changed == 0 {
		t.Fatal("expected FITS annotation to change image pixels")
	}
}

func TestAnnotateRejectsOverwriteAndFormatMismatch(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.tif")
	output := filepath.Join(directory, "output.fits")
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
	if err := Annotate(Config{
		Input: input, Output: output, Corner: "bottom-right", FontSize: 11,
		Metadata: Metadata{Author: "A"},
	}); err == nil || !strings.Contains(err.Error(), "same image format") {
		t.Fatalf("expected format mismatch error, got %v", err)
	}
	if err := Annotate(Config{
		Input: input, Output: input, Corner: "bottom-right", FontSize: 11,
		Metadata: Metadata{Author: "A"},
	}); err == nil || !strings.Contains(err.Error(), "different") {
		t.Fatalf("expected same-path error, got %v", err)
	}
}

func writeTestFITS(t *testing.T, path string, width, height int) {
	t.Helper()
	cards := []string{
		fmt.Sprintf("%-8s= %20s", "SIMPLE", "T"),
		fmt.Sprintf("%-8s= %20d", "BITPIX", -64),
		fmt.Sprintf("%-8s= %20d", "NAXIS", 2),
		fmt.Sprintf("%-8s= %20d", "NAXIS1", width),
		fmt.Sprintf("%-8s= %20d", "NAXIS2", height),
		fmt.Sprintf("%-8s", "END"),
	}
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
