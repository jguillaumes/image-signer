# AGENTS.md

This file provides guidance to agents when working with code in this repository.

## Stack

Go module `image-signer` (in `go/`) with cgo. Requires **CFITSIO** (via `pkg-config cfitsio`) and **Qt 6** (`pkg-config Qt6Widgets`) plus C/C++ compilers. On macOS: `brew install cfitsio qtbase`.

## Repository layout

- `go/` — Go implementation, Flatpak manifest (`go/org.jguillaumes.image-signer.yml`) and Linux packaging. **Run every Go command from `go/`.**
- `swift/` — native macOS SwiftUI app (SwiftPM, `swift build` / `swift test` from `swift/`). FITS goes through the `CFitsBridge` C target, which mirrors the Go CFITSIO helpers.
- `scripts/` — release packaging scripts used by CI; `assets/` — shared icons; `docs/` — cross-cutting notes (security review, original Swift migration plan).
- Each edition has its own `README.md` (user guide with a UI mock-up) and `TECHNICAL.md` (maintainer guide); the root `README.md` only compares them and links to both. Update the one for the edition you change.

## Commands

Run from `go/`:

```sh
go test ./...          # run all tests
go vet ./...           # static analysis
go build ./cmd/image-signer
go run ./cmd/image-signer         # launch GUI
go run ./cmd/image-signer -h      # CLI help
```

**Single package test:**
```sh
go test ./internal/annotator/...
go test -run TestAnnotateTIFF ./internal/annotator/
```

FITS tests require the CFITSIO dev library because `fits.go` uses cgo — they cannot be skipped.

**Before committing:** `gofmt` changed Go files, then `go test ./...` and `go vet ./...`.

## Architecture

```
go/cmd/image-signer/     CLI entry + argument dispatch (GUI vs CLI)
go/internal/annotator/   Shared processing: Config, Metadata, Annotate(), format writers
go/internal/gui/         Qt Widgets GUI (settings_bridge.cpp/go for QSettings workaround)
```

Both CLI and GUI share `annotator.Config` / `annotator.Annotate()`. The GUI runs annotation on a worker goroutine and brings the result back to the Qt event loop via a timer.

## Supported formats

| Input  | Output       |
|--------|-------------|
| TIFF   | TIFF, JPEG, PNG |
| FITS   | JPEG, PNG (no TIFF output) |
| JPEG   | JPEG, PNG |

## Critical Patterns

- **`settings_bridge.cpp`** exists because MIQT's generated `QAnyStringView` convenience wrapper does not retain the backing `QString` while `QSettings` uses it. All `QSettings` string operations must go through the C++ bridge functions in that file — do not call QSettings string methods directly from Go.

- **Output safety**: Writers stage to a temp file in the destination dir, then hard-link or rename on success. The input/output equality check is enforced even with `Overwrite: true`.

- **FITS row order**: FITS stores row 0 at the bottom; the overlay is top-down. `fitsDisplayImage` applies `fitsY = height - 1 - y`. Any new FITS pixel code must apply the same inversion.

- **EXIF flow** (`exif.go`): `buildExifBlob()` in `annotate.go` extracts or synthesises the blob, then `mergeMetadataIntoExif` overwrites user-visible tags. EXIF errors are non-fatal (blob becomes nil). JPEG and PNG output inject EXIF; TIFF output currently does not (known limitation — `golang.org/x/image/tiff` has no EXIF write API and manual IFD patching corrupts the file).

- **FITS EXIF synthesis**: `fitsNumericData.totalExposureSeconds()` returns `nStack × expTime`. This total goes into the EXIF `ExposureTime` rational tag, not the per-frame value. The human-readable `Metadata.Exposure` string remains `"N subs of X seconds"`.

- **TIFF output format**: `annotateTIFF` converts the `*image.NRGBA` canvas to `*image.RGBA` via `toRGBA()` before encoding. `golang.org/x/image/tiff` encodes NRGBA with `ExtraSamples=alpha`, which many decoders reject. This conversion is mandatory.

- **`OutputFormat`** zero value is `"jpeg"` (the default). `JPEGQuality` zero value is `80` (via `normalizeJPEGQuality`). `BoxWidthPercent` zero value is `20%`. These are sentinels — do not validate them as "required".

- **FITS datetime in GUI**: `showMetadata` calls `formatDateTimeForDisplay(detected.DateTime)` to convert ISO 8601 to system-locale short format before setting any GUI field. The raw ISO value is never shown in the GUI. `conflictingFITSMetadata` is called with the already-formatted value so the string comparison is consistent. `autoMetadata.DateTime` also stores the formatted string. The CLI receives the raw ISO value unchanged.

- **New image formats**: `imageFormat()` in `annotate.go` dispatches on extension. `Annotate()` switch controls which input→output combinations are allowed. `ReadMetadata` and `decodeInputImage` both need new cases. `buildExifBlob` may need a new branch.

## Code Style

- Tests use `package annotator` (white-box), not `package annotator_test`.
- Test helpers call `t.Helper()`.
- Errors are wrapped with `fmt.Errorf("context: %w", err)` or created with `errors.New()`.
- Exported types/funcs have doc comments; unexported helpers do not require them.

## CLI

`-format` flag (default `jpeg`) replaces the old `-jpeg` bool flag. `-jpeg-quality` is kept but only applies when `-format jpeg`.

`-datetime` is always passed through to the annotator as-is. FITS files supply ISO 8601 (`"yyyy-MM-ddTHH:mm:ss"`). The CLI `-h` text documents this.

## GUI Settings Keys

| Key | Type | Description |
|-----|------|-------------|
| `output-format` | string | `"jpeg"`, `"png"`, or `"tiff"` |
| `jpeg-quality` | int | 10–100 in steps of 10 |
| `input-file-filter` | string | last selected file dialog filter |
| `initial-directory` | string | last used directory |
| `font-color` | string | `#RRGGBBAA` |
| `textbox-width-percent` | int | 1–100 |

## Packaging

- macOS arm64 DMG: `./scripts/build-macos-dmg.sh [version]` (builds the Swift app in `swift/`; requires `swift`, `pkg-config` with CFITSIO, `codesign`; bundles `libcfitsio`)
- Linux amd64 tarball: `./scripts/build-linux-tarball.sh 1.0.0`
- Flatpak manifest: `go/org.jguillaumes.image-signer.yml` (KDE 6.10 runtime, bundles CFITSIO)
- CI only builds on `workflow_dispatch` or published GitHub Release; pushes to `master` do **not** trigger builds.
