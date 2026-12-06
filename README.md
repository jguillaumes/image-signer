# Image Signer User Guide

Image Signer draws a compact metadata textbox onto a FITS or TIFF image and
saves the result as a separate image file. It has a native desktop GUI and a
command-line interface.

> **FITS images are scientific data.** A visible textbox changes pixel values
> in the annotated copy. Keep the original file for analysis; Image Signer
> never intentionally overwrites the input.

## What the textbox contains

The textbox can include:

- Date/time
- Instrument
- Exposure
- Author
- Copyright

Empty fields are omitted. The textbox can be placed in any image corner and
its font size can be adjusted. Long values wrap to fit within the textbox.

## Requirements

- Go 1.26.1 or newer
- CFITSIO development files discoverable with `pkg-config` as `cfitsio`
- A C compiler and the platform build requirements for Fyne

On macOS with Homebrew:

```sh
brew install cfitsio
```

See the [Fyne setup guide](https://docs.fyne.io/started/) for platform-specific
desktop build requirements.

## Start the GUI

From the project directory, run:

```sh
go run ./cmd/image-signer
```

You can also run `go run ./cmd/image-signer gui`.

1. Select an input FITS or TIFF image.
2. Choose where to save the annotated copy. By default, the app suggests a
   filename with `_annotated` added before the extension.
3. Enter any metadata fields you want to display.
4. Choose the textbox corner and font size.
5. Select **Create annotated copy**.

The app reports an error if the input cannot be read, the output path is
invalid or already exists, or the textbox cannot fit in the image.

## Use the command line

For example:

```sh
go run ./cmd/image-signer \
  -input observation.fits \
  -datetime "2026-12-06 11:38:00" \
  -instrument "Telescope A" \
  -exposure "30 s" \
  -author "A. Observer" \
  -copyright "Copyright 2026 A. Observer" \
  -corner bottom-right \
  -font-size 11
```

Without `-output`, the result is written beside the input as
`observation_annotated.fits`. The output extension must identify the same
format as the input. Existing output files are not overwritten.

Run `go run ./cmd/image-signer -h` to see all options:

| Option | Default | Description |
| --- | --- | --- |
| `-input` | — | Input FITS or TIFF path (required) |
| `-output` | `<input>_annotated` | Output path; extension must match the input format |
| `-datetime` | Current local date and time | Text for the date/time field |
| `-instrument` | Empty | Text for the instrument field |
| `-exposure` | Empty | Text for the exposure field |
| `-author` | Empty | Text for the author field |
| `-copyright` | Empty | Text for the copyright field |
| `-corner` | `bottom-right` | One of `top-left`, `top-right`, `bottom-left`, `bottom-right` |
| `-font-size` | `11` | Requested font size from 7 to 24; it may be reduced to fit |

## Supported image behavior

### FITS

The first non-empty 2D image HDU is annotated. Pixel values are modified to
render the dark textbox and white text. Other HDUs and their headers are
copied; the modified HDU checksum is updated. Higher-dimensional images are
not annotated.

The FITS HDU is read and written through CFITSIO. Keep an untouched source
copy if the pixel values are important to your analysis.

### TIFF

The decoded raster is annotated and saved as TIFF. Image dimensions and the
visible image are retained, but ancillary TIFF tags and the original
compression settings are not currently preserved.

## Troubleshooting

- **CFITSIO not found:** install its development package and check that
  `pkg-config --modversion cfitsio` succeeds.
- **Fyne build error:** install the platform-specific prerequisites in the
  Fyne setup guide.
- **Output already exists:** choose a different output path; the tool will not
  overwrite it.
- **No FITS image found:** the file must contain a non-empty 2D image HDU.
- **Textbox too large:** shorten the metadata values or use a larger image.

For build, test, and implementation details, see [TECHNICAL.md](./TECHNICAL.md).
