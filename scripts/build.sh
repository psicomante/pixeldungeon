#!/bin/sh
# Builds Pixel Dungeon for the Miyoo (ARMv7) and packs dist/pixeldungeon-VERSION.zip,
# laid out to unzip onto the SD card root.
#   ./scripts/build.sh 1.0.0
set -e
cd "$(dirname "$0")/.."
V=${1:-dev}
export CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 GOFLAGS=-buildvcs=false
mkdir -p dist
go build -trimpath -ldflags "-s -w -X github.com/psicomante/go-miyoolib/version.stamp=minideck-version=$V" \
    -o dist/pixeldungeon ./cmd/pixeldungeon

STAGE=$(mktemp -d)
trap 'rm -rf "$STAGE"' EXIT
A="$STAGE/App/PixelDungeon"
mkdir -p "$A/licenses"
cp app/* "$A/"
cp dist/pixeldungeon "$A/"
chmod 755 "$A/pixeldungeon" "$A/launch.sh"
echo "$V" > "$A/version.txt"
cp licenses/* "$A/licenses/"
ZIP=pixeldungeon-$V.zip
rm -f "dist/$ZIP"
(cd "$STAGE" && COPYFILE_DISABLE=1 zip -qrX "$OLDPWD/dist/$ZIP" .)
if command -v sha256sum >/dev/null 2>&1; then
    (cd dist && sha256sum "$ZIP" pixeldungeon > SHA256SUMS && cat SHA256SUMS)
else
    (cd dist && shasum -a 256 "$ZIP" pixeldungeon > SHA256SUMS && cat SHA256SUMS)
fi
