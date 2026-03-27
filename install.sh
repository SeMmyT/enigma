#!/usr/bin/env bash
# ENIGMA Installer — one curl, one minute, done.
# Usage: curl -fsSL enigma.dev/install | sh
#        or: bash install.sh

set -euo pipefail

R='\033[0;31m' G='\033[0;32m' M='\033[0;35m'
BOLD='\033[1m' DIM='\033[2m' RST='\033[0m'

echo -e "${M}${BOLD}"
echo '  ███████╗███╗   ██╗██╗ ██████╗ ███╗   ███╗ █████╗'
echo '  ██╔════╝████╗  ██║██║██╔════╝ ████╗ ████║██╔══██╗'
echo '  █████╗  ██╔██╗ ██║██║██║  ███╗██╔████╔██║███████║'
echo '  ██╔══╝  ██║╚██╗██║██║██║   ██║██║╚██╔╝██║██╔══██║'
echo '  ███████╗██║ ╚████║██║╚██████╔╝██║ ╚═╝ ██║██║  ██║'
echo '  ╚══════╝╚═╝  ╚═══╝╚═╝ ╚═════╝ ╚═╝     ╚═╝╚═╝  ╚═╝'
echo -e "${RST}"
echo -e "  ${DIM}Installing Enigma v0.1.0 — Crystal Maiden${RST}"
echo

# Detect install location
INSTALL_DIR="${ENIGMA_INSTALL_DIR:-$HOME/.local/bin}"
ENIGMA_HOME="${ENIGMA_HOME:-$HOME/.enigma}"

# Check deps
echo -e "  Checking dependencies..."
for cmd in tmux sqlite3 git; do
  if command -v "$cmd" &>/dev/null; then
    echo -e "    ${G}✓${RST} $cmd"
  else
    echo -e "    ${R}✗${RST} $cmd (required)"
    exit 1
  fi
done

# Check Claude Code
if command -v claude &>/dev/null || command -v ccc &>/dev/null; then
  echo -e "    ${G}✓${RST} Claude Code"
else
  echo -e "    ${R}✗${RST} Claude Code (required — install from https://claude.ai/code)"
  exit 1
fi

echo

# Install binary
mkdir -p "$INSTALL_DIR"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [ -f "$SCRIPT_DIR/bin/enigma" ]; then
  # Local install from repo
  cp -f "$SCRIPT_DIR/bin/enigma" "$INSTALL_DIR/enigma" 2>/dev/null || ln -sf "$SCRIPT_DIR/bin/enigma" "$INSTALL_DIR/enigma"
elif [ -f "bin/enigma" ]; then
  cp bin/enigma "$INSTALL_DIR/enigma"
else
  # Remote install
  curl -fsSL "https://raw.githubusercontent.com/semmy-gh/enigma/main/bin/enigma" -o "$INSTALL_DIR/enigma"
fi
chmod +x "$INSTALL_DIR/enigma"
echo -e "  ${G}✓${RST} Installed ${BOLD}enigma${RST} to ${DIM}$INSTALL_DIR${RST}"

# Create home
mkdir -p "$ENIGMA_HOME"/{state,logs,cache}
echo -e "  ${G}✓${RST} Created ${BOLD}\$ENIGMA_HOME${RST} at ${DIM}$ENIGMA_HOME${RST}"

# Check PATH
if ! echo "$PATH" | tr ':' '\n' | grep -q "$INSTALL_DIR"; then
  echo
  echo -e "  ${M}Add to your shell rc:${RST}"
  echo -e "    export PATH=\"$INSTALL_DIR:\$PATH\""
fi

echo
echo -e "  ${G}${BOLD}Done!${RST} Run ${BOLD}enigma init${RST} to set up your workspace."
echo
