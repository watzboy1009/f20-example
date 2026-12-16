#!/bin/sh
# Build the F20 Tools installer zips for Windows and macOS.
#   sh build-release.sh 0.1 /path/to/dist
# Needs Go (see go.mod). Runs on Linux/WSL, macOS or Git Bash. (v1.0.1.5: no plugin payload any more; the
# installer carries only the iDriveDeck add-ons, the car picture finder and the CarPlay checker.)
# On a Mac with lipo + codesign it also makes "F20 Tools Installer.app"; elsewhere the macOS zip holds
# the two plain programs (Apple silicon and Intel). Mirrors iDriveDeck desktop-installer/build-release.sh (MIT).
set -eu
cd "$(dirname "$0")"
version="${1:?usage: build-release.sh VERSION OUTPUT_DIR}"
mkdir -p "${2:?usage: build-release.sh VERSION OUTPUT_DIR}"
out="$(cd "$2" && pwd)"
test "$(cat ../VERSION)" = "$version" || { echo "VERSION is $(cat ../VERSION), not $version" >&2; exit 1; }
test "$(cat hostpage/59102.version 2>/dev/null)" = "$version" || { echo "F20 Tools page art is not $version: run python3 ../source/tools/make_hello_host.py" >&2; exit 1; }
dist=$(mktemp -d)
trap 'rm -rf "$dist"' EXIT
export CGO_ENABLED=0
go vet ./...
go test -count=1 ./...
mkdir -p "$dist/windows/x64" "$dist/windows/arm64" "$dist/mac"
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-X main.installerVersion=$version" -o "$dist/windows/x64/F20ToolsInstaller.exe" .
GOOS=windows GOARCH=arm64 go build -trimpath -ldflags "-X main.installerVersion=$version" -o "$dist/windows/arm64/F20ToolsInstaller.exe" .
GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-X main.installerVersion=$version" -o "$dist/mac-arm64" .
GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags "-X main.installerVersion=$version" -o "$dist/mac-amd64" .
if command -v lipo >/dev/null && command -v codesign >/dev/null; then
    app="$dist/mac/F20 Tools Installer.app"
    mkdir -p "$app/Contents/MacOS"
    lipo -create "$dist/mac-amd64" "$dist/mac-arm64" -output "$app/Contents/MacOS/F20ToolsInstaller"
    sed "s/@VERSION@/$version/g" template/Info.plist > "$app/Contents/Info.plist"
    codesign --force --sign - "$app"
    codesign --verify --strict "$app"
else
    cp "$dist/mac-arm64" "$dist/mac/F20ToolsInstaller-AppleSilicon"
    cp "$dist/mac-amd64" "$dist/mac/F20ToolsInstaller-Intel"
    chmod 755 "$dist/mac/"F20ToolsInstaller-*
fi
cp template/Try-without-car.bat "$dist/windows/"
for target in windows mac; do
    cp README-USER.md "$dist/$target/README.md"
    mkdir -p "$dist/$target/Licenses"
    cp Licenses/* "$dist/$target/Licenses/"
done
rm -f "$out/F20Tools-Installer-v$version-Windows.zip" "$out/F20Tools-Installer-v$version-macOS.zip"
(cd "$dist/windows" && zip -q -9 -X -r "$out/F20Tools-Installer-v$version-Windows.zip" .)
(cd "$dist/mac" && zip -q -9 -X -r -y "$out/F20Tools-Installer-v$version-macOS.zip" .)
unzip -tq "$out/F20Tools-Installer-v$version-Windows.zip"
unzip -tq "$out/F20Tools-Installer-v$version-macOS.zip"
(cd "$out" && sha256sum F20Tools-Installer-v$version-*.zip 2>/dev/null || shasum -a 256 F20Tools-Installer-v$version-*.zip) | tee "$out/F20Tools-Installer-v$version.sha256"
