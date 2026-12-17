# Security Review

**Date:** 2026-12-08 (Go edition) · 2026-12-17 (Swift edition added)

## Result

No substantiated security vulnerabilities were identified in either edition.
`govulncheck` reported no vulnerabilities reachable from the Go application code.
The Swift edition has no third-party Swift package dependencies; its only external
C dependency is the system-installed CFITSIO library (also shared with the Go edition).

## Scope

| Edition | Artefacts reviewed |
|---------|--------------------|
| Go      | Production Go code, dependency manifest and reachable dependencies, GitHub Actions workflows, packaging/build configuration |
| Swift   | All production Swift sources (`swift/ImageSigner/`), C bridge (`swift/Sources/CFitsBridge/fits_bridge.c` + `fits_bridge.h`), `Package.swift` |

---

## Go Edition Findings

| # | Severity | File | Lines | Vulnerability | Confidence |
|---|----------|------|-------|---------------|------------|
| — | — | — | — | No confirmed findings | — |

---

## Swift Edition Findings

| # | Severity | File | Lines | Vulnerability | Confidence |
|---|----------|------|-------|---------------|------------|
| — | — | — | — | No confirmed findings | — |

---

## Swift Edition — Detailed Analysis

### File I/O and Output Safety

[`ImageWriter.writeImage()`](../swift/ImageSigner/Core/ImageWriter.swift:8) stages output to a hidden
temp file (`.filename.tmp`) in the destination directory, then renames it atomically.
The `defer` block removes the temp file on any failure path.
This mirrors the Go edition's staging pattern and prevents partial writes reaching the final path.

There is **no input/output equality check** in the Swift edition: `ImageProcessor.annotate()`
([`ImageProcessor.swift:37`](../swift/ImageSigner/Core/ImageProcessor.swift:37)) accepts
any output URL without verifying it differs from the input URL.
The UI's save panel (`NSSavePanel`) effectively prevents the user from selecting the same path
through normal interaction (the default name carries an `_annotated` suffix and the panel
starts in the same directory), but the guard is entirely in the UI layer rather than enforced
in the writer.  This is a low-severity concern for the current desktop-only use case.

### FITS C Bridge

[`fits_bridge.c`](../swift/Sources/CFitsBridge/fits_bridge.c) is a thin read-only wrapper
around CFITSIO.  All string outputs are written through `snprintf` with explicit size bounds;
no `strcpy`/`sprintf` calls are present.  Fixed-size CFITSIO buffers (`FLEN_VALUE`,
`FLEN_STATUS`) are only used for CFITSIO's own internal reads and are not written back to
caller-supplied buffers directly.

Dimension arithmetic is guarded on the Swift side before the pixel buffer is allocated:
[`FitsSupport.swift:40–43`](../swift/ImageSigner/Core/FitsSupport.swift:40) rejects
`width × height × depth` products that would overflow `Int`, preventing an over-read of the
pixel array returned by CFITSIO.

The `image_signer_read_exposure_key` and `image_signer_read_double_key` helpers use `strtod`
to parse string-encoded numerics from FITS headers.  The `end != str_value` check is applied
before the parsed value is used, so a malformed header value is silently discarded rather
than propagated as garbage.

### FITS Magic-Byte Check

[`FitsReader.isFITS()`](../swift/ImageSigner/Core/FitsSupport.swift:12) reads the first 9
bytes and compares them against the literal `"SIMPLE  ="`.  This is used to gate FITS
processing before passing the path to CFITSIO.  A file with that exact prefix but invalid
FITS content will reach CFITSIO, which will return a non-zero status and cause
`readPixels` to throw — no silent mis-processing.

### Unsafe Pointer Use (FITS Metadata)

[`FitsSupport.readMetadata()`](../swift/ImageSigner/Core/FitsSupport.swift:115) allocates
`UnsafeMutablePointer<CChar>` buffers manually and deallocates them in a `defer` block.
All seven pointers (including the error message buffer) are covered by a single `defer`
that calls `deallocate()` on each — no leak path was found.  The buffer size constant
(`errorBufferSize = 256`) is passed as the `size` argument to every C call that writes
into those buffers, bounding all writes.

### Settings Persistence

[`AppState`](../swift/ImageSigner/Models/AppState.swift:190) serialises `AppSettings` as
JSON into `UserDefaults`.  The stored data contains only UI preferences (format, quality,
font, colour, last-used directory paths) and user-entered metadata fields (title, author,
copyright, etc.).  No credentials, tokens, or sensitive personal data are stored.
The `lastInputDirectory` and `lastOutputDirectory` fields are plain filesystem paths;
they are used only as `NSSavePanel`/`NSOpenPanel` initial directories and are never
concatenated into shell commands or used in security-sensitive contexts.

### Image Data Handling

Images are decoded entirely by platform frameworks (`NSImage`, `CGImageSource`,
`NSBitmapImageRep`).  No custom parser handles JPEG, PNG, or TIFF bytes; malformed
raster files are rejected by the OS framework before any application code runs.

The pure-Swift fallback [`MetadataExtractor.extractFITSMetadata()`](../swift/ImageSigner/Core/MetadataExtractor.swift:104)
parses only the first FITS block (2 880 bytes).  This path is not currently reachable
from the production flow — `ImageLoader` delegates FITS files to `FitsReader`/`CFitsBridge`
rather than `MetadataExtractor` — but the method itself is safe: it iterates fixed-width
80-byte slices and stops at the `END` record or at the block boundary.

### Concurrency Model

All core actors (`ImageProcessor`, `ImageLoader`, `ImageWriter`, `AnnotationRenderer`,
`MetadataExtractor`) are declared as Swift `actor` types.  `AppState` is `@MainActor`.
No shared mutable state was identified outside the actor isolation boundaries provided
by the Swift concurrency model.

### Dependency Surface

`Package.swift` declares no third-party Swift package dependencies.  The only external C
library is CFITSIO, consumed as a system library via `pkg-config`.  CFITSIO is not
vendored; its security posture is the same as for the Go edition and subject to the same
host-system update process.
