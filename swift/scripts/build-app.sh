#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$SCRIPT_DIR/.."
BUILD_DIR="$PROJECT_ROOT/.build/release"
APP_BUNDLE="$PROJECT_ROOT/build/ImageSigner.app"
BINARY_NAME="ImageSigner"

echo "🔨 Building ImageSigner (macOS native SwiftUI app)..."

# Clean old builds to prevent stale binaries
echo "🧹 Cleaning old builds..."
rm -rf "$BUILD_DIR" "$APP_BUNDLE"

# Build the app
echo "📦 Building Swift project..."
cd "$PROJECT_ROOT"
swift build -c release --verbose 2>&1 | grep -E "(Compiling|Linking|Build complete)" || true

# Check if binary exists
if [ ! -f "$BUILD_DIR/$BINARY_NAME" ]; then
    echo "❌ Build failed: Binary not found at $BUILD_DIR/$BINARY_NAME"
    exit 1
fi

echo "✅ Binary built successfully: $BUILD_DIR/$BINARY_NAME"

# Create app bundle directory structure
echo "📁 Creating app bundle structure..."
mkdir -p "$APP_BUNDLE/Contents/MacOS"
mkdir -p "$APP_BUNDLE/Contents/Resources"

# Copy binary
cp "$BUILD_DIR/$BINARY_NAME" "$APP_BUNDLE/Contents/MacOS/$BINARY_NAME"
chmod +x "$APP_BUNDLE/Contents/MacOS/$BINARY_NAME"

# Create Info.plist
cat > "$APP_BUNDLE/Contents/Info.plist" << 'EOF'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleDevelopmentRegion</key>
    <string>en</string>
    <key>CFBundleExecutable</key>
    <string>ImageSigner</string>
    <key>CFBundleIdentifier</key>
    <string>org.jguillaumes.imagesigner</string>
    <key>CFBundleInfoDictionaryVersion</key>
    <string>6.0</string>
    <key>CFBundleName</key>
    <string>ImageSigner</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>CFBundleShortVersionString</key>
    <string>1.1.0</string>
    <key>CFBundleVersion</key>
    <string>1</string>
    <key>LSMinimumSystemVersion</key>
    <string>13.0</string>
    <key>NSPrincipalClass</key>
    <string>NSApplication</string>
    <key>NSHighResolutionCapable</key>
    <true/>
</dict>
</plist>
EOF

echo "✅ Info.plist created"

# Verify bundle
if [ ! -f "$APP_BUNDLE/Contents/MacOS/$BINARY_NAME" ]; then
    echo "❌ Bundle creation failed"
    exit 1
fi

echo ""
echo "✨ Build complete! App bundle ready at:"
echo "   $APP_BUNDLE"
echo ""
echo "To launch:"
echo "   open \"$APP_BUNDLE\""
echo "   or use: ./swift/run-imagesigner.sh"
