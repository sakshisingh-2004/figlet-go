#!/bin/bash
# Reference solution: install the verified Go FIGlet port, keep the standard
# fonts inside the repository for go:embed, and remove every Python source file.
set -euo pipefail

REPO=/workspace/repo
cd "$REPO"

# The fonts are embedded with go:embed, so they must live in the module tree.
mkdir -p fonts
if [ -d pyfiglet/fonts ]; then
  cp pyfiglet/fonts/*.flf fonts/ 2>/dev/null || true
  cp pyfiglet/fonts/*.tlf fonts/ 2>/dev/null || true
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
for srcdir in "$SCRIPT_DIR" /solution; do
  for f in go.mod main.go maps.go; do
    if [ -f "$srcdir/$f" ]; then
      cp "$srcdir/$f" "$REPO/$f"
    fi
  done
done

# The task requires the Python implementation to be gone.
find "$REPO" -type f -name '*.py' -delete
find "$REPO" -type d -name '__pycache__' -prune -exec rm -rf {} + 2>/dev/null || true
rm -rf "$REPO/pyfiglet" "$REPO/test" 2>/dev/null || true

cd "$REPO"
GOTOOLCHAIN=local go build ./...
GOTOOLCHAIN=local go build -o /tmp/figlet .
rm -f "$REPO/figletgo" "$REPO/figlet"
