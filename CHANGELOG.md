# Changelog

Notable project changes are recorded here by release version.

## 1.2.0 - 2026-12-17

### Added

- **"Use input folder as output folder" checkbox** in the bottom toolbar of the
  Swift macOS app, next to the Export button. When checked, the save dialog
  always opens in the directory of the loaded input file, overriding any
  previously saved output directory. The checkbox state is persisted with the
  rest of the settings.

## 1.1.1 - 2026-12-16

### Changed

- The export save dialog now opens in the directory of the loaded input file
  when no previous output directory has been saved yet (Swift edition).

## 1.1.0 - 2026-12-12

### Added

- Title line is now rendered in **bold** in the annotation textbox
  (Swift edition). `AnnotationRenderer` introduces `AnnotationLine` to carry a
  per-line bold flag through the wrap and draw pipeline; word-wrap measurements
  use the bold font for bold lines so widths remain accurate.

### Fixed

- Crash on image load: `AppState` is now `@MainActor`-isolated, preventing
  `@Published` mutations from firing on a cooperative thread pool thread and
  triggering an AppKit menu-bar rebuild off the main thread (SIGABRT /
  `NSCalendarDate initWithCoder`).

## 1.1.0-rc.3 - 2026-12-11

### Added

- Native macOS SwiftUI app in `swift/` with live preview, FITS/TIFF/JPEG/PNG
  input, JPEG/PNG/TIFF export, selectable textbox corner, font, size and colour,
  persisted settings and metadata, and flip/rotate buttons for the image.

### Changed

- The macOS DMG is now built from the native Swift app and bundles CFITSIO; the
  Go/Qt edition remains the source of the Linux Flatpak and tarball.
- The repository is split into `go/` and `swift/`, each with its own README and
  maintainer guide, plus a master README at the root.

## 1.1.0-rc.2 - 2026-12-08

### Fixed

- Prevent GUI crashes from explicitly deleted `QDateTime` and `QUrl` wrappers
  whose MIQT finalizers remained installed.
- Preserve raw bytes for TIFF/EXIF `UNDEFINED` tags when carrying metadata to
  output files; EXIF copy errors remain non-fatal and are logged.

## 1.0.0 - 2026-12-07

### Added

- Full-row processing textbox and an option to export annotated TIFF or FITS
  images as JPEGs with selectable 10-100% quality in 10% increments (default
  80%).
- Button to open the selected output directory in the system file navigator.
- The input file selector remembers the last-selected file type filter.

## 1.0.0-rc.1 - 2026-12-06

### Fixed

- The GUI asks before replacing non-empty date/time, instrument, or exposure
  values that differ from detected FITS metadata.
- FITS image discovery now checks image extensions and 2D images with
  singleton trailing axes instead of only an exact two-dimensional primary HDU.
- RGB FITS cubes and 2D Bayer/CFA image guards added: RGB cubes use R, G, B
  planes; recognized 2D Bayer-pattern images are refused.

### Added

- Optional bold title as the first line of the annotation textbox, configurable
  in the GUI or with the CLI `-title` option.
- Replaced the Fyne desktop GUI with a Qt Widgets GUI connected to metadata
  detection, annotation, overwrite confirmation, and persisted settings.
- GUI confirmation before replacing an existing output and an explicit
  `-overwrite` CLI flag.
- Best-effort metadata detection from FITS headers and TIFF/EXIF tags to
  prefill GUI fields and provide CLI defaults.
- Location and processing fields, FITS/EXIF location detection, and OS-managed
  persistence for location, instrument, processing, author, copyright, and
  font color, font size, textbox position, and last-used file-dialog directory.
- Small, Medium, Wide, and custom textbox width choices; presets are 10%, 20%,
  and 30% of image width, with Medium as the persisted default.
- A fixed-size, system-themed GUI with grouped sections, standard action icons,
  and reduced interface text size.
- Transparent textbox backgrounds and selectable font color in the GUI and
  CLI, defaulting to white; the GUI previews the color with a swatch.
- Larger textbox font presets: Small now uses the former Medium size, and
  Extra large and Huge options are available.
- Native desktop GUI and command-line interface for creating annotated image
  copies.
- A build script for compressed, ad-hoc-signed macOS arm64 DMGs; packages are
  not notarized.
- Public-domain release under Creative Commons CC0 1.0 Universal.
- Beginner-oriented source comments explaining the CLI/GUI flow and image
  processing implementations.
- FITS support through CFITSIO and TIFF raster support.
- Editable date/time, instrument, exposure, author, and copyright fields.
- Adjustable textbox corner and font size.
- The rendered copyright line now includes a leading `©` symbol.
- Output-path validation that protects the input and refuses to overwrite an
  existing destination.
- User and maintainer guides.
