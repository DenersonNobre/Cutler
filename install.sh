#!/usr/bin/env sh
set -eu

REPO="DenersonNobre/Cutler"
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
esac

INSTALL_DIR="${HOME}/.local/cutler"
mkdir -p "$INSTALL_DIR"

TAR_URL="https://github.com/${REPO}/releases/latest/download/cutler-${OS}-${ARCH}.tar.gz"
curl -fsSL "$TAR_URL" | tar -xz -C "$INSTALL_DIR" --strip-components=1

echo "Cutler installed in ${INSTALL_DIR}. Add ${INSTALL_DIR} to your PATH."
