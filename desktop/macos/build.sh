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
  swiftc -O -target "$arch-apple-macos$minimum" -o "$work/window-$arch" desktop/macos/main.swift &
done
for job in $(jobs -p); do wait "$job"; done
lipo -create "$work"/ade-* -output "$app/Contents/Helpers/ade"
lipo -create "$work"/window-* -output "$app/Contents/MacOS/CubeTrail"

for size in 16 32 128 256 512; do
  sips -z $size $size design/marca/cubetrail-icone.png --out "$work/icon.iconset/icon_${size}x$size.png" >/dev/null
  sips -z $((size * 2)) $((size * 2)) design/marca/cubetrail-icone.png --out "$work/icon.iconset/icon_${size}x$size@2x.png" >/dev/null
done
iconutil -c icns "$work/icon.iconset" -o "$app/Contents/Resources/CubeTrail.icns"
cp LICENSE "$app/Contents/Resources/"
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
codesign "${options[@]}" "$app/Contents/Helpers/ade"
codesign "${options[@]}" "$app"
codesign --verify --strict --deep "$app"
ln -s /Applications "$work/image/Applications"
hdiutil create -quiet -ov -volname CubeTrail -srcfolder "$work/image" -format ULFO site/public/download/CubeTrail.dmg
if [ -n "${NOTARY_PROFILE:-}" ]; then
  codesign --force --sign "$identity" --timestamp site/public/download/CubeTrail.dmg
  xcrun notarytool submit site/public/download/CubeTrail.dmg --keychain-profile "$NOTARY_PROFILE" --wait
  xcrun stapler staple site/public/download/CubeTrail.dmg # Also works without internet.
  spctl --assess --type open --context context:primary-signature site/public/download/CubeTrail.dmg
fi
ls -lh site/public/download/CubeTrail.dmg
