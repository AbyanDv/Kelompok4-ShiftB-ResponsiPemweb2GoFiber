#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BACKEND_DIR="$ROOT_DIR/backend"
OUTPUT="$ROOT_DIR/deploy/backend/simorg-api"
TARGET_ARCH="${1:-amd64}"

if ! command -v go >/dev/null 2>&1; then
  echo "Go tidak ditemukan di PATH. Pasang Go sesuai backend/go.mod." >&2
  exit 1
fi

REQUIRED_GO="$(awk '$1 == "go" { print $2; exit }' "$BACKEND_DIR/go.mod")"
CURRENT_GO="$(go env GOVERSION)"
CURRENT_GO="${CURRENT_GO#go}"

version_ge() {
  [ "$(printf '%s\n%s\n' "$1" "$2" | sort -V | head -n 1)" = "$2" ]
}

if ! version_ge "$CURRENT_GO" "$REQUIRED_GO"; then
  echo "Go $CURRENT_GO lebih rendah dari $REQUIRED_GO (backend/go.mod)." >&2
  exit 1
fi

case "$TARGET_ARCH" in
  amd64|arm64) ;;
  *)
    echo "Arsitektur hanya mendukung amd64 atau arm64." >&2
    exit 1
    ;;
esac

mkdir -p "$(dirname "$OUTPUT")"
cd "$BACKEND_DIR"
CGO_ENABLED=0 GOOS=linux GOARCH="$TARGET_ARCH" go build -ldflags="-s -w" -o "$OUTPUT" ./cmd/api

echo "Binary dibuat: $OUTPUT"
echo "Jangan commit binary ini. Upload ke VPS, lalu hapus atau biarkan tidak ter-commit."
