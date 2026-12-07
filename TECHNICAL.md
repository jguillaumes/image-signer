# Image Signer Maintainer Guide

This document describes the implementation and the steps for building,
testing, and extending Image Signer.

## Prerequisites

- Go 1.26.1 or newer (the module currently declares `go 1.26.1`)
- CFITSIO headers and library available through `pkg-config` as `cfitsio`
- Qt 6.4 or newer, with Qt Widgets available through `pkg-config` as `Qt6Widgets`
- C and C++ compilers for cgo and MIQT

On macOS with Homebrew, install the development dependencies with
`brew install cfitsio qtbase`.

## Project layout

```text
cmd/image-signer/       CLI entry point and process-level argument handling
internal/annotator/     Metadata model, textbox rendering, and image writers
internal/gui/           Qt Widgets GUI
```

All implementation packages are under `internal/`, so they are not intended
to be imported by external Go modules. The CLI and GUI share the same
`annotator.Config` and `annotator.Annotate` entry point.

## Reading the source

The source comments explain the main flow and the less obvious implementation
details. Start with `cmd/image-signer/main.go` to see how arguments select the
CLI or GUI. `internal/gui/gui.go` builds the Qt form, loads platform settings,
detects image metadata, and starts annotation on a worker goroutine. A Qt
timer brings the result back to the event loop before changing widgets. The
shared validation and textbox rendering are in `internal/annotator/annotate.go`.
Format-specific code is in `fits.go`, `tiff.go`, and `jpeg.go`; the TIFF
metadata parser is in `tiff_metadata.go`. FITS uses cgo to call CFITSIO, so
`fits.go` also shows how Go values and errors cross that boundary.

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

### macOS arm64 package

On an Apple Silicon Mac, install Go, Qt, and CFITSIO, with Qt Widgets and
CFITSIO available through `pkg-config`. The script also requires
`macdeployqt`, `codesign`, and the Xcode command-line tools.

Build from an exact Git tag, or supply a version explicitly:

```sh
./scripts/build-macos-dmg.sh
./scripts/build-macos-dmg.sh 1.0.0
```

The script creates an ad-hoc-signed app bundle in `build/` and a compressed
DMG in `dist/`, verifies the app signature and DMG checksum, and prints the
DMG's SHA-256 checksum. The package is not Developer ID signed or notarized;
macOS may require users to approve it on first launch. The DMG includes a
copy of `LICENSE` beside the app bundle.

### Linux amd64 packages

The GitHub Actions workflow builds the native binary tarball in Debian 12 to
provide a broadly compatible glibc baseline. The archive includes
`packaging/linux/README.txt` with runtime dependency installation commands
for common distributions and a copy of `LICENSE`. Build the same tarball
locally on Linux amd64 with `./scripts/build-linux-tarball.sh 1.0.0`.
On macOS, a persistent Podman builder named
`image-signer-linux-amd64-builder` can provide the Debian 12 environment.
On Apple Silicon, the amd64 build runs under emulation and the Qt bindings
need substantial memory. Configure the Podman machine with 8 GiB before
building (adjust as appropriate for the host):

```sh
podman machine stop
podman machine set --memory 8192
podman machine start
```

Create the container once from the repository root and install its build
dependencies and Go toolchain:

```sh
podman run -d --name image-signer-linux-amd64-builder \
  --restart=unless-stopped --platform linux/amd64 \
  -v "$PWD:/workspace" -w /workspace debian:12-slim sleep infinity
podman exec image-signer-linux-amd64-builder /bin/bash -lc '
  apt-get update &&
  DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    build-essential ca-certificates curl git libcfitsio-dev pkg-config qt6-base-dev tar
'
podman exec image-signer-linux-amd64-builder /bin/bash -lc '
  curl -fsSL -o /tmp/go.tar.gz https://go.dev/dl/go1.26.1.linux-amd64.tar.gz &&
  printf "%s  %s\n" \
    031f088e5d955bab8657ede27ad4e3bc5b7c1ba281f05f245bcc304f327c987a \
    /tmp/go.tar.gz | sha256sum -c - &&
  tar -C /usr/local -xzf /tmp/go.tar.gz &&
  ln -sf /usr/local/go/bin/go /usr/local/bin/go &&
  rm /tmp/go.tar.gz
'
```

Repeat builds reuse the container's installed packages and Go module cache.
Keep the Go build serialized to limit peak memory:

```sh
podman exec --workdir /workspace --env GOFLAGS=-p=1 --env GOMAXPROCS=1 \
  --env GOGC=20 --env GOMEMLIMIT=6GiB \
  image-signer-linux-amd64-builder ./scripts/build-linux-tarball.sh 1.0.0
```

The tarball is written to `dist/`.

The Flatpak manifest is `org.jguillaumes.image-signer.yml`; it builds CFITSIO
into the app, uses the KDE 6.10 runtime, and installs `LICENSE` under
`/app/share/licenses/org.jguillaumes.image-signer/`. Both Linux artifacts
target amd64.

The workflow builds all three packages when manually dispatched or when a
GitHub Release is published. Only the release event attaches the resulting
packages to that release. Pull requests and pushes to `master` do not trigger
this workflow.

## Processing flow

1. The command or GUI builds an `annotator.Config`.
2. `ReadMetadata` best-effort reads known metadata from the input; GUI values
   that have been manually changed are preserved, and explicit CLI values win.
3. `Annotate` validates required paths, font size, corner, path distinction,
   output nonexistence, and output format. Output normally matches the input;
   the JPEG option permits either supported input format to produce JPEG.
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

The GUI persists manually entered title, location, instrument, processing,
author, copyright, font color, font size, textbox width, textbox corner, JPEG
export selection and quality, the last-selected input file type, and the
last-used file-dialog directory through Qt's `QSettings` API. Auto-filled
metadata does not update these preferences. Qt
chooses the per-user settings location for the current OS.
`settings_bridge.cpp` performs string-key operations in C++ so each `QString`
remains alive while `QSettings` uses it;
MIQT's generated `QAnyStringView` convenience wrapper does not retain the
temporary backing string.

The GUI presets are 18, 22, 26, 30, and 34 points (Small through Huge). The
CLI defaults to 22; the renderer accepts sizes from 7 to 48. Textbox width
limits line wrapping to 10%, 20%, or 30% of the image width, or a custom
percentage from 1 to 100; the default is 20%.
The default font color is white. The GUI uses Qt's color dialog and the CLI
accepts a six-digit `#RRGGBB` color.

The GUI uses a compact fixed 700x680 window and Qt Widgets. Controls and
standard dialogs use Qt's platform style; the GUI does not apply custom
styling to the controls.

### FITS implementation

`fits.go` is the cgo boundary to CFITSIO. It selects the first non-empty 2D
image HDU, including image extensions and 2D images with singleton trailing
axes, reads its pixel data as `double`, blends the overlay into those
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

### JPEG implementation

`jpeg.go` creates a rendered JPEG at the selected quality (10-100 in steps of
10, default 80) from either a decoded TIFF or the first supported FITS image
HDU. FITS values are linearly stretched across the finite input range; scalar
images become grayscale and three-plane images become RGB with FITS row order
converted to top-down raster order. Transparent TIFF pixels are flattened
onto white before encoding. JPEG output does not preserve source metadata.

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

- Keep image processing independent of Qt UI code; put shared processing
  behavior in `internal/annotator`.
- Keep FITS/C-specific code isolated in `internal/annotator/fits.go`.
- Add focused tests for new image behavior, including the output format and
  preservation of the input.
- Update this guide and the user guide when supported formats, dependencies,
  options, or data-preservation behavior changes.
- Add user-visible changes to `CHANGELOG.md`.
- Run `gofmt` on changed Go files, then `go test ./...` and `go vet ./...`.

## Known limitations

- Only the first non-empty 2D FITS image HDU is annotated; higher-dimensional
  data with multiple non-singleton axes is not annotated.
- Two-dimensional Bayer/CFA FITS images are refused when Bayer or CFA headers
  are present; RGB cubes require R, G, B in the third axis.
- Metadata extraction handles classic TIFF, not BigTIFF.
- FITS annotations modify image pixels; they are not metadata-only overlays.
- TIFF ancillary tags and original compression settings are not retained.
- Qt, cgo, and CFITSIO make builds dependent on native platform tooling and libraries.
