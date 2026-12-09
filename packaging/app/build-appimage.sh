#!/usr/bin/env bash
# Package dist/app as a Slippi Hub AppImage. Run build.sh first.
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repo=$(cd "$here/../.." && pwd)
version=$(tr -d '[:space:]' < "$repo/VERSION")
appdir="$repo/dist/appimage/SlippiHub.AppDir"
out="$repo/dist/SlippiHub-${version}-x86_64.AppImage"
tool=${APPIMAGETOOL:-appimagetool}

if [ ! -x "$repo/dist/app/bin/slippios-shell" ]; then
	echo "run packaging/app/build.sh first" >&2
	exit 1
fi
if ! command -v "$tool" >/dev/null 2>&1 && [ ! -x "$tool" ]; then
	echo "appimagetool not found; set APPIMAGETOOL" >&2
	exit 1
fi

rm -rf "$appdir"
mkdir -p "$appdir/usr/bin" \
	"$appdir/usr/share/applications" \
	"$appdir/usr/share/icons/hicolor/256x256/apps" \
	"$appdir/usr/share/native"
cp -a "$repo/dist/app/bin/." "$appdir/usr/bin/"
cp -a "$repo/dist/app/share/native/." "$appdir/usr/share/native/"
install -m 644 "$here/slippios-appimage.desktop" \
	"$appdir/usr/share/applications/slippios-hub.desktop"
install -m 644 "$repo/dist/app/share/slippios.png" \
	"$appdir/usr/share/icons/hicolor/256x256/apps/slippios-hub.png"
cp "$appdir/usr/share/applications/slippios-hub.desktop" "$appdir/slippios-hub.desktop"
cat > "$appdir/AppRun" <<'EOF'
#!/bin/sh
exec "$(dirname "$0")/usr/bin/slippios-app" "$@"
EOF
chmod +x "$appdir/AppRun"
ln -s usr/share/icons/hicolor/256x256/apps/slippios-hub.png "$appdir/slippios-hub.png"
ln -s slippios-hub.png "$appdir/.DirIcon"

# appimagetool is itself an AppImage; extract instead of requiring FUSE.
export APPIMAGE_EXTRACT_AND_RUN=1
ARCH=x86_64 "$tool" "$appdir" "$out"
chmod +x "$out"
echo "wrote $out"
