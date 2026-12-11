# ImageSigner macOS (SwiftUI Native)

Native macOS application for annotating astronomical images with metadata overlays.

## Requirements

- **macOS 13.0+** (Ventura or later)
- **Xcode 15.0+** with Swift 5.9
- **Swift Package Manager** (included with Xcode)
- **CFITSIO** for FITS input (`brew install cfitsio`); it is bundled into the DMG by `scripts/build-macos-dmg.sh`

## Building

```bash
cd ImageSigner
swift build
```

## Running

### From Xcode

```bash
open ImageSigner.xcodeproj
# Then Cmd+R to build and run
```

### From Command Line

```bash
swift run
```

## Project Structure

```
ImageSigner/
├── ImageSigner/
│   ├── ImageSignerApp.swift          # App entry point (@main)
│   ├── Models/
│   │   ├── Models.swift              # Data structures
│   │   └── AppState.swift            # State management
│   ├── Views/
│   │   ├── ContentView.swift         # Main UI
│   │   ├── SettingsView.swift        # Preferences
│   │   └── Components/               # Reusable UI
│   ├── Core/
│   │   ├── ImageProcessor.swift      # Main orchestrator
│   │   ├── ImageLoader.swift         # Image I/O
│   │   └── ImageWriter.swift         # Format writers
│   └── Utils/
│       ├── ImageFormatDetector.swift # Format detection
│       └── NSImageExtensions.swift   # Helpers
└── ImageSignerTests/
    └── *Tests.swift
```

## Supported Formats

| Input  | Output            |
|--------|------------------|
| JPEG   | JPEG, PNG, TIFF   |
| PNG    | JPEG, PNG, TIFF   |
| TIFF   | JPEG, PNG, TIFF   |
| FITS   | JPEG, PNG, TIFF   |

## Development

### Running Tests

```bash
swift test
```

### Code Style

- Format with SwiftFormat (if installed):
  ```bash
  swiftformat --config .swiftformat ImageSigner/
  ```
- Follow Swift API Design Guidelines

### Key Patterns

- **State Management**: Observable using `@Published` properties
- **Async Operations**: Actor-based `ImageLoader`, `ImageWriter`, `ImageProcessor`
- **Error Handling**: Custom `ImageSignerError` enum
- **UI**: SwiftUI with Form, Picker, Slider controls

## Implementation Status

- ✅ Phase 1: UI Shell & State Management
- ✅ Phase 2: Image I/O Core (JPEG, PNG, TIFF loading + export)
- ⏳ Phase 3: Metadata Extraction (EXIF, FITS)
- ⏳ Phase 4: Annotation Engine (text overlay)
- ⏳ Phase 5: Polish & Testing

See [SWIFT_MIGRATION.md](/SWIFT_MIGRATION.md) for detailed roadmap.

## Migration from Qt

This is a native rewrite of the Qt/C++ GUI for the existing Go `annotator` backend. The Swift implementation:
- Replaces Qt6 Widgets with SwiftUI
- Reuses imaging logic from Go (via bridging if needed)
- Maintains feature parity with version 1.0

## License

[License from parent repository]
