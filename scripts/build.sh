#!/usr/bin/env bash
set -e

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$DIR"

echo "🔨 Compilando binarios de TK (Trueka)..."

export CGO_ENABLED=0
go build -ldflags="-s -w" -o trueka ./cmd/app
go build -ldflags="-s -w" -o trueka-admin ./cmd/admin

chmod +x trueka trueka-admin

echo "✅ Compilación exitosa:"
echo "   - Binario App:   $DIR/trueka"
echo "   - Binario Admin: $DIR/trueka-admin"
