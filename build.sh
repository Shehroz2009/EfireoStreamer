#!/usr/bin/env bash
set -euo pipefail

APP_NAME="efireostreamer"
OUT_DIR="${1:-dist}"
RAW_VER="${2:-${VERSION:-}}"

if [[ -z "$RAW_VER" ]]; then
  RAW_VER="$(git describe --tags --abbrev=0 2>/dev/null || echo "dev")"
fi
CLEAN_VER="${RAW_VER#v}"

mkdir -p "$OUT_DIR"

echo "Building $APP_NAME v$CLEAN_VER for all platforms into $OUT_DIR/ ..."

targets=(
  "linux amd64 ${APP_NAME}-linux-amd64_${CLEAN_VER}"
  "linux arm64 ${APP_NAME}-linux-arm64_${CLEAN_VER}"
  "linux 386 ${APP_NAME}-ios-ish-linux-386_${CLEAN_VER}"
  "darwin amd64 ${APP_NAME}-macos-intel_${CLEAN_VER}"
  "darwin arm64 ${APP_NAME}-macos-apple-silicon_${CLEAN_VER}"
  "windows amd64 ${APP_NAME}-windows-amd64_${CLEAN_VER}.exe"
  "windows arm64 ${APP_NAME}-windows-arm64_${CLEAN_VER}.exe"
  "android arm64 ${APP_NAME}-android-arm64_${CLEAN_VER}"
)

for target in "${targets[@]}"; do
  read -r goos goarch outname <<< "$target"
  echo "  -> $goos/$goarch => $OUT_DIR/$outname"
  ldflags="-s -w -X main.version=${CLEAN_VER}"
  if [[ "$goos" == "android" ]]; then
    ldflags="-checklinkname=0 ${ldflags}"
  fi
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build -trimpath -ldflags="$ldflags" -o "$OUT_DIR/$outname" ./cmd/efireostreamer
done

echo "Done! Binaries:"
ls -lh "$OUT_DIR"
