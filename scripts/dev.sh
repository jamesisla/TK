#!/usr/bin/env bash
set -e

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$DIR"

echo "======================================================"
echo "🚀 Iniciando TK (Trueka) en entorno local de desarrollo"
echo "======================================================"

cleanup() {
    echo ""
    echo "🛑 Deteniendo servicios..."
    kill $APP_PID $ADMIN_PID 2>/dev/null || true
    wait $APP_PID 2>/dev/null || true
    wait $ADMIN_PID 2>/dev/null || true
    echo "✨ Servicios detenidos limpiamente."
}
trap cleanup SIGINT SIGTERM EXIT

# 1. Iniciar App Principal (Puerto 3005)
echo "📦 Iniciando Trueka Web Principal en http://localhost:3005..."
PORT=3005 go run ./cmd/app &
APP_PID=$!

# 2. Iniciar Módulo Admin / CMS Autónomo (Puerto 3006)
echo "⚙️  Iniciando Trueka Admin & CMS en http://localhost:3006..."
PORT=3006 go run ./cmd/admin &
ADMIN_PID=$!

echo ""
echo "✅ Servicios corriendo exitosamente:"
echo "   - 🌐 Trueka Público: http://localhost:3005"
echo "   - 🛠️  Trueka Admin CMS: http://localhost:3006"
echo "   - 📌 Admin Integrado: http://localhost:3005/admin"
echo ""
echo "Presiona Ctrl+C para detener ambos servicios."

wait
