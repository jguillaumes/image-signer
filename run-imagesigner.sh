#!/bin/bash
# ImageSigner launcher script - rebuilds and launches the app

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$SCRIPT_DIR/ImageSigner"
APP_PATH="$PROJECT_DIR/build/ImageSigner.app"

# Build the app first
"$PROJECT_DIR/scripts/build-app.sh" || exit 1

# Launch the app
echo "🚀 Launching ImageSigner..."
open "$APP_PATH"
