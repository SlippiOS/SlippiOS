#!/usr/bin/env bash
# Build the standalone Linux app bundle.
#
# Requires Godot 4.3 with matching export templates on the machine. Point
# GODOT at the editor binary if it is not on PATH.
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repo=$(cd "$here/../.." && pwd)
godot=${GODOT:-godot}
out=${OUT:-"$repo/dist/app"}

rm -rf "$out"
mkdir -p "$out/bin" "$out/share"

CGO_ENABLED=0 go -C "$repo/backend" build -trimpath -ldflags="-s -w" \
	-o "$out/bin/slippios" ./cmd/slippios

(
	cd "$repo/apps/shell"
	"$godot" --headless --path . --import
	"$godot" --headless --path . --export-release "Linux" "$out/bin/slippios-shell"
)

install -m 755 "$here/slippios-app" "$out/bin/slippios-app"
install -m 755 "$here/slippi-appimage-run" "$out/bin/slippi-appimage-run"
mkdir -p "$out/share/native"
cc -shared -fPIC -O2 -o "$out/share/native/libsettings-scale.so" \
	"$here/native-settings-scale.c" -ldl
install -m 644 "$here/slippios.desktop" "$out/share/slippios.desktop"
install -m 644 "$repo/apps/shell/assets/slippi-os-icon.png" "$out/share/slippios.png"
install -Dm644 "$here/README.md" "$out/share/doc/slippi-hub/README.md"

tar -C "$out" -czf "$repo/dist/slippios-app.tar.gz" .
echo "wrote $repo/dist/slippios-app.tar.gz"
