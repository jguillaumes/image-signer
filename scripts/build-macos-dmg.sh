#!/usr/bin/env bash
set -euo pipefail

die() {
  printf 'Error: %s\n' "$*" >&2
  exit 1
}

if [[ $# -gt 1 ]]; then
  die "Usage: $0 [version]"
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

[[ "$(uname -s)" == "Darwin" ]] || die "This script must run on macOS."
[[ "$(uname -m)" == "arm64" ]] || die "This script builds an arm64 package and requires an arm64 Mac."

if [[ $# -eq 1 ]]; then
  VERSION="$1"
else
  VERSION="$(git describe --tags --exact-match HEAD 2>/dev/null || true)"
  [[ -n "$VERSION" ]] || die "HEAD is not tagged; pass a version, for example: $0 1.0.0"
fi
VERSION="${VERSION#v}"
[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.-]+)?$ ]] ||
  die "Version must be semantic, for example 1.0.0 or 1.0.0-rc.1."
BUILD_VERSION="${VERSION%%[-+]*}"

for tool in git swift pkg-config otool install_name_tool codesign hdiutil ditto shasum; do
  command -v "$tool" >/dev/null 2>&1 || die "Required tool not found: $tool"
done

SWIFT_DIR="$ROOT/ImageSigner"
[[ -d "$SWIFT_DIR" ]] || die "Swift project directory not found: $SWIFT_DIR"

APP="$ROOT/build/Image Signer.app"
STAGING="$ROOT/build/Image Signer DMG staging"
DIST="$ROOT/dist"
DMG="$DIST/ImageSigner-${VERSION}-arm64.dmg"

rm -rf "$APP"
mkdir -p "$DIST"

cd "$SWIFT_DIR"
swift build -c release 2>&1 | grep -E "(Building|Build complete)" || true

EXECUTABLE=".build/release/ImageSigner"
[[ -f "$EXECUTABLE" ]] || die "Swift build failed; executable not found: $EXECUTABLE"

mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Frameworks" "$APP/Contents/Resources"
cp "$EXECUTABLE" "$APP/Contents/MacOS/ImageSigner"
chmod +x "$APP/Contents/MacOS/ImageSigner"

# Bundle CFITSIO so the app does not depend on a Homebrew installation.
pkg-config --exists cfitsio || die "CFITSIO development files are not available through pkg-config."
BUNDLED_EXECUTABLE="$APP/Contents/MacOS/ImageSigner"
CFITSIO_LOAD_PATH="$(otool -L "$BUNDLED_EXECUTABLE" | awk '$1 ~ /libcfitsio.*\.dylib$/ { print $1; exit }')"
[[ -n "$CFITSIO_LOAD_PATH" ]] || die "The built executable does not link to CFITSIO."
CFITSIO_NAME="${CFITSIO_LOAD_PATH##*/}"
CFITSIO_SOURCE="$CFITSIO_LOAD_PATH"
if [[ ! -e "$CFITSIO_SOURCE" ]]; then
  CFITSIO_SOURCE="$(pkg-config --variable=libdir cfitsio)/$CFITSIO_NAME"
fi
[[ -e "$CFITSIO_SOURCE" ]] || die "Could not locate CFITSIO library: $CFITSIO_NAME"

cp -L "$CFITSIO_SOURCE" "$APP/Contents/Frameworks/$CFITSIO_NAME"
chmod u+w "$APP/Contents/Frameworks/$CFITSIO_NAME"
install_name_tool -id "@rpath/$CFITSIO_NAME" "$APP/Contents/Frameworks/$CFITSIO_NAME"
install_name_tool -change "$CFITSIO_LOAD_PATH" \
  "@executable_path/../Frameworks/$CFITSIO_NAME" "$BUNDLED_EXECUTABLE"

[[ -f "$ROOT/assets/AppIcon.icns" ]] && cp "$ROOT/assets/AppIcon.icns" "$APP/Contents/Resources/AppIcon.icns"
[[ -f "$ROOT/assets/AppIcon.png" ]] && cp "$ROOT/assets/AppIcon.png" "$APP/Contents/Resources/AppIcon.png"

cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>en</string>
  <key>CFBundleDisplayName</key>
  <string>Image Signer</string>
  <key>CFBundleExecutable</key>
  <string>ImageSigner</string>
  <key>CFBundleIdentifier</key>
  <string>org.jguillaumes.image-signer</string>
  <key>CFBundleIconFile</key>
  <string>AppIcon.icns</string>
  <key>CFBundleName</key>
  <string>Image Signer</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>$VERSION</string>
  <key>CFBundleVersion</key>
  <string>$BUILD_VERSION</string>
  <key>LSApplicationCategoryType</key>
  <string>public.app-category.photography</string>
  <key>NSHighResolutionCapable</key>
  <true/>
  <key>NSPrincipalClass</key>
  <string>NSApplication</string>
</dict>
</plist>
PLIST

codesign --force --deep --sign - "$APP"
codesign --verify --deep --strict "$APP"

if hdiutil info | grep -Fq "$DMG"; then
  die "The output DMG is currently attached. Detach it before rebuilding: $DMG"
fi

rm -rf "$STAGING"
trap 'rm -rf "$STAGING"' EXIT
mkdir -p "$STAGING"
ditto "$APP" "$STAGING/Image Signer.app"
ln -s /Applications "$STAGING/Applications"
cp "$ROOT/LICENSE" "$STAGING/LICENSE"

hdiutil create -volname "Image Signer" -srcfolder "$STAGING" \
  -ov -format UDZO "$DMG"
hdiutil verify "$DMG"
shasum -a 256 "$DMG"
printf 'Created non-notarized arm64 package: %s\n' "$DMG"
