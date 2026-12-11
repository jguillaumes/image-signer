#!/bin/bash
# ImageSigner launcher script

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_PATH="$SCRIPT_DIR/ImageSigner/build/ImageSigner.app"

if [ ! -d "$APP_PATH" ]; then
    echo "❌ Error: App bundle not found at $APP_PATH"
    echo ""
    echo "Build the app first:"
    echo "  cd ImageSigner"
    echo "  swift build -c release"
    exit 1
fi

echo "🚀 Launching ImageSigner..."
open "$APP_PATH"
