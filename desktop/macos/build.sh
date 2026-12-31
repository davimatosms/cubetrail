#!/bin/bash
# Builds CubeTrail.app for Apple silicon and Intel, and packs it as a disk image.
# Usage: desktop/macos/build.sh [version]   Result: site/public/download/CubeTrail.dmg
set -euo pipefail
cd "$(dirname "$0")/../.."
version=${1:-0.1.0}
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "the version must look like 1.2.3" >&2; exit 1; }
minimum=13.0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
app="$work/image/CubeTrail.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Helpers" "$app/Contents/Resources" "$work/icon.iconset" site/public/download

(cd web && npm ci --no-fund --no-audit && npm run build)
for arch in arm64 amd64; do
  CGO_ENABLED=0 GOOS=darwin GOARCH=$arch go build -trimpath -ldflags="-s -w -X main.version=$version" -o "$work/ade-$arch" ./cmd/ade &
done
for arch in arm64 x86_64; do
  swiftc -O -target "$arch-apple-macos$minimum" -o "$work/window-$arch" desktop/macos/{main,island,ask,dictation,peer}.swift &
  swiftc -O -target "$arch-apple-macos$minimum" -o "$work/dictation-$arch" desktop/macos/dictation/main.swift desktop/macos/peer.swift &
done
for job in $(jobs -p); do wait "$job"; done
lipo -create "$work"/ade-* -output "$app/Contents/Helpers/ade"
lipo -create "$work"/window-* -output "$app/Contents/MacOS/CubeTrail"
dictation="$app/Contents/Helpers/CubeTrail Dictation.app"
mkdir -p "$dictation/Contents/MacOS" "$dictation/Contents/Resources"
lipo -create "$work"/dictation-* -output "$dictation/Contents/MacOS/dictation"

for size in 16 32 128 256 512; do
  sips -z $size $size design/marca/cubetrail-icone.png --out "$work/icon.iconset/icon_${size}x$size.png" >/dev/null
  sips -z $((size * 2)) $((size * 2)) design/marca/cubetrail-icone.png --out "$work/icon.iconset/icon_${size}x$size@2x.png" >/dev/null
done
iconutil -c icns "$work/icon.iconset" -o "$app/Contents/Resources/CubeTrail.icns"
cp "$app/Contents/Resources/CubeTrail.icns" "$dictation/Contents/Resources/"
cp LICENSE "$app/Contents/Resources/"
# The app installs the helper again only when this changes, because a new copy loses the permission of the microphone.
source=$(cat desktop/macos/dictation/main.swift desktop/macos/peer.swift | shasum -a 256 | cut -c1-16)
cat > "$dictation/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleIdentifier</key><string>io.github.davimatosms.cubetrail.dictation</string>
  <key>CFBundleName</key><string>CubeTrail Dictation</string>
  <key>CFBundleExecutable</key><string>dictation</string>
  <key>CFBundleIconFile</key><string>CubeTrail</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>1.0</string>
  <key>CubeTrailSource</key><string>$source</string>
  <key>LSMinimumSystemVersion</key><string>$minimum</string>
  <key>LSUIElement</key><true/>
  <key>NSMicrophoneUsageDescription</key><string>CubeTrail turns what you say into text in the message field. The audio is not saved and does not leave this Mac.</string>
</dict></plist>
PLIST
cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleIdentifier</key><string>io.github.davimatosms.cubetrail</string>
  <key>CFBundleName</key><string>CubeTrail</string>
  <key>CFBundleExecutable</key><string>CubeTrail</string>
  <key>CFBundleIconFile</key><string>CubeTrail</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$version</string>
  <key>CFBundleVersion</key><string>$version</string>
  <key>LSMinimumSystemVersion</key><string>$minimum</string>
  <key>LSApplicationCategoryType</key><string>public.app-category.developer-tools</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSAppTransportSecurity</key><dict><key>NSAllowsLocalNetworking</key><true/></dict>
</dict></plist>
PLIST

# "-" signs without an identity: it runs, but macOS warns on the first launch.
# With an Apple Developer ID, set SIGN_IDENTITY to its name and NOTARY_PROFILE to a profile
# saved once with: xcrun notarytool store-credentials
identity=${SIGN_IDENTITY:--}
options=(--force --sign "$identity")
[ "$identity" = "-" ] || options+=(--options runtime --timestamp)
# shortcut: the hardened runtime also needs the audio-input entitlement here, add it with the first Developer ID.
codesign "${options[@]}" "$dictation"
codesign "${options[@]}" "$app/Contents/Helpers/ade"
codesign "${options[@]}" "$app"
codesign --verify --strict --deep "$app"
# The picture goes in both resolutions, for common and Retina screens.
cp design/instalador/fundo-a.png "$work/background@2x.png"
sips -z 440 660 -s dpiWidth 72 -s dpiHeight 72 "$work/background@2x.png" --out "$work/background.png" >/dev/null
sips -s dpiWidth 144 -s dpiHeight 144 "$work/background@2x.png" >/dev/null
tiffutil -cathidpicheck "$work/background.png" "$work/background@2x.png" -out "$work/background.tiff" 2>/dev/null
python3 -m venv "$work/venv"
"$work/venv/bin/pip" -q --disable-pip-version-check install dmgbuild==2.0.0
"$work/venv/bin/dmgbuild" -s desktop/macos/dmg.py -D app="$app" -D background="$work/background.tiff" CubeTrail site/public/download/CubeTrail.dmg >/dev/null
mkdir "$work/check"
hdiutil attach -quiet -nobrowse -readonly -mountpoint "$work/check" site/public/download/CubeTrail.dmg
signed=0; codesign --verify --strict --deep "$work/check/CubeTrail.app" || signed=$?
hdiutil detach -quiet "$work/check"
[ "$signed" = 0 ] || { echo "the app in the disk image has a broken signature" >&2; exit 1; }
if [ -n "${NOTARY_PROFILE:-}" ]; then
  codesign --force --sign "$identity" --timestamp site/public/download/CubeTrail.dmg
  xcrun notarytool submit site/public/download/CubeTrail.dmg --keychain-profile "$NOTARY_PROFILE" --wait
  xcrun stapler staple site/public/download/CubeTrail.dmg # Also works without internet.
  spctl --assess --type open --context context:primary-signature site/public/download/CubeTrail.dmg
fi
ls -lh site/public/download/CubeTrail.dmg
