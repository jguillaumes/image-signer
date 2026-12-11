# 🚀 Launching ImageSigner macOS App

## Quick Start (Recommended)

```bash
./run-imagesigner.sh
```

That's it! The app will launch in seconds.

---

## Alternative Launch Methods

### Via `open` command
```bash
open ImageSigner/build/ImageSigner.app
```

### Via Finder
1. Open Finder
2. Navigate to: `ImageSigner/build/`
3. Double-click `ImageSigner.app`

### From Xcode (dev builds)
```bash
cd ImageSigner
swift run ImageSigner
```

---

## What to Expect

✅ App window opens (might take 2-3 seconds on first launch)
✅ Beautiful native macOS interface
✅ Left panel: Image preview area
✅ Right panel: Settings and export options
✅ Top toolbar: File selection controls
✅ Bottom toolbar: Export button

---

## Basic Workflow

1. **Click "Select Image"** → Choose JPEG, PNG, or TIFF
2. **Preview appears** → Image shows on left side
3. **Configure export settings** → Format, quality, colors
4. **Click "Export"** → Choose output location
5. **Done!** → File saved with your settings

---

## First Time Setup

No setup needed! Just launch and start using.

Settings are automatically saved to:
```
~/Library/Preferences/org.jguillaumes.image-signer.swift.plist
```

Access settings via **Cmd+,** (Command+Comma)

---

## Troubleshooting

**App won't launch?**
- Ensure macOS 13.0 or later: `sw_vers`
- Check /var/log/system.log for errors

**Image not loading?**
- Try a different image format (JPEG, PNG, TIFF)
- Check file permissions

**Export fails?**
- Ensure destination folder is writable
- Check disk space

---

## System Requirements

- **macOS:** 13.0 (Ventura) or later
- **Architecture:** Apple Silicon (arm64) or Intel x86_64
- **Disk:** ~600 KB for app bundle
- **RAM:** Minimal (< 100 MB typical)

---

## Version

**ImageSigner 1.1.0 - Swift/SwiftUI Native**

Build: Release (optimized)  
Size: ~550 KB  
Branch: `devel/swift/1.1`

---

## Next Phase (Phase 3)

Coming soon:
- 🔍 Auto-detect EXIF from images
- 📄 Parse FITS headers
- ✍️ Text annotation overlay
- 🎨 Advanced rendering controls

---

Happy imaging! 🌟
