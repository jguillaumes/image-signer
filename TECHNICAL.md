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
2. `Annotate` validates required paths, font size, corner, path distinction,
   output nonexistence, and matching input/output formats.
3. `makeOverlay` creates the semi-transparent dark panel and text. It wraps
   long lines and reduces the requested font size down to 7 if required.
4. The format-specific writer renders the overlay and publishes a new file.

### FITS implementation

`fits.go` is the cgo boundary to CFITSIO. It selects the first non-empty 2D
image HDU, reads its pixel data as `double`, blends the overlay into those
values, copies the FITS file, replaces the selected image data, and updates
that HDU's checksum. Pixel coordinate conversion accounts for FITS row order
when mapping the top-down textbox raster to the FITS image.

The visible annotation necessarily changes scientific pixel values. CFITSIO
converts values to and from the original HDU representation when reading and
writing; preserve the untouched input for quantitative use.

### TIFF implementation

`tiff.go` decodes the TIFF raster using Go's image package, composites the
textbox, and encodes a new TIFF using Deflate compression. The current writer
does not preserve metadata tags or source compression choices.

### Output safety

Writers create a temporary file in the destination directory and publish it
with a hard link. This keeps the final publication on the same filesystem
and avoids replacing a file that appears at the destination during
processing. Temporary files are cleaned up on errors. Keep output creation
non-overwriting unless the UX and safety implications of a change are
explicitly addressed.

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
- FITS annotations modify image pixels; they are not metadata-only overlays.
- TIFF ancillary tags and original compression settings are not retained.
- Fyne and cgo make builds dependent on native platform tooling and libraries.
