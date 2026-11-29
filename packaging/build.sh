#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version="$(grep -m1 -o '"version": *"[^"]*"' assets/data/changelog.json | cut -d'"' -f4)"
mkdir -p bin
case "$(go env GOOS)" in
  windows)
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o bin/GSuite-windows-amd64.exe .
    upx --best --lzma --no-backup bin/GSuite-windows-amd64.exe
    ;;
  darwin)
    app=bin/GSuite.app/Contents
    rm -rf bin/GSuite.app
    mkdir -p "$app/MacOS" "$app/Resources"
    CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=12.0 go build -trimpath -ldflags="-s -w" -o "$app/MacOS/GSuite" .
    sed "s/@VERSION@/$version/g" packaging/darwin/Info.plist > "$app/Info.plist"
    cp packaging/darwin/icons.icns "$app/Resources/"
    codesign --force --deep --sign - bin/GSuite.app
    ditto -c -k --sequesterRsrc --keepParent bin/GSuite.app bin/GSuite-darwin-amd64.zip
    ;;
  linux)
    root=bin/deb
    rm -rf "$root"
    CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o "$root/usr/local/bin/GSuite" .
    install -Dm644 packaging/linux/GSuite.png "$root/usr/share/icons/hicolor/128x128/apps/GSuite.png"
    install -Dm644 packaging/linux/GSuite.desktop "$root/usr/share/applications/GSuite.desktop"
    install -Dm755 packaging/linux/postinst "$root/DEBIAN/postinst"
    cat > "$root/DEBIAN/control" <<EOF
Package: gsuite
Version: $version-1
Architecture: amd64
Maintainer: MorenoLand <noreply@github.com>
Depends: libc6, libegl1, libffi8, libvulkan1, libwayland-client0, libwayland-cursor0, libwayland-egl1, libx11-6, libx11-xcb1, libxcursor1, libxfixes3, libxkbcommon0, libxkbcommon-x11-0, xdg-utils, zenity
Recommends: pulseaudio-utils | alsa-utils
Section: utils
Priority: optional
Description: GSuite desktop editor
EOF
    dpkg-deb --root-owner-group --build "$root" bin/GSuite-linux-amd64.deb
    ;;
esac
