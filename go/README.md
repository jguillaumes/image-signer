# Image Signer (Go / Qt) User Guide

This is the cross-platform edition (Linux and macOS) with a Qt Widgets GUI and
a command-line interface. The native macOS app is documented in
[../swift/README.md](../swift/README.md); the [repository README](../README.md)
compares both.

Image Signer draws a compact metadata textbox onto a FITS, TIFF, or JPEG image
and saves the result as a separate image file. It has a desktop GUI and a
command-line interface.

> **FITS images are scientific data.** A visible textbox changes pixel values
> in the annotated copy. Keep the original file for analysis; Image Signer
> never intentionally overwrites the input.

## GUI mock-up

![Image Signer GUI mock-up with an output format selector, JPEG quality slider, and Open folder button](./assets/gui-mockup.svg)

## What the textbox contains

The textbox can include:

- Title (rendered in bold as the first line)
- Date/time
- Location
- Instrument
- Exposure
- Processing
- Author
- Copyright

The optional **Title** is drawn without a field label as the first line of the
textbox and uses bold type.

Empty fields are omitted. The textbox can be placed in any image corner and
its font size, font color, and maximum width can be adjusted. The GUI offers
Small (10%), Medium (20%), Wide (30%), and Custom width choices. Custom accepts
any whole percentage from 1 to 100; Medium is the default. The textbox
background is fully transparent, so only the text is drawn over the image.
Long values wrap to fit. The GUI shows the selected font color as a swatch.
Copyright text is prefixed with `©` unless it already starts with that symbol.
The **Output format** selector chooses JPEG (the default), PNG, or TIFF.
The JPEG quality slider ranges from 10% to 100% in 10% increments and
defaults to 80%; it is only enabled for JPEG. FITS images are linearly
stretched from their finite pixel range for display; RGB FITS cubes retain
their three color planes. JPEG export flattens transparency onto white. JPEG
and PNG output carry EXIF metadata, merged with the values shown in the form:
copied from a JPEG or TIFF source, or built from the FITS exposure and site
coordinates. TIFF output does not currently carry EXIF.

When you select an input, Image Signer tries to fill these fields from its
metadata. FITS keywords include `DATE-OBS`, observatory/site names or
coordinates, `INSTRUME`, `EXPTIME`, `NSTACK`, and `OBSERVER`. When both
`NSTACK` and `EXPTIME` are present, exposure is shown as
“{NSTACK} subs of {EXPTIME} seconds”. TIFF and JPEG EXIF tags include
date/time, GPS coordinates, camera make/model, exposure, artist, and
copyright. Processing is available for manual entry. Fields without matching
metadata stay empty, except date/time falls back to the current time. You can
edit any detected value.
For CLI use, explicitly supplied options take precedence over file metadata.
The GUI remembers your title, location, instrument, processing, author,
copyright, font color, font size, textbox width, textbox position, output
format and JPEG quality, the last-selected input file type, and the last-used
directory for its file dialogs using Qt's platform settings.
Metadata auto-filled from an image is not saved as a preference. The CLI uses
the Medium (20%) textbox width. The desktop window has a compact fixed size.
For FITS input, when detected date/time, instrument, or exposure differs from
a non-empty GUI value, the GUI asks before replacing it with the FITS value.

## Requirements

- Go 1.26.1 or newer
- CFITSIO development files discoverable with `pkg-config` as `cfitsio`
- Qt 6.4 or newer with Qt Widgets discoverable as `Qt6Widgets` through `pkg-config`
- C and C++ compilers for cgo and MIQT

On macOS with Homebrew:

```sh
brew install cfitsio qtbase
```

Qt and CFITSIO development files must be available to `pkg-config` at build
time.

## Start the GUI

From this (`go/`) directory, run:

```sh
go run ./cmd/image-signer
```

You can also run `go run ./cmd/image-signer gui`.

1. Select an input FITS, TIFF, or JPEG image.
2. Choose where to save the annotated copy. By default, the app suggests a
   filename with `_annotated` added before the extension, using the extension
   of the chosen **Output format** (`.jpg`, `.png`, or `.tif`/`.tiff`). Pick the
   format and, for JPEG, adjust the quality slider. Use **Open folder** to open
   the output directory in your system file navigator.
3. Enter any metadata fields you want to display.
4. Choose the textbox corner, width, and font size.
5. Select **Create annotated copy**.

The app reports an error if the input cannot be read, the output path is
invalid, or the textbox cannot fit in the image. If the output already
exists, it asks before replacing it.

## Linux release packages

Newly published GitHub releases include Linux x86_64 Flatpak and binary
`.tar.gz` assets alongside the macOS DMG (which contains the native app
described in [../swift/README.md](../swift/README.md)). The tarball contains distro-specific
dependency installation commands for Debian/Ubuntu, Fedora, Arch Linux, and
openSUSE; see
[the Linux package instructions](./packaging/linux/README.txt). The Flatpak
uses the KDE runtime and can be installed with Flatpak from the downloaded
bundle. Each package includes a copy of the [LICENSE](../LICENSE).

## Use the command line

For example, from this directory:

```sh
go run ./cmd/image-signer \
  -input observation.fits \
  -title "NGC 2026" \
  -datetime "2026-12-06 11:38:00" \
  -location "Paranal Observatory" \
  -instrument "Telescope A" \
  -exposure "30 s" \
  -processing "Calibrated and stacked" \
  -author "A. Observer" \
  -copyright "Copyright 2026 A. Observer" \
  -corner bottom-right \
  -font-size 22 \
  -font-color "#FFD700"
```

Without `-output`, the result is written beside the input as
`observation_annotated.jpg` (JPEG is the default format). Use `-format png` or
`-format tiff` for the other formats; the output extension must match the
format. JPEG quality defaults to 80 and can be set with `-jpeg-quality` from 10
to 100 in steps of 10 (only with `-format jpeg`). FITS values are linearly
stretched from their finite pixel range for display. Existing output files are
not replaced unless `-overwrite` is supplied. The input file itself can never
be used as the output path.

Run `go run ./cmd/image-signer -h` to see all options:

| Option | Default | Description |
| --- | --- | --- |
| `-input` | — | Input FITS, TIFF, or JPEG path (required) |
| `-output` | `<input>_annotated.jpg` | Output path; its extension must match `-format` |
| `-title` | Empty | Title shown in bold on the first line |
| `-datetime` | Image metadata, then current local date/time | Text for the date/time field |
| `-location` | Image metadata, otherwise empty | Observing site or location |
| `-instrument` | Empty | Text for the instrument field |
| `-exposure` | Empty | Text for the exposure field |
| `-processing` | Empty | Text describing image processing |
| `-author` | Empty | Text for the author field |
| `-copyright` | Empty | Text for the copyright field |
| `-corner` | `bottom-right` | One of `top-left`, `top-right`, `bottom-left`, `bottom-right` |
| `-font-size` | `22` | Requested font size from 7 to 48; it may be reduced to fit |
| `-font-color` | `#FFFFFF` | Text color as a six-digit `#RRGGBB` value |
| `-format` | `jpeg` | Output format: `jpeg`, `png`, or `tiff` |
| `-jpeg-quality` | `80` | JPEG quality from 10 to 100 in steps of 10 (only with `-format jpeg`) |
| `-overwrite` | `false` | Replace an existing output file |

In the GUI, Image Signer asks for confirmation before replacing an existing
output. The CLI never prompts; it only replaces an existing output when
`-overwrite` is specified.

The GUI presets are **Small (18)**, **Medium (22)**, **Large (26)**,
**Extra large (30)**, and **Huge (34)**. Small now uses the previous Medium
size, while the default selection is the larger Medium preset.

## Supported image behavior

| Input | Output |
| --- | --- |
| TIFF | TIFF, PNG, JPEG |
| JPEG | PNG, JPEG |
| FITS | PNG, JPEG |

FITS is input-only: the annotated copy is always a rendered raster image, and
the FITS file itself is never written.

### FITS

The first non-empty 2D image HDU is rendered, including 2D image extensions
and 2D images with singleton trailing axes. Pixel values are linearly stretched
from their finite range to 8 bits; FITS stores its first row at the bottom,
which is corrected for display. RGB FITS cubes with R, G, B in the third axis
keep their color. Higher-dimensional images with multiple non-singleton axes
are not supported. Metadata is read from FITS keywords, with common aliases
accepted for date, location, exposure, observer, and telescope. Two-dimensional
Bayer/CFA FITS images are rejected when recognized through common Bayer or CFA
header keywords. The file is read through CFITSIO.

### TIFF

The decoded raster is annotated with the transparent textbox and saved in the
chosen format. JPEG output is flattened onto white. Ancillary TIFF tags and the
original compression settings are not preserved in TIFF output. Metadata is
read from classic TIFF/EXIF tags, including GPS coordinates when available.

### JPEG

The JPEG is decoded, annotated, and written as JPEG or PNG. EXIF metadata is
read to fill the form and carried into the output, merged with the form values.

## Troubleshooting

- **CFITSIO not found:** install its development package and check that
  `pkg-config --modversion cfitsio` succeeds.
- **Qt build error:** install the Qt Widgets development files and confirm
  `pkg-config --modversion Qt6Widgets` succeeds.
- **Output already exists:** confirm replacement in the GUI, or pass
  `-overwrite` on the CLI.
- **No FITS image found:** the file must contain a non-empty 2D (or RGB cube) image HDU.
- **Textbox too large:** shorten the metadata values or use a larger image.

For build, test, and implementation details, see [TECHNICAL.md](./TECHNICAL.md).

## License

Image Signer is dedicated to the public domain under [CC0 1.0 Universal](../LICENSE).
