package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"image-signer/internal/annotator"
	"image-signer/internal/gui"
)

func main() {
	if len(os.Args) == 1 || (len(os.Args) > 1 && os.Args[1] == "gui") {
		if err := gui.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	flags := flag.NewFlagSet("image-signer", flag.ExitOnError)
	input := flags.String("input", "", "input FITS or TIFF image")
	output := flags.String("output", "", "output path (defaults to <input>_annotated)")
	dateTime := flags.String("datetime", time.Now().Format("2006-01-02 15:04:05"), "date and time to display")
	instrument := flags.String("instrument", "", "instrument name")
	exposure := flags.String("exposure", "", "exposure duration")
	author := flags.String("author", "", "author name")
	copyright := flags.String("copyright", "", "copyright text")
	corner := flags.String("corner", "bottom-right", "textbox corner: top-left, top-right, bottom-left, bottom-right")
	fontSize := flags.Int("font-size", 11, "textbox font size (7–24)")
	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: %s [flags]\n       %s gui\n\n", filepath.Base(os.Args[0]), filepath.Base(os.Args[0]))
		flags.PrintDefaults()
	}
	_ = flags.Parse(os.Args[1:])

	if *input == "" {
		flags.Usage()
		os.Exit(2)
	}
	if *output == "" {
		*output = annotator.DefaultOutputPath(*input)
	}

	err := annotator.Annotate(annotator.Config{
		Input:    *input,
		Output:   *output,
		Corner:   *corner,
		FontSize: *fontSize,
		Metadata: annotator.Metadata{
			DateTime:   *dateTime,
			Instrument: *instrument,
			Exposure:   *exposure,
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
