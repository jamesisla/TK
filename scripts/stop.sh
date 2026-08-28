#!/usr/bin/env bash
set -e

echo "🛑 Deteniendo instancias en ejecución de TK (Trueka)..."

# Matar procesos por puerto o nombre de binario
fuser -k 3005/tcp 2>/dev/null || true
fuser -k 3006/tcp 2>/dev/null || true
pkill -f "cmd/app" 2>/dev/null || true
pkill -f "cmd/admin" 2>/dev/null || true
pkill -f "trueka" 2>/dev/null || true
pkill -f "trueka-admin" 2>/dev/null || true

echo "✨ Puertos 3005 y 3006 liberados. Procesos detenidos."
