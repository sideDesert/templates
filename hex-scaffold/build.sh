#!/usr/bin/env bash

set -e

ROOT="/home/siddarth/dev/template/hex-scaffold"
BINARY_NAME="hex-scaffold"
OUT="$ROOT/bin/$BINARY_NAME"
LINK="$HOME/scripts/$BINARY_NAME"

echo "🔨 Building Go project..."

mkdir -p "$ROOT/bin"

# Build the ENTIRE MODULE, not just main.go
go build -o "$OUT" "$ROOT"

echo "📦 Built binary: $OUT"

mkdir -p "$HOME/scripts"

if [ -L "$LINK" ] || [ -f "$LINK" ]; then
    echo "🧹 Removing old symlink/file: $LINK"
    rm -f "$LINK"
fi

echo "🔗 Creating symlink: $LINK → $OUT"
ln -s "$OUT" "$LINK"

echo "✅ Done!"
