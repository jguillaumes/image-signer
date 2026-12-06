# Image Signer Maintainer Guide

This document describes the implementation and the steps for building,
testing, and extending Image Signer.

## Prerequisites

- Go 1.26.1 or newer (the module currently declares `go 1.26.1`)
- CFITSIO headers and library available through `pkg-config` as `cfitsio`
- A C compiler for cgo
- Fyne's platform build requirements

On macOS with Homebrew, install CFITSIO with `brew install cfitsio`. Fyne's
platform prerequisites are listed in its
[setup guide](https://docs.fyne.io/started/).

## Project layout

```text
cmd/image-signer/       CLI entry point and process-level argument handling
internal/annotator/     Metadata model, textbox rendering, and image writers
internal/gui/           Native Fyne GUI
```

All implementation packages are under `internal/`, so they are not intended
to be imported by external Go modules. The CLI and GUI share the same
`annotator.Config` and `annotator.Annotate` entry point.

## Reading the source

The source comments explain the main flow and the less obvious implementation
details. Start with `cmd/image-signer/main.go` to see how arguments select the
CLI or GUI. `internal/gui/gui.go` builds the form, loads preferences, and
starts annotation work without blocking Fyne's event loop. The shared
validation and textbox rendering are in `internal/annotator/annotate.go`.
Format-specific code is in `fits.go` and `tiff.go`; the TIFF metadata parser
is in `tiff_metadata.go`. FITS uses cgo to call CFITSIO, so `fits.go` also
shows how Go values and errors cross that boundary.

## Qt Widgets prototype

`cmd/qt-prototype` is a separate Go module containing a visual Qt Widgets
mockup of the main form. It demonstrates platform-styled controls and native
file, color, and custom-width dialogs, but its Create button does not process
images. Keeping it in a nested module prevents Qt and MIQT from becoming
requirements for the main application or its normal test suite.

Install Qt 6 with its Widgets development files and make them visible to
`pkg-config`, then run the prototype from its directory:

```sh
cd cmd/qt-prototype
go run .
```

## Build and verification

Run these commands from the module root:

```sh
go test ./...
go vet ./...
go build ./cmd/image-signer
```

The tests exercise textbox placement, TIFF output, FITS pixel output, and
input/output validation. FITS tests require the local CFITSIO development
library because the implementation uses cgo.

Launch the GUI with `go run ./cmd/image-signer` or inspect CLI options with
`go run ./cmd/image-signer -h`.

## Processing flow

1. The command or GUI builds an `annotator.Config`.
2. `ReadMetadata` best-effort reads known metadata from the input; GUI values
   that have been manually changed are preserved, and explicit CLI values win.
3. `Annotate` validates required paths, font size, corner, path distinction,
   output nonexistence, and matching input/output formats.
4. `makeOverlay` creates transparent pixels with only the colored glyphs. It
   wraps long lines and reduces the requested font size down to 7 if required.
5. The format-specific writer renders the overlay and publishes a new file.

`metadata.go` selects the metadata reader based on file extension. FITS values
are read from common header keywords and aliases. `tiff_metadata.go` reads the
classic TIFF IFD and EXIF tags directly, including rational exposure values;
it bounds directory sizes and file offsets before reading tag values. Location
is derived from FITS observatory/site names or coordinate keywords and from
TIFF/EXIF GPS coordinates. Processing has no reliable cross-format standard,
so it remains user-entered.

The GUI persists manually entered location, instrument, processing, author,
copyright, font color, font size, and textbox width through Fyne's
`App.Preferences` API. Auto-filled metadata does not update these preferences.
Fyne manages the per-user storage location for the current OS; do not
hard-code a preferences path in the application.

The GUI presets are 18, 22, 26, 30, and 34 points (Small through Huge). The
CLI defaults to 22; the renderer accepts sizes from 7 to 48. Textbox width
limits line wrapping to 10%, 20%, or 30% of the image width, or a custom
percentage from 1 to 100; the default is 20%.
The default font color is white. The GUI uses Fyne's color picker, and the CLI
accepts a six-digit `#RRGGBB` color.

The GUI uses a fixed 720x620 window with padded, scrollable content and the
system-aware Fyne default theme at a reduced scale. Action buttons use standard
theme icons. Fyne draws its cross-platform controls rather than using native
widgets from each operating system.

### FITS implementation

`fits.go` is the cgo boundary to CFITSIO. It selects the first non-empty 2D
image HDU, reads its pixel data as `double`, blends the overlay into those
values, copies the FITS file, replaces the selected image data, and updates
that HDU's checksum. Pixel coordinate conversion accounts for FITS row order
when mapping the top-down textbox raster to the FITS image.

FITS stores scalar pixels, so RGB font colors are converted to luminance for
the visible annotation. The transparent overlay does not paint a background.
The visible annotation necessarily changes scientific pixel values. CFITSIO
converts values to and from the original HDU representation when reading and
writing; preserve the untouched input for quantitative use.

### TIFF implementation

`tiff.go` decodes the TIFF raster using Go's image package, composites the
transparent text overlay, and encodes a new TIFF using Deflate compression.
The TIFF output retains the chosen RGB font color. The current writer
does not preserve metadata tags or source compression choices.

### Output safety

Writers create a temporary file in the destination directory. Without
overwrite permission, the result is published with a hard link so a file
created at the destination during processing is not replaced. With overwrite
permission, the staged file replaces the destination after writing succeeds.
The GUI obtains permission through a confirmation dialog; the CLI requires
the explicit `-overwrite` flag. The input/output path equality check remains
in force regardless of overwrite permission. Temporary files are cleaned up
on errors.

## Making changes

- Keep image processing independent of Fyne UI code; put shared processing
  behavior in `internal/annotator`.
- Keep FITS/C-specific code isolated in `internal/annotator/fits.go`.
- Add focused tests for new image behavior, including the output format and
  preservation of the input.
- Update this guide and the user guide when supported formats, dependencies,
  options, or data-preservation behavior changes.
- Add user-visible changes to `CHANGELOG.md`.
- Run `gofmt` on changed Go files, then `go test ./...` and `go vet ./...`.

## Known limitations

- Only the first non-empty 2D FITS image HDU is annotated.
- Metadata extraction handles classic TIFF, not BigTIFF.
- FITS annotations modify image pixels; they are not metadata-only overlays.
- TIFF ancillary tags and original compression settings are not retained.
- Fyne and cgo make builds dependent on native platform tooling and libraries.
