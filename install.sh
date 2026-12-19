#!/usr/bin/env bash
set -euo pipefail

REPO_URL="https://raw.githubusercontent.com/Anyrta/repx/main/src/repx"
INSTALL_DIR=""

if [[ -w "/usr/local/bin" ]]; then
    INSTALL_DIR="/usr/local/bin"
elif [[ -n "${PREFIX:-}" && -w "${PREFIX}/bin" ]]; then
    # Termux support
    INSTALL_DIR="${PREFIX}/bin"
else
    INSTALL_DIR="${HOME}/.local/bin"
    mkdir -p "$INSTALL_DIR"
fi

TARGET="${INSTALL_DIR}/repx"

echo "[INF] Downloading repx to ${TARGET}..."
if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$REPO_URL" -o "$TARGET"
elif command -v wget >/dev/null 2>&1; then
    wget -qO "$TARGET" "$REPO_URL"
else
    echo "[ERR] curl or wget is required to install repx." >&2
    exit 1
fi

chmod +x "$TARGET"
echo "[OK]  repx installed successfully!"

if [[ ":$PATH:" != *":${INSTALL_DIR}:"* ]]; then
    echo "[WRN] ${INSTALL_DIR} is not in your PATH."
    echo "      Add this line to your ~/.bashrc or ~/.zshrc:"
    echo "      export PATH=\"${INSTALL_DIR}:\$PATH\""
fi
