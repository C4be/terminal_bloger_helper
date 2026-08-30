#!/usr/bin/env bash

set -euo pipefail

APP_NAME="terminal-bloger-helper"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd -P)"
INSTALL_PREFIX="${HOME}/.local"
INSTALL_DEPENDENCIES=0

usage() {
  cat <<'EOF'
Установка terminal-bloger-helper из текущего Git-репозитория.

Использование:
  ./scripts/install-unix.sh [опции]

Опции:
  --prefix DIR             Префикс установки (по умолчанию: ~/.local).
  --install-dependencies   После сборки предложить установить Ollama/FFmpeg.
  -h, --help               Показать эту справку.

Скрипт устанавливает бинарник в PREFIX/bin и не изменяет shell profile.
EOF
}

while (($# > 0)); do
  case "$1" in
    --prefix)
      if (($# < 2)); then
        echo "Ошибка: после --prefix нужен путь." >&2
        exit 2
      fi
      INSTALL_PREFIX="$2"
      shift 2
      ;;
    --install-dependencies)
      INSTALL_DEPENDENCIES=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Ошибка: неизвестная опция $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

if [[ ! -f "$PROJECT_DIR/go.mod" ]]; then
  echo "Ошибка: go.mod не найден в $PROJECT_DIR" >&2
  exit 1
fi
if ! command -v go >/dev/null 2>&1; then
  echo "Ошибка: Go не установлен или отсутствует в PATH." >&2
  echo "Установите Go с https://go.dev/dl/ и повторите команду." >&2
  exit 1
fi
if [[ -z "$INSTALL_PREFIX" || "$INSTALL_PREFIX" == "/" || "$INSTALL_PREFIX" == "$HOME" ]]; then
  echo "Ошибка: небезопасный --prefix: $INSTALL_PREFIX" >&2
  exit 2
fi

case "$(uname -s)" in
  Darwin)
    CONFIG_DIR="${HOME}/Library/Application Support/${APP_NAME}"
    ;;
  Linux)
    CONFIG_DIR="${XDG_CONFIG_HOME:-${HOME}/.config}/${APP_NAME}"
    ;;
  *)
    echo "Ошибка: этот скрипт поддерживает macOS и Linux. Для Windows используйте install-windows.ps1." >&2
    exit 1
    ;;
esac

BIN_DIR="${INSTALL_PREFIX}/bin"
BINARY_PATH="${BIN_DIR}/${APP_NAME}"
UNINSTALL_PATH="${BIN_DIR}/${APP_NAME}-uninstall"
MANIFEST_PATH="${CONFIG_DIR}/install-manifest.txt"
BUILD_DIR="$(mktemp -d "${TMPDIR:-/tmp}/${APP_NAME}-build.XXXXXX")"
cleanup() {
  rm -rf -- "$BUILD_DIR"
}
trap cleanup EXIT INT TERM

VERSION="dev"
COMMIT="none"
if command -v git >/dev/null 2>&1 && git -C "$PROJECT_DIR" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  VERSION="$(git -C "$PROJECT_DIR" describe --tags --always --dirty 2>/dev/null || echo dev)"
  COMMIT="$(git -C "$PROJECT_DIR" rev-parse --short HEAD 2>/dev/null || echo none)"
fi
BUILD_DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
MODULE="github.com/C4be/terminal_bloger_helper"
LDFLAGS="-X ${MODULE}/internal/buildinfo.Version=${VERSION} -X ${MODULE}/internal/buildinfo.Commit=${COMMIT} -X ${MODULE}/internal/buildinfo.Date=${BUILD_DATE}"

echo "Собираю ${APP_NAME}…"
(
  cd "$PROJECT_DIR"
  go build -trimpath -ldflags "$LDFLAGS" -o "$BUILD_DIR/$APP_NAME" .
)

mkdir -p -- "$BIN_DIR" "$CONFIG_DIR"
chmod 700 "$CONFIG_DIR"
install -m 0755 "$BUILD_DIR/$APP_NAME" "$BINARY_PATH"
install -m 0755 "$SCRIPT_DIR/uninstall-unix.sh" "$UNINSTALL_PATH"
printf '%s\n%s\n' "$BINARY_PATH" "$UNINSTALL_PATH" >"$MANIFEST_PATH"
chmod 600 "$MANIFEST_PATH"

echo "Установлено: $BINARY_PATH"
echo "Деинсталлятор: $UNINSTALL_PATH"
if [[ ":${PATH}:" != *":${BIN_DIR}:"* ]]; then
  echo
  echo "Каталог $BIN_DIR отсутствует в PATH. Добавьте в shell profile:"
  echo "  export PATH=\"$BIN_DIR:\$PATH\""
fi

echo
"$BINARY_PATH" doctor || true

if ((INSTALL_DEPENDENCIES == 1)); then
  echo
  "$BINARY_PATH" doctor --install
fi

echo
echo "Готово. Запуск:"
echo "  $APP_NAME --help"
echo "  $APP_NAME config init"
echo "  $APP_NAME video --help"
