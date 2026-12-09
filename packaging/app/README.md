# Slippi Hub

Slippi Hub is the standalone Linux build of the SlippiOS shell. It reuses the
console shell and CLI, but keeps state in `$XDG_DATA_HOME/slippios` and does not
touch the OS update, Wi-Fi, display, audio or Secure Boot paths.

Internal binaries and paths keep the `slippios` prefix so the USB image and the
installed bundle stay compatible; the user-facing name is Slippi Hub.

## Build

Requires Go and Godot 4.3 with matching export templates. Point `GODOT` at the
editor binary if it is not on `PATH`.

```sh
packaging/app/build.sh
packaging/app/build-appimage.sh   # needs appimagetool
```

The bundle is written to `dist/app`, the tarball to
`dist/slippios-app.tar.gz`, and the AppImage to
`dist/SlippiHub-<version>-x86_64.AppImage`.

## Install

The homelab install lives under `/srv/services/emulators/slippios`:

```sh
sudo tar -C /srv/services/emulators/slippios -xzf slippios-app.tar.gz
```

Per-user state is written to `~/.local/share/slippios` unless `SLIPPIOS_DATA`
is set.

## Run

```sh
/srv/services/emulators/slippios/bin/slippios-app
```

The launcher starts the Godot shell, handles the shell-to-game exit codes, and
exits after the game so Pegasus gets focus back. Set `SLIPPIOS_RELAUNCH=1` to
return to the Slippi Hub menu after Melee.

## Builds

**Settings → Game → Gameplay → Build** selects one of:

- **stable**: FM-Slippi / Slippi Dolphin.
- **beta**: Slippi Mainline Dolphin.
- **native**: [Melee Unlocked](https://github.com/Hero88go/melee-unlocked), a
  native Linux source port with Slippi/YouGame online. The app downloads its
  Linux release into `$SLIPPIOS_DATA/system/apps/native` on first use and keeps
  its settings, saves and replays there. Use **Native settings** or F1 in game
  for its controller, video, audio and online settings. The app's Dolphin
  controller/Gecko settings do not apply to this build.

Native is vanilla Melee only. Melee Unlocked's Linux disc loader rejects the
Training Mode CE ISO (`GTME01`); the app auto-selects the vanilla `GALE01`
image, hides the ROM picker, and disables the Dolphin settings while native is
selected. Switch back to stable or beta for Training Mode and other mods.

Native video, audio and game settings live in **Settings → Game**, not the
Melee Unlocked launcher. Slippi Hub writes the selected FPS, resolution scale,
aspect, widescreen, VSync, FPS counter, volume and music to
`port-settings.ini` and the vanilla ISO to `launcher.ini` before each launch.
**Open advanced settings** opens Melee Unlocked's own panel for controller
bindings, mods, Gecko codes and online sign-in; **Melee Unlocked launcher**
opens its Play/update page.

Melee Unlocked's Linux settings window checks its drawable size once, before
KWin applies a window rule, so a resized window keeps tiny text. The bundle
includes `share/native/libsettings-scale.so`; `native config` preloads it for
the settings process and starts the window at the display's 3x size.

`packaging/app/build.sh` does not include the native build in the bundle; it is
fetched from the Melee Unlocked GitHub releases at runtime. `slippios apps
install --native` installs it explicitly. If the adapter is not detected, the
native package's `51-melee-unlocked-gc-adapter.rules` udev rule needs to be
installed by an administrator.

Useful environment variables:

| Variable | Default | Meaning |
| --- | --- | --- |
| `SLIPPIOS_DATA` | `$XDG_DATA_HOME/slippios` | Settings, Dolphin, replays and logs |
| `SLIPPIOS_ISOS` | `/srv/games/roms/ngc` when present | Melee ISO library |
| `SLIPPIOS_GAME_IDS` | none | Comma-separated disc ID prefixes to show; e.g. `GALE,GTME` |
| `SLIPPIOS_AUTOPLAY` | `1` | Launch the selected game after the splash |
| `SLIPPIOS_RELAUNCH` | `0` | Return to the shell after a game instead of exiting |
| `SLIPPIOS_CLI` | bundled `slippios` | Override the CLI binary |

## Pegasus

Add a per-game launch override for Melee. The wrapper accepts the ROM path:

```text
launch: /srv/services/emulators/slippios/bin/slippios-app "{file.path}"
```

The shell's first run shows the controller step, then the menu. Later launches
respect `SLIPPIOS_AUTOPLAY`. Hold A during the splash to open the menu.

## Wayland and XWayland scaling

The Godot shell runs natively on Wayland. Slippi Dolphin still uses XWayland,
so the launcher sets `GDK_BACKEND=x11`, `GDK_SCALE=1` and `QT_SCALE_FACTOR=1`
for the game. Without that, a 4K desktop at 3x can make the game render at
three times the output size. The Dolphin GUI is small at 1x; use the Slippi Hub
settings screens for normal changes.

Slippi mainline beta still forces XCB in `Source/Core/DolphinQt/Main.cpp`; it
does not currently improve Wayland support over stable.

Melee Unlocked is forced through X11 (`SDL_VIDEODRIVER=x11`) because its SDL2
Wayland path currently drops below 60 fps on the TV. It is fullscreen at the
native 4K size and does not use the 3x DPI scaling that crops XWayland Dolphin.
Set `SDL_VIDEODRIVER=wayland` yourself to test the native Wayland path.

## Notes

- The portable `slippi-appimage-run` extracts Slippi AppImages into the
  Dolphin profile cache (`users/default/cache/slippios/appimage` under
  `SLIPPIOS_DATA`) and removes the bundled `libsystemd` so Fedora's newer
  `libmount` can load.
- The app updates Dolphin on demand with `slippios update`; there is no
  self-updater or A/B system update.
