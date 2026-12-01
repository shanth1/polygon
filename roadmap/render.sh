#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INPUT_HTML="file://${SCRIPT_DIR}/roadmap.html"
OUTPUT_PDF="${SCRIPT_DIR}/roadmap.pdf"
OUTPUT_PNG="${SCRIPT_DIR}/roadmap.png"

find_browser() {
  local candidates=(
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
    "/Applications/Chromium.app/Contents/MacOS/Chromium"
    "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"
    "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"
    "google-chrome"
    "chromium"
    "chromium-browser"
  )

  for bin in "${candidates[@]}"; do
    if [[ -x "$bin" ]]; then
      printf '%s\n' "$bin"
      return 0
    fi
    if command -v "$bin" >/dev/null 2>&1; then
      command -v "$bin"
      return 0
    fi
  done

  return 1
}

BROWSER="$(find_browser || true)"
if [[ -z "$BROWSER" ]]; then
  printf 'Error: Chromium-based browser not found.\n' >&2
  exit 1
fi

"$BROWSER" \
  --headless=new \
  --disable-gpu \
  --no-sandbox \
  --no-pdf-header-footer \
  --print-to-pdf="$OUTPUT_PDF" \
  "$INPUT_HTML"

"$BROWSER" \
  --headless=new \
  --disable-gpu \
  --no-sandbox \
  --window-size=1920,1080 \
  --hide-scrollbars \
  --screenshot="$OUTPUT_PNG" \
  "$INPUT_HTML"

printf 'Generated:\n  %s\n  %s\n' "$OUTPUT_PDF" "$OUTPUT_PNG"
