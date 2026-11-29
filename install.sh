#!/bin/sh
set -e

REPO="Koded0214h/ship-it"
BINARY="ship"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
DIM='\033[2m'
RESET='\033[0m'

info()  { printf '%b  %s%b\n' "$DIM" "$1" "$RESET"; }
ok()    { printf '%b  ✓ %s%b\n' "$GREEN" "$1" "$RESET"; }
fail()  { printf '%b  ✗ %s%b\n' "$RED" "$1" "$RESET"; exit 1; }

echo ""
echo "  Installing Ship..."
echo ""

# Detect OS
OS="$(uname -s)"
case "$OS" in
  Linux*)   OS=linux ;;
  Darwin*)  OS=darwin ;;
  *)        fail "Unsupported OS: $OS" ;;
esac

# Detect arch
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64)  ARCH=amd64 ;;
  arm64|aarch64) ARCH=arm64 ;;
  *)             fail "Unsupported architecture: $ARCH" ;;
esac

info "Detected: $OS/$ARCH"

# Pick the version: SHIP_VERSION if set, otherwise the latest release.
# The latest release is read from the github.com redirect, not the REST API,
# which allows only 60 unauthenticated requests an hour per IP.
if [ -n "${SHIP_VERSION:-}" ]; then
  VERSION="v${SHIP_VERSION#v}"
  info "Requested version: $VERSION"
else
  LATEST_URL="$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/${REPO}/releases/latest")" \
    || fail "Could not reach github.com to find the latest version"
  VERSION="${LATEST_URL##*/}"
  case "$VERSION" in
    v[0-9]*) ;;
    *) fail "Could not determine latest version. Set SHIP_VERSION, for example SHIP_VERSION=v0.2.0" ;;
  esac
  info "Latest version: $VERSION"
fi

# Build download URL
ARCHIVE="ship_${VERSION#v}_${OS}_${ARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/download/${VERSION}/${ARCHIVE}"

info "Downloading $ARCHIVE"

# Download and extract
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

curl -fsSL "$URL" -o "$TMP/$ARCHIVE" || fail "Download failed: $URL (does $VERSION exist for $OS/$ARCH?)"

# Verify the download against the release checksums
curl -fsSL "https://github.com/${REPO}/releases/download/${VERSION}/checksums.txt" -o "$TMP/checksums.txt" \
  || fail "Could not download checksums.txt"
EXPECTED="$(awk -v f="$ARCHIVE" '$2 == f {print $1}' "$TMP/checksums.txt")"
if command -v sha256sum >/dev/null 2>&1; then
  ACTUAL="$(sha256sum "$TMP/$ARCHIVE" | awk '{print $1}')"
elif command -v shasum >/dev/null 2>&1; then
  ACTUAL="$(shasum -a 256 "$TMP/$ARCHIVE" | awk '{print $1}')"
else
  fail "Neither sha256sum nor shasum found; cannot verify the download"
fi
[ -n "$EXPECTED" ] && [ "$EXPECTED" = "$ACTUAL" ] || fail "Checksum mismatch for $ARCHIVE — not installing"
ok "Checksum verified"

tar -xzf "$TMP/$ARCHIVE" -C "$TMP"

# Install: SHIP_INSTALL_DIR if set, otherwise /usr/local/bin (with sudo if
# needed), otherwise ~/.local/bin.
if [ -n "${SHIP_INSTALL_DIR:-}" ]; then
  INSTALL_DIR="$SHIP_INSTALL_DIR"
  mkdir -p "$INSTALL_DIR" || fail "Could not create $INSTALL_DIR"
  SUDO=""
elif [ -w /usr/local/bin ]; then
  INSTALL_DIR=/usr/local/bin
  SUDO=""
elif command -v sudo >/dev/null 2>&1 && [ -d /usr/local/bin ]; then
  INSTALL_DIR=/usr/local/bin
  SUDO=sudo
  info "Using sudo to write to $INSTALL_DIR"
else
  INSTALL_DIR="$HOME/.local/bin"
  mkdir -p "$INSTALL_DIR" || fail "Could not create $INSTALL_DIR"
  SUDO=""
fi

as_installer() { if [ -n "$SUDO" ]; then sudo "$@"; else "$@"; fi; }
as_installer mv "$TMP/$BINARY" "$INSTALL_DIR/$BINARY" || fail "Could not write to $INSTALL_DIR"
as_installer chmod +x "$INSTALL_DIR/$BINARY"

ok "Installed to $INSTALL_DIR/$BINARY"
ok "ship $VERSION ready"

case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *)
    echo ""
    info "$INSTALL_DIR is not on your PATH. Add it with:"
    info "  export PATH=\"$INSTALL_DIR:\$PATH\""
    ;;
esac
echo ""
echo "  Run: ship init"
echo ""
