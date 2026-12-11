# Image Signer macOS Native Rewrite (Swift/SwiftUI)

## Branch: `devel/swift/1.1`

This document outlines the migration from Qt6 C++ GUI to native macOS SwiftUI application while maintaining feature parity with the Go backend.

---

## 🎯 Objectives

- **Full feature parity** with current 1.0 release
- **Native macOS look & feel** using SwiftUI + AppKit
- **Reuse Go logic** where appropriate (via C bridges) or rewrite in Swift
- **Improved user experience** with modern macOS design patterns
- **Code maintainability** through Swift's type safety and conciseness

---

## 📦 Project Structure

```
ImageSigner/
├── Package.swift                      # SwiftPM manifest
├── ImageSigner/
│   ├── ImageSignerApp.swift           # @main entry point
│   ├── Models/
│   │   ├── Models.swift               # Data structures, enums, errors
│   │   └── AppState.swift             # Observable state management
│   ├── Views/
│   │   ├── ContentView.swift          # Main window (image + settings)
│   │   ├── SettingsView.swift         # Preferences window
│   │   └── Components/                # Reusable UI components (future)
│   ├── Core/
│   │   ├── ImageProcessor.swift       # Image loading, annotation, export
│   │   ├── MetadataExtractor.swift    # EXIF, FITS header parsing
│   │   ├── FITSDecoder.swift          # FITS format support
│   │   └── CFITSIOBridge.swift        # C interop for libcfitsio
│   └── Utils/
│       ├── FileHandler.swift          # File I/O, temp file management
│       ├── ImageFormatHelpers.swift   # Format-specific utilities
│       └── ColorExtensions.swift      # NSColor<->Hex conversions
└── ImageSignerTests/
    ├── ImageProcessorTests.swift
    ├── MetadataTests.swift
    └── FITSTests.swift
```

---

## 🚀 Implementation Phases

### Phase 1: UI Shell & State Management ✅ (Current)
- [x] SwiftUI app structure (ContentView, SettingsView)
- [x] AppState with Combine
- [x] Data models (ImageMetadata, AppSettings, enums)
- [x] File picker integration
- [ ] Settings persistence (UserDefaults)
- [ ] Error handling UI

### Phase 2: Image I/O Core
- [ ] JPEG/PNG/TIFF loading via AppKit ImageIO
- [ ] NSImage → pixel data conversion
- [ ] Format detection (file extension, magic bytes)
- [ ] Preview rendering in ContentView
- [ ] Image export (temp file staging)

### Phase 3: Metadata Extraction
- [ ] EXIF extraction (JPEGs, PNGs) using ImageIO
- [ ] FITS header parsing (manual or via CFITSIO)
- [ ] Metadata form population from loaded image
- [ ] EXIF synthesis for missing values

### Phase 4: Annotation & Overlay
- [ ] Text rendering on image canvas
- [ ] Configurable font, color, position
- [ ] FITS row-order handling (inversion)
- [ ] Multi-line text support
- [ ] Testable overlay logic

### Phase 5: Export & Format Writers
- [ ] TIFF writer (AppKit, convert NRGBA→RGBA if needed)
- [ ] JPEG writer with configurable quality
- [ ] PNG writer
- [ ] EXIF injection (JPEG, PNG)
- [ ] Atomic writes (temp file → rename/hardlink)

### Phase 6: Polish & Testing
- [ ] Settings persistence (UserDefaults)
- [ ] Error messages & recovery
- [ ] Performance optimization
- [ ] Unit tests for core logic
- [ ] Integration tests for formats
- [ ] macOS app signing & notarization prep

---

## 🔄 Go Backend Integration Decision

### Option A: Rewrite in Swift ✅ **RECOMMENDED**
**Pros:**
- Single language, easier maintenance
- Native performance, no cgo overhead
- Better error handling, type safety
- Simpler app distribution

**Cons:**
- Effort to rewrite imaging logic
- Loss of proven FITS/CFITSIO bindings

### Option B: Keep Go, Bridge via cgo
**Pros:**
- Reuse existing Go logic
- Faster initial prototype

**Cons:**
- Increased complexity (cgo + Swift interop)
- Harder to debug/maintain
- Threading model mismatch

### Option C: Hybrid (Recommended Approach)
- **Keep**: FITS/CFITSIO logic as a Swift wrapper around C
- **Rewrite**: Format-specific readers (JPEG, PNG, TIFF) using AppKit
- **Rewrite**: Annotation/overlay engine in Swift
- **Rewrite**: EXIF extraction/synthesis (simpler in Swift)

---

## 🛠️ Key Implementation Details

### Image Format Support

| Input  | Output       | Status |
|--------|------------|--------|
| TIFF   | TIFF, JPEG, PNG | Phase 2–5 |
| FITS   | JPEG, PNG  | Phase 3–5 |
| JPEG   | JPEG, PNG  | Phase 2–5 |
| PNG    | JPEG, PNG  | Phase 2–5 |

### Critical Patterns to Preserve

1. **FITS Row Order Inversion**
   - FITS stores row 0 at bottom; overlay is top-down
   - Apply `fitsY = height - 1 - y` when rendering

2. **EXIF Injection**
   - Build metadata blob via `buildExifBlob()`
   - Inject into JPEG/PNG via ImageIO
   - TIFF output has no EXIF write support (known limitation)

3. **Atomic File Writes**
   - Stage to temp file in destination directory
   - Rename/hardlink on success, cleanup on failure
   - Prevents corruption of existing files

4. **Settings Key Mapping**
   ```swift
   "output-format"       → AppSettings.outputFormat
   "jpeg-quality"        → AppSettings.jpegQuality
   "font-color"          → AppSettings.fontColor (hex string)
   "textbox-width-percent" → AppSettings.textboxWidthPercent
   "initial-directory"   → AppSettings.lastSelectedDirectory
   "input-file-filter"   → AppSettings.lastSelectedFileFilter
   ```

### Threading Model

- **UI**: Main thread (SwiftUI @Published properties)
- **Image loading**: Background Task (async/await)
- **Annotation**: Background actor (ImageProcessor)
- **Results**: MainActor.run { } to update UI

---

## 🧪 Testing Strategy

- **Unit tests** for image format detection, EXIF parsing, metadata synthesis
- **Integration tests** for complete annotation workflows
- **Comparison tests** against Qt/Go reference output (hex dump EXIF, pixel data)
- **Sample files**: FITS (test data), TIFF, JPEG, PNG variations

---

## 📋 Known Limitations & Notes

1. **FITS Support**
   - Requires CFITSIOBridge to C library or rewrite in pure Swift
   - Determine: include CFITSIO as SPM dependency or reimplement FITS decoder

2. **EXIF in TIFF**
   - AppKit's ImageIO does not expose TIFF EXIF write APIs
   - Current behavior: TIFF output has no metadata (matches Qt/Go limitation)

3. **Color Persistence**
   - `NSColor` is not `Codable`; convert to/from hex string in UserDefaults

4. **macOS Version**
   - Target: macOS 13.0+ (Ventura, modern SwiftUI features)
   - Minimum: macOS 12.0 if needed for older Macs

---

## ✅ Feature Checklist

- [ ] Image loading (TIFF, FITS, JPEG, PNG)
- [ ] Metadata extraction (EXIF, FITS headers)
- [ ] Metadata form input (text fields, pickers)
- [ ] Annotation rendering (text overlay with configurable appearance)
- [ ] JPEG quality slider
- [ ] Output format selection
- [ ] Export with file picker
- [ ] Settings persistence (UserDefaults)
- [ ] Error messages & recovery
- [ ] Preview in main window
- [ ] Dark mode support
- [ ] Accessibility (VoiceOver, keyboard navigation)

---

## 🔗 References

- **Apple Docs**: SwiftUI, AppKit ImageIO, UserDefaults
- **Existing Go Code**: `internal/annotator/` for logic reference
- **Qt GUI**: `internal/gui/` for UX inspiration
- **AGENTS.md**: Build commands, architecture notes

---

## Next Steps

1. Build Phase 2 (Image I/O): implement JPEG/PNG/TIFF loading
2. Add preview rendering to ContentView
3. Implement MetadataExtractor for format-specific metadata
4. Build Phase 3: FITS support (via CFITSIO or pure Swift decoder)
5. Build Phase 4: Annotation engine with text overlay
6. Full workflow test with sample images
