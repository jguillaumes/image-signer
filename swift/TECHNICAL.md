# Image Signer for macOS: Maintainer Guide

This document describes the native SwiftUI implementation and how to build,
test, package and extend it. User-facing documentation is in
[README.md](./README.md). The Go/Qt edition has its own guide in
[../go/TECHNICAL.md](../go/TECHNICAL.md).

## Prerequisites

- macOS 13 or later (the package declares `.macOS(.v13)`)
- Xcode with its command-line tools (Swift 5.9 or newer)
- CFITSIO, found through `pkg-config`: `brew install cfitsio`

No Go, Qt or `macdeployqt` is involved.

## Project layout

```text
Package.swift              SwiftPM manifest (app, C targets, tests)
ImageSigner/               The app target (SwiftUI + AppKit)
  ImageSignerApp.swift       @main entry, window and Settings scene
  Models/                    AppState (observable state), Models (data types)
  Views/                     ContentView (main window), SettingsView (⌘,)
  Core/                      ImageProcessor, ImageLoader, ImageWriter,
                             MetadataExtractor, AnnotationRenderer,
                             FitsSupport, ImageTransform
  Utils/                     ImageFormatDetector, color/NSImage helpers
Sources/CFITSIO/           System-library module map for libcfitsio
Sources/CFitsBridge/       C target with the CFITSIO helpers used by FitsSupport
ImageSignerTests/          XCTest unit tests
scripts/build-app.sh       Development .app bundle (see Packaging)
run-imagesigner.sh         Rebuild and launch the development bundle
assets/gui-mockup.svg      Mock-up used by README.md
```

Shared files live one level up: `../scripts/build-macos-dmg.sh` (the release
packaging script), `../assets/` (icons) and `../LICENSE`.

## Build, test and run

Run these commands from this directory:

```sh
swift build            # debug build
swift test             # unit tests
swift run              # launch the app from the terminal
./run-imagesigner.sh   # release build, wrap it in build/ImageSigner.app, open it
```

`.build/` and `build/` are generated and git-ignored.

## Architecture

`AppState` is the single `ObservableObject`. It owns the loaded image, the
metadata, the `AppSettings` and the current `ImageTransform`, and it drives an
`ImageProcessor` actor, which in turn uses the `ImageLoader`,
`MetadataExtractor`, `AnnotationRenderer` and `ImageWriter` actors.

**Loading** (`AppState.loadImage`): `ImageLoader` decodes the file (FITS goes
through `FitsReader`, everything else through `NSImage`), `ImageProcessor`
extracts metadata, and `AppState` merges it into the fields
(`ImageMetadata.merging(extracted:)`: only non-empty extracted values win) and
asks the user before replacing anything. The decoded pixels are kept as
`sourceImage`; `currentImage` is `sourceImage` with the transform applied.

**Preview**: every change to metadata, settings or transform calls
`updateAnnotationPreview()`, which renders the textbox onto `currentImage` with
`AnnotationRenderer`.

**Export**: `ImageProcessor.annotate` reloads the input from disk, applies
`config.transform`, renders the annotation and hands the result to
`ImageWriter`, so the export never depends on the preview bitmap.

### Annotation rendering

`AnnotationRenderer` draws on a new `NSImage` with `lockFocus`. The textbox has
no background; text is drawn in the chosen colour and font, in the chosen
corner, wrapped to `textboxWidthPercent` of the image width. Line height is
`fontSize + 3`. `NSFont(name:)` returns nil for the pseudo-name `System`, so
that name maps to `NSFont.systemFont`. The `©` prefix is added by the
Copyright text field binding in `ContentView`, not by the renderer.

Lines are modelled internally as `AnnotationLine { text: String; isBold: Bool }`.
`formatMetadataLines` tags the title line with `isBold: true` and all other
lines with `false`. The flag is propagated through word-wrap so continuation
lines of a long title stay bold. `drawTextLines` selects between `makeFont` and
`makeBoldFont` per line; `makeBoldFont` appends `-Bold` to the PostScript font
name and falls back to the regular weight or the system bold font if the named
bold face is unavailable.

### Image transform

`ImageTransform` is a flip/rotation group stored as *mirror (optional), then
`quarterTurns` clockwise*. The four operations act on the image as displayed
(a mirror after a rotation reverses it: `H∘Rᵏ = R⁻ᵏ∘H`), so eight orientations
cover everything. `apply(to:)` works on the `CGImage` pixels, so no resolution
is lost, and returns the same instance for the identity. The transform is
reset whenever a new image is loaded and is not persisted. Async results are
dropped if a newer click or image has overtaken them.

### FITS implementation

CFITSIO's `fits_*` entry points are function-like macros that Swift cannot
import, so the calls live in C. `Sources/CFitsBridge/fits_bridge.c` is a port
of the CFITSIO helpers in `../go/internal/annotator/fits.go` and keeps the same
behaviour:

- `image_signer_info` picks the first non-empty 2D or 3-plane image HDU
  (image or binary-table HDU), rejects 2D HDUs with Bayer/CFA keywords, and
  reports `ROWORDER = 'TOP-DOWN'`.
- `image_signer_read` reads the HDU as `float` (the Go code uses `double`; the
  display is 8-bit, so this halves memory for large files).
- `image_signer_read_metadata_full` walks every HDU and applies the keyword
  precedence documented in [README.md](./README.md#metadata-detection),
  including the quirk that numeric keywords stored as quoted strings are
  parsed.

`Sources/CFITSIO` is a `.systemLibrary` target (module map plus `shim.h`)
resolved through `pkg-config cfitsio`; `CFitsBridge` depends on it and the app
depends on `CFitsBridge`.

`FitsReader` (`Core/FitsSupport.swift`) converts the pixels to 8-bit RGB with a
linear stretch over the finite value range. FITS row 0 is the bottom of the
image, so rows are inverted (`fitsY = height - 1 - y`) unless the HDU declares
`ROWORDER = 'TOP-DOWN'`. Any new FITS pixel code must apply the same
inversion. Dates are shown with `displayDateTime`, which converts ISO 8601 to
the system's short format and leaves anything unparseable untouched.

### Metadata for other formats

JPEG, PNG and TIFF metadata comes from ImageIO (`CGImageSource`): EXIF
`DateTimeOriginal`/`DateTimeDigitized` (TIFF `DateTime` as a fallback), exposure
time and the TIFF `Make` as the instrument. `MetadataExtractor` also contains
a small pure-Swift FITS header parser (`extractFITSMetadata`); nothing calls it
any more because `FitsReader` replaced it, and it can be removed together with
its tests.

### Settings and persistence

`AppSettings` is `Codable` and stored as JSON in `UserDefaults` under the key
`AppSettings`, including the last metadata (`savedMetadata`), the input and
output directories, and the `useInputDirAsOutputDir` flag
(`"use-input-dir-as-output-dir"`). `AppState` saves it from `didSet` and
restores it in `init`. `CodingKeys` use the same kebab-case names as the Go
GUI's settings where an equivalent exists (`output-format`, `jpeg-quality`,
`font-color`, `textbox-width-percent`, `initial-directory`).

`AppSettings` uses the compiler-synthesised `Decodable`, so adding a
non-optional property makes every previously saved value fail to decode and
silently resets the user's settings. When you add a property, write a custom
`init(from:)` that uses `decodeIfPresent` with defaults.

SwiftUI's `fileImporter` cannot be given an initial directory, so the input
directory is stored but cannot be used to open the picker there; the save
panel does use the stored output directory.

### Output safety

`ImageWriter` writes to a hidden temporary file in the destination directory
and moves it into place afterwards, removing the temporary file on failure.
The save panel and an overwrite confirmation (`showOverwriteWarning`) guard
existing files. Unlike the Go implementation, nothing prevents the output path
from equalling the input path; see Known limitations.

## Tests

`swift test` runs the XCTest suite in `ImageSignerTests/`:

| File | Covers |
| --- | --- |
| `FitsReaderTests` | FITS signature check, row inversion and stretch, `ROWORDER`, keyword mapping and exposure string, date formatting (synthetic FITS files built in the test) |
| `ImageTransformTests` | Pixel mapping of each operation, and that all eight orientations compose consistently |
| `ModelsTests` | Metadata merge rules |
| `AnnotationRendererTests`, `ImageFormatTests`, `MetadataExtractorTests` | Renderer, format detection, legacy FITS header parser |

The FITS tests need CFITSIO installed because the bridge links it.

## Packaging

`../scripts/build-macos-dmg.sh [version]` builds the release DMG. It
requires `swift`, `pkg-config`, `otool`, `install_name_tool`, `codesign`,
`hdiutil` and `ditto`, and an arm64 Mac:

```sh
../scripts/build-macos-dmg.sh              # from an exact Git tag
../scripts/build-macos-dmg.sh 1.1.0-rc.3   # or with an explicit version
```

It runs `swift build -c release` in this directory, assembles
`../build/Image Signer.app` (Info.plist, icon), copies `libcfitsio` into
`Contents/Frameworks` and rewrites the executable's load path with
`install_name_tool` so the app does not need Homebrew, ad-hoc signs and verifies
the bundle, and writes `../dist/ImageSigner-<version>-arm64.dmg` with a copy of
`LICENSE`. The package is not Developer ID signed or notarized.

`scripts/build-app.sh` (used by `run-imagesigner.sh`) makes a quick
development bundle in `build/ImageSigner.app`. It does **not** bundle
CFITSIO, so that bundle only runs on a machine with Homebrew's `cfitsio`; use
the DMG script for anything you distribute.

The GitHub Actions workflow `build-packages.yml` runs the DMG script on a
`macos-15` runner after `brew install cfitsio`; it runs on a published release
or on manual dispatch, not on pushes.

## Making changes

- Keep image logic out of the views; put it in `Core/` behind the actors.
- New FITS pixel code must keep the bottom-up row inversion and the
  `ROWORDER` handling.
- Add focused tests for new behaviour, preferably in the existing test files.
- Update [README.md](./README.md), this guide and `../CHANGELOG.md` when
  behaviour, formats or dependencies change.

## Known limitations

- Exported JPEG and PNG files carry no EXIF; the Go edition writes artist,
  copyright, exposure time and GPS.
- The output path may equal the input path (after the overwrite prompt); the
  Go edition always refuses that.
- Only the first non-empty 2D (or RGB) image HDU of a FITS file is used;
  Bayer/CFA FITS is refused.
- FITS and all other inputs are exported as 8-bit rasters; no high-bit-depth
  output.
- There is no command-line mode.
- The metadata prompt is a single Replace/Keep question and the date does not
  fall back to the current time, unlike the Go GUI and CLI.
- The roadmap in [../docs/SWIFT_MIGRATION.md](../docs/SWIFT_MIGRATION.md) is the
  original migration plan and no longer matches the code layout.
