#!/bin/bash
# Скрипт сборки PureFox Daemon для RV1106 (ARM)

set -e

echo "🦊 PureFox Daemon Build Script"
echo "=============================="
echo ""

# Определение архитектуры хоста
HOST_ARCH=$(uname -m)
echo "Host architecture: $HOST_ARCH"

# Целевая архитектура (RV1106 использует ARM Cortex-A7, armv7)
TARGET_ARCH="arm"
TARGET_GOARCH="arm"
TARGET_GOARM="7"

echo "Target architecture: $TARGET_ARCH (GOARCH=$TARGET_GOARCH, GOARM=$TARGET_GOARM)"
echo ""

# Проверка наличия Go
if ! command -v go &> /dev/null; then
    echo "❌ Go не найден. Установите Go 1.21+"
    exit 1
fi

GO_VERSION=$(go version)
echo "✓ $GO_VERSION"
echo ""

# Сборка
cd "$(dirname "$0")"

echo "🔨 Компиляция..."
echo ""

CGO_ENABLED=0 GOOS=linux GOARCH=$TARGET_GOARCH GOARM=$TARGET_GOARM \
    go build -o purefox-daemon-arm -ldflags="-s -w" main.go

echo "✓ Бинарник создан: purefox-daemon-arm"
ls -lh purefox-daemon-arm

echo ""
echo "📦 Для установки на устройство:"
echo "  scp purefox-daemon-arm root@<device-ip>:/usr/local/bin/purefox-daemon"
echo "  ssh root@<device-ip> 'chmod +x /usr/local/bin/purefox-daemon'"
echo ""
echo "🚀 Или используйте скрипт install-service.sh для настройки systemd"
