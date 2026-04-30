#!/usr/bin/env sh
set -eu

REPO="${AICMSG_REPO:-dreamreflex/aicmsg}"
VERSION="${AICMSG_VERSION:-latest}"
INSTALL_DIR="${AICMSG_INSTALL_DIR:-$HOME/.local/bin}"

need() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "missing required command: $1" >&2
    exit 1
  fi
}

need curl
need tar
need sha256sum

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$os" in
  linux) os="linux" ;;
  *) echo "unsupported OS: $os" >&2; exit 1 ;;
esac

arch="$(uname -m)"
case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
  *) echo "unsupported architecture: $arch" >&2; exit 1 ;;
esac

if [ "$VERSION" = "latest" ]; then
  latest_url="$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest")"
  VERSION="${latest_url##*/}"
fi

asset="aicmsg-$os-$arch.tar.gz"
base_url="https://github.com/$REPO/releases/download/$VERSION"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

echo "Downloading $REPO $VERSION ($os/$arch)"
curl -fsSLo "$tmp/$asset" "$base_url/$asset"
curl -fsSLo "$tmp/checksums.txt" "$base_url/checksums.txt"

(cd "$tmp" && grep "  $asset\$" checksums.txt | sha256sum -c -)

mkdir -p "$INSTALL_DIR"
tar -xzf "$tmp/$asset" -C "$tmp"
install -m 0755 "$tmp/aicmsg" "$INSTALL_DIR/aicmsg"

case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *)
    profile="$HOME/.profile"
    line="export PATH=\"\$PATH:$INSTALL_DIR\""
    if [ -f "$HOME/.bashrc" ]; then
      profile="$HOME/.bashrc"
    fi
    if ! grep -F "$INSTALL_DIR" "$profile" >/dev/null 2>&1; then
      printf '\n# aicmsg\n%s\n' "$line" >> "$profile"
      echo "Added $INSTALL_DIR to PATH in $profile"
    fi
    export PATH="$PATH:$INSTALL_DIR"
    ;;
esac

echo "Installed: $INSTALL_DIR/aicmsg"
"$INSTALL_DIR/aicmsg" --version
