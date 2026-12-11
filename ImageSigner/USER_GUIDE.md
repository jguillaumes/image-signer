# ImageSigner macOS App - User Guide

## 🚀 Quick Start

The app is ready to use! Choose your preferred launch method:

### Option 1: Command Line
```bash
cd /path/to/image-signer
open ImageSigner/build/ImageSigner.app
```

### Option 2: Use Launcher Script
```bash
./run-imagesigner.sh
```

### Option 3: Finder
Navigate to `ImageSigner/build/ImageSigner.app` and double-click

---

## 📖 How to Use

### 1. Load an Image
- Click **"Select Image"** button in the top toolbar
- Choose a JPEG, PNG, TIFF, or FITS file
- Image previews in the left pane
- Use the buttons below the preview to **flip horizontally**, **flip vertically**, or **rotate left/right**. They work on any file type (handy for FITS files stored upside down), apply to the exported image too, and reset when you load another image

### 2. Configure Export Settings

**Output Format**
- Select JPEG, PNG, or TIFF from the dropdown
- JPEG shows quality slider (10-100%)

**Quality & Appearance**
- **Quality**: Only for JPEG (10-100%, default 80)
- **Textbox Width**: For future text overlay (1-100%, default 20%)
- **Font Color**: Click to choose text color

### 3. Add Metadata (Optional)
Fill in any metadata fields (auto-populated in Phase 3):
- Date & Time (ISO 8601 format)
- Exposure
- Temperature
- Instrument
- Observer
- Notes

### 4. Export Image
- Click **"Export"** button (bottom right)
- Choose output location and filename
- App re-encodes with your settings
- File saved atomically (no corruption)

### 5. Clear Selection
- Click **"Clear"** button to start fresh

---

## ⚙️ Settings

Access preferences via:
- **Cmd+,** (Command+Comma)

Persistent settings include:
- Default export format
- Default JPEG quality
- Default font color
- Default textbox width

---

## 🎯 Supported Formats

| Format | Input | Output | Notes |
|--------|-------|--------|-------|
| JPEG   | ✅    | ✅     | With quality control |
| PNG    | ✅    | ✅     | Lossless compression |
| TIFF   | ✅    | ✅     | LZW compression |
| FITS   | ✅    | ❌     | Input only (2D or RGB image HDUs); export as JPEG, PNG, or TIFF |

---

## 💡 Tips

- **Large images**: Zoom in Finder preview with Cmd+Scroll
- **Batch export**: Re-open the app to export the same image in different formats
- **Quality trade-off**: Lower JPEG quality = smaller file, more compression artifacts
- **Metadata**: Phase 3 will auto-extract EXIF from JPEG/PNG and FITS headers

---

## 🐛 Troubleshooting

**App won't launch?**
- Ensure macOS 13.0 or later
- Check error messages in Console.app

**Export fails?**
- Verify you have write permission to destination folder
- Check disk space

**Image preview blank?**
- Supported formats: JPEG, PNG, TIFF
- Try another image file

---

## 📝 Version

**ImageSigner 1.1.0 (Swift/SwiftUI)**
- Native macOS application
- Phase 2 complete (Image I/O Core)
- Phases 3-6 in development

---

## 🔗 Repository

Branch: `devel/swift/1.1`  
Build: Release (optimized)  
Size: ~550KB
