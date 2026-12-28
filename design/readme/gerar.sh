#!/bin/bash
# Gera o banner do README e os dois mockups. Uso: design/readme/gerar.sh [pasta dos mockups]
set -e
cd "$(dirname "$0")"
SAIDA=${1:-$(mktemp -d)}
foto() { "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --user-data-dir="$(mktemp -d)" --allow-file-access-from-files --hide-scrollbars --virtual-time-budget=5000 --force-device-scale-factor="$4" --window-size="$3" --screenshot="$2" "file://$PWD/$1" >/dev/null 2>&1; }
foto banner.html "$SAIDA/banner.png" 1280,480 2
sips -s format jpeg -s formatOptions 85 "$SAIDA/banner.png" --out banner.jpg >/dev/null
foto mockup.html "$SAIDA/readme-escuro.png" 1000,3060 1 &
foto "mockup.html?claro" "$SAIDA/readme-claro.png" 1000,3060 1 &
wait
echo "$SAIDA"
