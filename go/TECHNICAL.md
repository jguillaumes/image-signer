# Image Signer (Go / Qt) Maintainer Guide

This document describes the Go implementation (CLI and Qt GUI) and the steps
for building, testing, and extending it. The native macOS app has its own
guide: [../swift/TECHNICAL.md](../swift/TECHNICAL.md). User-facing
documentation is in [README.md](./README.md).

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
packaging/linux/        Linux tarball README, desktop entry, AppStream metadata
org.jguillaumes.image-signer.yml   Flatpak manifest
```

Shared files live one level up: `../scripts/` (CI packaging scripts),
`../assets/` (icons) and `../LICENSE`.

All Go implementation packages are under `internal/`, so they are not intended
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

Run these commands from this directory (the Go module root):

```sh
go test ./...
go vet ./...
go build ./cmd/image-signer
```

The tests exercise textbox placement, TIFF, PNG and JPEG output, FITS pixel
rendering, EXIF handling, and input/output validation. FITS tests require the
local CFITSIO development library because the implementation uses cgo.

Launch the GUI with `go run ./cmd/image-signer` or inspect CLI options with
`go run ./cmd/image-signer -h`.

### macOS package

The macOS DMG is no longer built from this module: `scripts/build-macos-dmg.sh`
packages the native SwiftUI app in `../swift`. See
[../swift/TECHNICAL.md](../swift/TECHNICAL.md#packaging). Running the Go GUI on
macOS with `go run ./cmd/image-signer` still works for development.

### Linux amd64 packages

The GitHub Actions workflow builds the native binary tarball in Debian 12 to
provide a broadly compatible glibc baseline. The archive includes
`packaging/linux/README.txt` with runtime dependency installation commands
for common distributions and a copy of `LICENSE`. Build the same tarball
locally on Linux amd64 with `../scripts/build-linux-tarball.sh 1.0.0`
(from this directory) or `./scripts/build-linux-tarball.sh 1.0.0` (from the
repository root).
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

Create the container once from the repository root (not `go/`) and install its build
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
  image-signer-linux-amd64-builder ./scripts/build-linux-tarball.sh 1.0.0   # path relative to /workspace, the repository root
```

The tarball is written to `dist/`.

The Flatpak manifest is `org.jguillaumes.image-signer.yml` (in this directory); it builds CFITSIO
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
   output nonexistence, output format (`jpeg` by default, `png` or `tiff`) and
   that the output extension matches it. The input/output matrix is TIFF →
   TIFF, PNG or JPEG; JPEG → PNG or JPEG; FITS → PNG or JPEG.
4. `makeOverlay` creates transparent pixels with only the colored glyphs. It
   wraps long lines and reduces the requested font size down to 7 if required.
5. `buildExifBlob` extracts the source EXIF (TIFF, JPEG) or synthesises one
   from FITS numerics, then merges the final user-visible values into it. EXIF
   errors are non-fatal; the blob simply becomes nil.
6. The format-specific writer renders the overlay and publishes a new file.

`metadata.go` selects the metadata reader based on file extension. FITS values
are read from common header keywords and aliases. `tiff_metadata.go` reads the
classic TIFF IFD and EXIF tags directly, including rational exposure values;
it bounds directory sizes and file offsets before reading tag values. Location
is derived from FITS observatory/site names or coordinate keywords and from
TIFF/EXIF GPS coordinates. Processing has no reliable cross-format standard,
so it remains user-entered.

The GUI persists manually entered title, location, instrument, processing,
author, copyright, font color, font size, textbox width, textbox corner, output
format and JPEG quality, the last-selected input file type, and the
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

`fits.go` is the cgo boundary to CFITSIO and is read-only: the write path was
removed, so FITS is an input format only. `readFITSPixels` selects the first
non-empty 2D (or 3-plane) image HDU, including image extensions and 2D images
with singleton trailing axes, rejects 2D HDUs with Bayer/CFA keywords, and
reads the pixels as `double`. `fitsDisplayImage` linearly stretches the finite
range to 8 bits and flips FITS row order (`fitsY = height - 1 - y`, because
FITS row 0 is the bottom) into a top-down NRGBA image; any new FITS pixel code
must apply the same inversion. Scalar images become grayscale and three-plane
images become RGB.

`readFITSMeta` walks every HDU and fills the `Metadata` strings and a
`fitsNumericData` struct. The numeric values feed EXIF synthesis: the
`ExposureTime` rational is `nStack × expTime` (the total, not the per-frame
value), and the site latitude and longitude become GPS tags. The human-readable
`Metadata.Exposure` stays `"N subs of X seconds"`.

The annotated copy is a rendered raster, so the textbox never touches
scientific pixel values; keep the FITS file for quantitative work.

### TIFF, PNG and JPEG output

All three writers share the same flow: `decodeInputImage` produces an image,
`compositeAnnotation` draws the transparent overlay, and `writeNewOutput`
publishes the file safely.

- `tiff.go` encodes TIFF with Deflate compression. The canvas is converted from
  `*image.NRGBA` to `*image.RGBA` first because `golang.org/x/image/tiff`
  writes NRGBA with `ExtraSamples=alpha`, which many decoders reject. TIFF
  output does not carry EXIF (the library has no EXIF write API, and patching
  IFDs by hand corrupts the file) or source tags and compression choices.
- `png.go` writes a lossless PNG with the EXIF blob in an `eXIf` chunk.
- `jpeg.go` writes JPEG at the selected quality (10-100 in steps of 10, default
  80), flattening transparency onto white, with the EXIF blob injected.

`exif.go` holds the EXIF extraction, FITS synthesis and merge logic.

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
- Update this guide and [README.md](./README.md) when supported formats, dependencies,
  options, or data-preservation behavior changes.
- Add user-visible changes to `../CHANGELOG.md`.
- Run `gofmt` on changed Go files, then `go test ./...` and `go vet ./...`.

## Known limitations

- Only the first non-empty 2D (or RGB cube) FITS image HDU is used;
  higher-dimensional data with multiple non-singleton axes is not supported.
- Two-dimensional Bayer/CFA FITS images are refused when Bayer or CFA headers
  are present; RGB cubes require R, G, B in the third axis.
- Metadata extraction handles classic TIFF, not BigTIFF.
- FITS is input-only; the annotated copy is a rendered JPEG or PNG.
- TIFF output carries no EXIF, ancillary tags or original compression settings.
- Qt, cgo, and CFITSIO make builds dependent on native platform tooling and libraries.
