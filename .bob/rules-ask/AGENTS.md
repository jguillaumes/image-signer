# AGENTS.md — Ask mode

This file provides guidance to agents when working with code in this repository.

## Non-obvious documentation context

- **`go/TECHNICAL.md`** (Go/Qt edition) and **`swift/TECHNICAL.md`** (native macOS app) are the authoritative maintainer references — it covers build prerequisites, the full processing flow, format-specific implementation notes, output safety design, and change guidelines. The `README.md` is the user guide. When answering questions about internals, prefer `TECHNICAL.md`.

- **The GUI and CLI share the exact same processing entry point** (`annotator.Annotate`). There is no separate GUI-only code path for image writing.

- **`settings_bridge.cpp` / `settings_bridge.go`** are not a general cgo example — they exist to work around a specific MIQT string-lifetime bug with `QSettings`. Do not cite them as a pattern for other Qt calls.

- **FITS pixel modification is by design, not a bug**: FITS annotations physically alter scientific pixel values (luminance blend). The docs explicitly warn users to keep the original for quantitative use.

- **TIFF output loses metadata and compression**: the writer re-encodes with Deflate and drops all source TIFF tags. This is a known, documented limitation, not an oversight.

- **The Flatpak bundles CFITSIO** (it's not a runtime dependency loaded from the host). The tarball and DMG link against the host CFITSIO.
