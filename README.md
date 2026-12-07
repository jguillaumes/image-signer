# Image Signer User Guide

Image Signer draws a compact metadata textbox onto a FITS or TIFF image and
saves the result as a separate image file. It has a native desktop GUI and a
command-line interface.

> **FITS images are scientific data.** A visible textbox changes pixel values
> in the annotated copy. Keep the original file for analysis; Image Signer
> never intentionally overwrites the input.

## GUI mock-up

![Image Signer GUI mock-up with a full-width processing field, JPEG quality slider, and Open folder button](./assets/gui-mockup.svg)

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
The GUI's **Save annotated copy as JPEG** option exports a JPEG instead of
retaining the input format. Its quality slider ranges from 10% to 100% in
10% increments and defaults to 80%. FITS images are linearly stretched from
their finite pixel range for display; RGB FITS cubes retain their three color
planes. JPEG export flattens transparency onto white and does not preserve
source metadata.

When you select an input, Image Signer tries to fill these fields from its
metadata. FITS keywords include `DATE-OBS`, observatory/site names or
coordinates, `INSTRUME`, `EXPTIME`, `NSTACK`, and `OBSERVER`. When both
`NSTACK` and `EXPTIME` are present, exposure is shown as
“{NSTACK} subs of {EXPTIME} seconds”. TIFF/EXIF tags include
date/time, GPS coordinates, camera make/model, exposure, artist, and
copyright. Processing is available for manual entry. Fields without matching
metadata stay empty, except date/time falls back to the current time. You can
edit any detected value.
For CLI use, explicitly supplied options take precedence over file metadata.
The GUI remembers your title, location, instrument, processing, author,
copyright, font color, font size, textbox width, textbox position, JPEG export
selection and quality, the last-selected input file type, and the last-used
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

From the project directory, run:

```sh
go run ./cmd/image-signer
```

You can also run `go run ./cmd/image-signer gui`.

1. Select an input FITS or TIFF image.
2. Choose where to save the annotated copy. By default, the app suggests a
   filename with `_annotated` added before the extension. Select **Save
   annotated copy as JPEG** and adjust the quality slider if needed. Use
   **Open folder** to open the output directory in your system file navigator.
3. Enter any metadata fields you want to display.
4. Choose the textbox corner, width, and font size.
5. Select **Create annotated copy**.

The app reports an error if the input cannot be read, the output path is
invalid, or the textbox cannot fit in the image. If the output already
exists, it asks before replacing it.

## Linux release packages

Newly published GitHub releases include Linux x86_64 Flatpak and binary
`.tar.gz` assets alongside the macOS DMG. The tarball contains distro-specific
dependency installation commands for Debian/Ubuntu, Fedora, Arch Linux, and
openSUSE; see
[the Linux package instructions](./packaging/linux/README.txt). The Flatpak
uses the KDE runtime and can be installed with Flatpak from the downloaded
bundle. Each package includes a copy of the [LICENSE](./LICENSE).

## Use the command line

For example:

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
`observation_annotated.fits`. Use `-jpeg` to instead write
`observation_annotated.jpg`; JPEG quality defaults to 80 and can be set with
`-jpeg-quality` from 10 to 100 in steps of 10. FITS values are linearly
stretched from their finite pixel range for JPEG display; source metadata is
not preserved. Existing output files are not replaced unless `-overwrite` is
supplied. The input file itself can never be used as the output path.

Run `go run ./cmd/image-signer -h` to see all options:

| Option | Default | Description |
| --- | --- | --- |
| `-input` | — | Input FITS or TIFF path (required) |
| `-output` | `<input>_annotated` | Output path; extension must match the input unless `-jpeg` is used |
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
| `-jpeg` | `false` | Export a JPEG instead of the input format |
| `-jpeg-quality` | `80` | JPEG quality from 10 to 100 in steps of 10 |
| `-overwrite` | `false` | Replace an existing output file |

In the GUI, Image Signer asks for confirmation before replacing an existing
output. The CLI never prompts; it only replaces an existing output when
`-overwrite` is specified.

The GUI presets are **Small (18)**, **Medium (22)**, **Large (26)**,
**Extra large (30)**, and **Huge (34)**. Small now uses the previous Medium
size, while the default selection is the larger Medium preset.

## Supported image behavior

### FITS

The first non-empty 2D image HDU is annotated, including 2D image extensions
and 2D images with singleton trailing axes. Pixel values are modified to
render the selected font color as grayscale text; FITS image data is scalar
and cannot retain RGB color. The textbox background is transparent. Other
HDUs and their headers are copied; the modified HDU checksum is updated.
Higher-dimensional images with multiple non-singleton axes are not annotated. Metadata is read from FITS
keywords, with common aliases accepted for date, location, exposure, observer,
and telescope.
Two-dimensional Bayer/CFA FITS images are rejected when recognized through
common Bayer or CFA header keywords. RGB FITS cubes with R, G, B in the third
axis are supported.

The FITS HDU is read and written through CFITSIO. Keep an untouched source
copy if the pixel values are important to your analysis.

### TIFF

The decoded raster is annotated with transparent background and selected
font color, then saved as TIFF by default. With JPEG export enabled, the image
is flattened onto white and saved at the selected quality. Image dimensions
and visible content are retained, but ancillary TIFF tags and the original
compression settings are not currently preserved. Metadata is read from
classic TIFF/EXIF tags, including GPS coordinates when available.

## Troubleshooting

- **CFITSIO not found:** install its development package and check that
  `pkg-config --modversion cfitsio` succeeds.
- **Qt build error:** install the Qt Widgets development files and confirm
  `pkg-config --modversion Qt6Widgets` succeeds.
- **Output already exists:** confirm replacement in the GUI, or pass
  `-overwrite` on the CLI.
- **No FITS image found:** the file must contain a non-empty 2D image HDU.
- **Textbox too large:** shorten the metadata values or use a larger image.

For build, test, and implementation details, see [TECHNICAL.md](./TECHNICAL.md).

## License

Image Signer is dedicated to the public domain under [CC0 1.0 Universal](./LICENSE).
