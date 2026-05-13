#!/usr/bin/env sh
set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
OUT_DIR="$ROOT_DIR/dist"
APP_NAME="llsoai-emailhook"
OUT_FILE="$OUT_DIR/$APP_NAME"

mkdir -p "$OUT_DIR"

cd "$ROOT_DIR"

echo "Building $APP_NAME for linux/amd64..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o "$OUT_FILE" .

echo "Build completed: $OUT_FILE"
