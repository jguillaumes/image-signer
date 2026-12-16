# Plan: Live Preview Pane for the Go/Qt GUI

## Overview

Add a live image preview pane to the Go/Qt desktop GUI, mirroring the preview
already present in the Swift/macOS edition. The window will be restructured from
a fixed-size single-column form into a horizontal split view: the left pane
shows the annotated preview (updated automatically as the user types or changes
settings), while the right pane contains the existing metadata and settings form
in a scroll area. Flip and rotate transform buttons will appear below the
preview. The preview re-renders after a 300 ms debounce whenever any metadata
field or annotation setting changes.

### Scope

- Go edition only (`go/internal/annotator/` and `go/internal/gui/`).
- No changes to the Swift edition, CLI, or test helpers.
- No new dependencies — Qt6Widgets (`QSplitter`, `QLabel`/`QPixmap`,
  `QScrollArea`, `QTimer`) and the Go standard library are sufficient.

### Architecture Constraints (from AGENTS.md)

- `annotator` package must stay Qt-free and cgo-free (except `fits.go`).
- All widget mutations must happen on the Qt event-loop thread; heavy work runs
  in a goroutine and delivers its result via a buffered channel polled by a
  `QTimer`.
- `settings_bridge.cpp` is the only safe path for `QSettings` string operations.

---

## Sub-Tasks

---

### Sub-Task 1 — Expose an in-memory preview render function in the annotator package

**Status:** `[ ] pending`

**Intent**

The annotator package already contains `compositeAnnotation` (in `tiff.go`),
which composites the text overlay onto a decoded source image entirely in memory
and returns `*image.NRGBA`. This function and `decodeInputImage` (in `jpeg.go`)
are both unexported. To allow the GUI to render previews without file I/O, we
expose a new exported function `RenderPreview`.

**Expected Outcomes**

- A new exported function `RenderPreview(source image.Image, cfg Config) (*image.NRGBA, error)`
  exists in the `annotator` package.
- It delegates entirely to the existing `compositeAnnotation`.
- `cfg.Input`, `cfg.Output`, and `cfg.Overwrite` are ignored; only visual fields
  (`Corner`, `FontSize`, `FontColor`, `BoxWidthPercent`, `Metadata`) are used.
- The annotator package remains Qt-free and cgo-free (no new imports).
- Existing tests still pass.

**Todo List**

1. Add `RenderPreview(source image.Image, cfg Config) (*image.NRGBA, error)` to
   `annotate.go` (or a new `preview.go` file), delegating to `compositeAnnotation`.
2. Export `DecodeInputImage(input string) (image.Image, error)` as a thin wrapper
   around the existing unexported `decodeInputImage`, so the GUI can load the
   source image before calling `RenderPreview`.
3. Run `go vet ./...` and `go test ./...` from `go/`.

**Relevant Context**

- `compositeAnnotation` — `go/internal/annotator/tiff.go`
- `decodeInputImage` — `go/internal/annotator/jpeg.go`
- `annotate.go` already imports `image` and `image/color`; no new imports needed.

---

### Sub-Task 2 — Add image transform support to the annotator package

**Status:** `[ ] pending`

**Intent**

The Swift app lets the user flip or rotate the loaded image before export. To
support this in the Go GUI, we add a small `Transform` type and an `Apply`
function to the `annotator` package so that the GUI can rotate/flip the decoded
`image.Image` before passing it to `RenderPreview` and later to `Annotate`.
The transform is kept in the annotator package (pure Go, no Qt) so it can be
used by both the preview path and the export path.

**Expected Outcomes**

- A `Transform` struct (or type) in the annotator package with four operations:
  flip horizontal, flip vertical, rotate left 90°, rotate right 90°.
- An `Apply(img image.Image) image.Image` method that returns the transformed
  image; the identity transform returns the original unchanged.
- `Config` gains an optional `Transform` field (zero value = identity).
- `Annotate()` applies the transform to the decoded source image before
  compositing.
- Tests cover each operation at the pixel level (similar to
  `ImageTransformTests` in the Swift edition).

**Todo List**

1. Create `go/internal/annotator/transform.go` with `Transform` struct and
   `Apply(img image.Image) image.Image`.
2. Add `Transform Transform` field to `Config` in `annotate.go`.
3. In each format-specific annotate function (JPEG, PNG, TIFF, FITS path),
   apply `cfg.Transform.Apply` to the decoded source image before compositing.
4. Write unit tests in `go/internal/annotator/transform_test.go`.
5. Run `go vet ./...` and `go test ./...`.

**Relevant Context**

- `Annotate()` in `annotate.go` calls per-format functions (`annotateJPEG`,
  `annotatePNG`, `annotateTIFF`) which each call `decodeInputImage` then
  `compositeAnnotation`.
- Swift reference implementation: `ImageTransform.swift` in
  `swift/ImageSigner/Core/`.
- AGENTS.md: transform is not persisted; it resets when a new image loads.

---

### Sub-Task 3 — Restructure the Go GUI window layout

**Status:** `[ ] pending`

**Intent**

Replace the current fixed-size single-column `QWidget` with a resizable
`QSplitter` horizontal layout. The left pane holds the preview image label and
transform buttons; the right pane wraps the existing form content in a
`QScrollArea`. The window changes from a fixed 700×680 to a resizable window
with a sensible minimum size (~1100×650).

**Expected Outcomes**

- The window is resizable; `SetFixedSize` is replaced with `SetMinimumSize` and
  an initial `Resize`.
- A `QSplitter` (horizontal) is the top-level content widget.
- Left pane (`QWidget` inside the splitter):
  - A `QLabel` configured with `SetAlignment(AlignCenter)` and
    `SetScaledContents(false)` to display a `QPixmap` scaled to fit.
  - Four transform buttons: Flip Horizontal, Flip Vertical, Rotate Left,
    Rotate Right (disabled when no image is loaded).
  - A "Live Preview" caption label.
- Right pane: a `QScrollArea` containing the existing `QGroupBox` widgets
  (Image files, Annotation) and the bottom action bar, unchanged in content.
- All existing functionality (browse, metadata form, format/quality, export)
  continues to work exactly as before.
- `go build ./cmd/image-signer` succeeds; the app opens and displays the
  split layout.

**Todo List**

1. Replace `window.SetFixedSize2(700, 680)` with `SetMinimumSize` +
   `Resize` (e.g. 1150 × 680).
2. Create a `QSplitter` (horizontal) and set it as the central content of the
   root layout.
3. Build the left pane widget: `QVBoxLayout` containing a `QLabel` preview
   area (fixed placeholder text "No image loaded"), transform `QPushButton`
   row, and "Live Preview" caption.
4. Wrap the existing form content (the two `QGroupBox` widgets + action bar)
   in a `QScrollArea` and add it as the right pane of the splitter.
5. Set initial splitter sizes (e.g. 50 / 50 or 45 / 55).
6. Set transform buttons disabled initially.

**Relevant Context**

- `gui.go` `Run()` function: `window.SetFixedSize2(700, 680)` at line 34;
  root `QVBoxLayout` at line 41.
- MIQT Qt6 package: `qt.NewQSplitter3(qt.Horizontal, ...)`,
  `qt.NewQScrollArea(...)`, `qt.NewQLabel3(...)`, `QLabel.SetPixmap(...)`.

---

### Sub-Task 4 — Wire live preview rendering into the GUI

**Status:** `[ ] pending`

**Intent**

Connect the preview `QLabel` to the annotator's new `RenderPreview` function.
Whenever any metadata field, annotation setting, or transform changes, the GUI
starts a 300 ms debounce timer; when it fires, a goroutine calls
`annotator.DecodeInputImage` + `transform.Apply` + `annotator.RenderPreview`,
encodes the result as PNG into a `QPixmap`, and passes it back to the Qt thread
via a channel polled by a second `QTimer`. The preview label is updated with
the new pixmap, scaled to fit the pane.

**Expected Outcomes**

- Changing any metadata field or annotation setting while an image is loaded
  triggers a debounced preview re-render (300 ms delay).
- Loading a new image triggers an immediate preview re-render.
- The preview label shows a scaled-to-fit annotated image.
- If no image is loaded the label shows a placeholder message.
- The "Create annotated copy" button still works independently and is unaffected.
- The debounce timer is reset (restarted) on each change, so rapid typing does
  not flood goroutines.
- Only one preview goroutine runs at a time; a generation counter (or cancelled
  flag) discards stale results if a newer render has started.

**Todo List**

1. Add a debounce `QTimer` (single-shot, 300 ms) in `Run()`; factor a
   `schedulePreviewUpdate()` helper that restarts it.
2. Call `schedulePreviewUpdate()` from every `OnTextChanged`, `OnActivated`,
   and `OnClicked` callback that affects annotation output (metadata fields,
   format, quality, corner, width, font size, font color).
3. Also trigger an immediate preview update when browse selects a new input
   file (after metadata is populated).
4. Implement `renderPreview()`: reads current field values, calls
   `annotator.DecodeInputImage`, applies the current transform, calls
   `annotator.RenderPreview`, encodes the result to PNG bytes in memory
   (`image/png`), builds a `QPixmap` from those bytes
   (`QPixmap.LoadFromData`), scales it with `QPixmap.Scaled` to fit the label
   dimensions keeping aspect ratio (`qt.KeepAspectRatio`), and sets it on the
   preview `QLabel`.
5. Run `renderPreview` in a goroutine; deliver `QPixmap` back via a buffered
   channel polled by a `QTimer` at 50 ms (following the existing worker
   pattern).
6. Add a generation counter (`sync/atomic` `int64`) to discard stale results:
   increment on every new render start, capture the value in the goroutine
   closure, and discard the delivered result if the current counter differs.
7. Wire transform button clicks: each button updates a package-level
   `currentTransform annotator.Transform` variable, re-applies it to the
   cached decoded source image, and calls `schedulePreviewUpdate()` with
   zero delay (immediate).
8. Disable transform buttons when no image is loaded; enable after load.

**Relevant Context**

- Existing worker pattern: `gui.go` lines 450–480 (create button goroutine +
  `QTimer` poll).
- `annotator.RenderPreview` and `annotator.DecodeInputImage` from Sub-Task 1.
- `annotator.Transform` from Sub-Task 2.
- AGENTS.md: all widget updates must happen inside the `QTimer.OnTimeout`
  callback, never directly from a goroutine.
- `QPixmap.LoadFromData` accepts a `[]byte`; PNG encoding from `image/png` is
  pure Go with no cgo.

---

### Sub-Task 5 — Update documentation and CHANGELOG

**Status:** `[ ] pending`

**Intent**

Keep the user guide, maintainer guide, and changelog accurate after the new
feature lands.

**Expected Outcomes**

- `go/README.md` documents the preview pane and transform buttons.
- `go/TECHNICAL.md` describes the debounce/worker pattern for preview rendering
  and the new `RenderPreview` / `DecodeInputImage` / `Transform` annotator
  API.
- `CHANGELOG.md` has a new entry for the version that ships this feature.

**Todo List**

1. Update `go/README.md`: add preview pane and transform buttons to the window
   description table; mention the live update behaviour.
2. Update `go/TECHNICAL.md`: describe the preview rendering pipeline, the
   debounce timer, the generation-counter stale-result guard, and the new
   annotator exports.
3. Add a `CHANGELOG.md` entry.

**Relevant Context**

- `go/README.md` and `go/TECHNICAL.md` describe the Go edition only.
- Follow the style of existing entries in `CHANGELOG.md`.
