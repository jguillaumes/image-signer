# Image Signer for macOS (native SwiftUI app)

Image Signer draws a compact metadata textbox (title, date, location,
instrument, exposure, author, copyright and processing notes) onto an image and
saves the result as a separate file. This is the **native macOS edition**,
written with SwiftUI and AppKit. The cross-platform Go/Qt edition, which also
has a command-line interface, is documented in [../go/README.md](../go/README.md);
the [repository README](../README.md) compares both.

> **FITS images are scientific data.** The exported file is a rendered JPEG,
> PNG or TIFF with a visible textbox; it is not a FITS file and its pixels are
> stretched for display. Image Signer never writes FITS, but keep your original
> files for analysis.

## The window

![Image Signer macOS window: toolbar, live preview with flip and rotate buttons, metadata form, export settings and Export button](./assets/gui-mockup.svg)

| Area | What it does |
| --- | --- |
| **Toolbar** | **Select Image** opens a file; the file name is shown beside it. **Clear** unloads the image and empties the metadata fields. |
| **Live Preview** | Shows the image with the textbox exactly as it will be exported; it updates as you type or change a setting. |
| **Transform buttons** | Flip horizontally, flip vertically, rotate left, rotate right. |
| **Metadata** | Title, Date & Time, Location, Instrument, Exposure, Author, Copyright, plus a free-form **Processing** box. Empty fields are left out of the textbox. |
| **Export Settings** | Format, JPEG quality, textbox width, corner, text colour and font. |
| **Export** | A **"Use input folder as output folder"** checkbox (when ticked the save dialog always opens in the input file's directory) and the **Export** button that writes the annotated copy. |

## Installing

Download `ImageSigner-<version>-arm64.dmg` from the GitHub release, open it
and drag **Image Signer** to **Applications**. The app is self-contained (it
bundles the FITS library) and needs macOS 13 (Ventura) or later on an Apple
silicon Mac.

The package is ad-hoc signed but not notarized. The first time you open it,
macOS may block it: right-click the app and choose **Open**, or allow it under
**System Settings → Privacy & Security → Open Anyway**.

To build it yourself, see [TECHNICAL.md](./TECHNICAL.md).

## Using the app

1. Click **Select Image** and choose a JPEG, PNG, TIFF or FITS file. The
   preview appears on the left.
2. If the image carries metadata that differs from your fields, the app offers
   to use it (see [Metadata detection](#metadata-detection)).
3. Fix the orientation if needed with the buttons under the preview. They
   work on any file type, are applied to the exported image too, and reset
   when you load another image. This is the quick fix for a FITS file that
   was stored upside down.
4. Edit the metadata fields. The preview updates immediately.
5. Choose the export settings:
   - **Format**: JPEG, PNG or TIFF.
   - **Quality** (JPEG only): 10–100 % in steps of 10, default 80 %.
   - **Textbox**: maximum width of the textbox as a percentage of the image
     width, 1–100 %, default 20 %. Long values wrap to fit.
   - **Corner**: Top Left, Top Right, Bottom Left (default) or Bottom Right.
   - **Color**: text colour, white by default.
   - **Font**: opens a sheet to pick the typeface (System, Courier,
     Helvetica, Times New Roman, Verdana, Georgia, Arial) and the size
     (8–32 pt).
6. Click **Export**. The suggested name is the original name plus
   `_annotated` and the right extension, for example
   `MonkeyHead_annotated.png`. Tick **"Use input folder as output folder"**
   if you always want the save dialog to open in the same folder as the
   loaded image, regardless of where you last exported to.

The textbox background is fully transparent, so only the text is drawn over
the image. The Copyright field is prefixed with `©` automatically unless it
already starts with that symbol.

### Safety

- If the chosen file already exists, the app asks before overwriting it.
- Files are written to a temporary file first and moved into place only when
  the export succeeded, so a failed export does not leave a damaged file.
- **Choose a different name than the input file.** The app does not stop you
  from exporting over the original image if you pick the same path and
  confirm the overwrite prompt.

## Metadata detection

When you load an image the app reads whatever metadata it can. If that would
change any of your field values, it asks whether to **Replace** them or **Keep
Current** ones. Only the fields the image actually provides are replaced; the
others, such as Title and Processing, keep what you typed.

**FITS** headers are read from every HDU, with the same keyword rules as the
Go edition:

| Field | Keywords (first match wins) |
| --- | --- |
| Date & Time | `DATE-OBS`, then `DATE`; shown in your system's short date format |
| Location | `OBSERVAT`, `OBSERVATORY`, `SITENAME`, `LOCATION`; otherwise latitude/longitude from `SITELAT`/`LATITUDE`/`OBSGEO-B` and `SITELONG`/`LONGITUD`/`OBSGEO-L` |
| Instrument | `INSTRUME`, then `TELESCOP` |
| Exposure | “*N* subs of *X* seconds” when both `NSTACK` and `EXPTIME` exist, otherwise `EXPTIME`, then `EXPOSURE` |
| Author | `OBSERVER`, then `AUTHOR` |
| Copyright | `COPYRIGHT` |

**JPEG, PNG and TIFF** use their EXIF/TIFF tags: capture date, exposure time
and camera make (shown as the instrument).

## Supported files

| Format | Input | Output | Notes |
| --- | --- | --- | --- |
| JPEG | yes | yes | Quality 10–100 % |
| PNG | yes | yes | Lossless |
| TIFF | yes | yes | LZW compression |
| FITS | yes | no | First non-empty 2D image HDU, or an RGB cube (3 planes); export it as JPEG, PNG or TIFF |

FITS pixels are linearly stretched from their finite value range to 8 bits.
FITS stores its first row at the bottom; the app corrects for that (and
honours `ROWORDER = 'TOP-DOWN'`). Two-dimensional Bayer/CFA images are
refused with an explanation, as in the Go edition.

## What is remembered

Everything below is saved when you change it and restored the next time you
start the app: export format and quality, textbox width and corner, text
colour, font and size, all the metadata fields (including Processing), the
last output folder, and the state of the **"Use input folder as output
folder"** checkbox. When that checkbox is ticked the save dialog always opens
in the input file's directory; when it is unticked the dialog opens in the
last output folder (or the input file's directory if no output has been
exported yet). The transform buttons are deliberately *not* remembered,
because a rotation that suits one photo is usually wrong for the next.

The same defaults can be edited from **Image Signer → Settings** (⌘,).

## Troubleshooting

- **The app will not open:** it is not notarized; see
  [Installing](#installing).
- **“Failed to load image”:** the message says why. Common causes are a
  Bayer/CFA FITS image, a FITS file without a 2D image HDU, or a file that is
  not an image.
- **The FITS image is upside down or mirrored:** use the transform buttons
  below the preview.
- **Export fails:** check that you can write to the destination folder and
  that the disk is not full.
- **The preview is blank:** the file is probably not a supported image.

## Differences from the Go edition

| | Swift (macOS app) | Go (Linux / macOS) |
| --- | --- | --- |
| Interface | Native macOS GUI | Qt GUI and command line |
| EXIF in exported JPEG/PNG | not written | Artist, copyright, exposure and GPS written |
| Export over the input file | not blocked | blocked |
| Flip / rotate buttons | yes | no |
| Metadata prompt | one *Replace / Keep Current* question | asks only when date, instrument or exposure conflict |

## License

Image Signer is dedicated to the public domain under
[CC0 1.0 Universal](../LICENSE).
