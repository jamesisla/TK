#!/usr/bin/env bash
set -e

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$DIR"

# ==============================================================================
# TK (Trueka) — Script de Despliegue Rápido y Optimizado para Linux / OCI
# ==============================================================================

echo "🚀 Iniciando despliegue de TK (Trueka)..."

# 1. Obtener última versión desde GitHub
echo "📦 Actualizando código desde Git..."
git pull origin main || git pull 2>/dev/null || true

# 2. Compilar binarios nativos Go con optimización de tamaño y velocidad
echo "🔨 Compilando binarios nativos Go (App + Admin)..."
bash "$DIR/scripts/build.sh"

# 3. Asegurar permisos y directorios
mkdir -p "$DIR/data" "$DIR/web/static/uploads"
chmod 755 "$DIR/web/static/uploads"

# 4. Reiniciar servicios systemd si están activos
if systemctl is-active --quiet trueka 2>/dev/null; then
    echo "🔄 Reiniciando servicio systemd trueka..."
    sudo systemctl restart trueka
else
    echo "ℹ️  Servicio trueka no activo en systemd. Iniciar con: sudo systemctl start trueka"
fi

if systemctl is-active --quiet trueka-admin 2>/dev/null; then
    echo "🔄 Reiniciando servicio systemd trueka-admin..."
    sudo systemctl restart trueka-admin
fi

echo "✅ Despliegue completado con éxito. TK (Trueka) listo."
