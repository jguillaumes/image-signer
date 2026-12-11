// Package main starts the Image Signer GUI or command-line program.
package main

import (
	"flag"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"image-signer/internal/annotator"
	"image-signer/internal/gui"
)

func main() {
	// Running with no arguments, or with "gui", opens the desktop application.
	if len(os.Args) == 1 || (len(os.Args) > 1 && os.Args[1] == "gui") {
		if err := gui.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	flags := flag.NewFlagSet("image-signer", flag.ExitOnError)
	input := flags.String("input", "", "input FITS, TIFF, or JPEG image")
	output := flags.String("output", "", "output path (defaults to <input>_annotated)")
	title := flags.String("title", "", "title for the first line of the textbox")
	dateTime := flags.String("datetime", "", "date and time to display (defaults to image metadata or current time)")
	location := flags.String("location", "", "location name or coordinates")
	instrument := flags.String("instrument", "", "instrument name")
	exposure := flags.String("exposure", "", "exposure duration")
	processing := flags.String("processing", "", "processing or workflow description")
	author := flags.String("author", "", "author name")
	copyright := flags.String("copyright", "", "copyright text")
	corner := flags.String("corner", "bottom-right", "textbox corner: top-left, top-right, bottom-left, bottom-right")
	fontSize := flags.Int("font-size", 22, "textbox font size (7–48)")
	fontColorHex := flags.String("font-color", "#FFFFFF", "textbox font color in #RRGGBB format")
	format := flags.String("format", "jpeg", "output format: jpeg, png, or tiff")
	jpegQuality := flags.Int("jpeg-quality", 80, "JPEG quality: 10 to 100 in steps of 10 (only used with -format jpeg)")
	overwrite := flags.Bool("overwrite", false, "replace an existing output file")
	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: %s [flags]\n       %s gui\n\n", filepath.Base(os.Args[0]), filepath.Base(os.Args[0]))
		flags.PrintDefaults()
		fmt.Fprintln(flags.Output(), "\nNote: -datetime is always displayed as-is (ISO 8601 when read from FITS).")
		fmt.Fprintln(flags.Output(), "      The GUI reformats FITS datetimes using the system locale.")
	}
	_ = flags.Parse(os.Args[1:])

	if *input == "" {
		flags.Usage()
		os.Exit(2)
	}
	detected, err := annotator.ReadMetadata(*input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// Use image metadata as defaults. Values explicitly passed on the command
	// line take priority; date/time also falls back to the current local time.
	if *dateTime == "" {
		*dateTime = detected.DateTime
		if *dateTime == "" {
			*dateTime = time.Now().Format("2006-01-02 15:04:05")
		}
	}
	if *instrument == "" {
		*instrument = detected.Instrument
	}
	if *location == "" {
		*location = detected.Location
	}
	if *exposure == "" {
		*exposure = detected.Exposure
	}
	if *processing == "" {
		*processing = detected.Processing
	}
	if *author == "" {
		*author = detected.Author
	}
	if *copyright == "" {
		*copyright = detected.Copyright
	}
	fontColor, err := parseFontColor(*fontColorHex)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *output == "" {
		*output = annotator.DefaultOutputPath(*input, *format)
	}

	// A zero width percentage uses the annotator's Medium (20%) default.
	err = annotator.Annotate(annotator.Config{
		Input:        *input,
		Output:       *output,
		Corner:       *corner,
		OutputFormat: *format,
		JPEGQuality:  *jpegQuality,
		FontSize:     *fontSize,
		FontColor:    fontColor,
		Overwrite:    *overwrite,
		Metadata: annotator.Metadata{
			Title:      *title,
			DateTime:   *dateTime,
			Location:   *location,
			Instrument: *instrument,
			Exposure:   *exposure,
			Processing: *processing,
			Author:     *author,
			Copyright:  *copyright,
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Created %s\n", *output)
}

// parseFontColor converts a CLI #RRGGBB value into an opaque RGB color.
func parseFontColor(value string) (color.NRGBA, error) {
	if len(value) != 7 || value[0] != '#' {
		return color.NRGBA{}, fmt.Errorf("invalid font color %q: expected #RRGGBB", value)
	}
	rgb, err := strconv.ParseUint(value[1:], 16, 24)
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("invalid font color %q: expected #RRGGBB", value)
	}
	return color.NRGBA{
		R: uint8(rgb >> 16),
		G: uint8(rgb >> 8),
		B: uint8(rgb),
		A: 255,
	}, nil
}
