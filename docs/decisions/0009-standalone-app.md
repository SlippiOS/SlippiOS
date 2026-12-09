# ADR-0009: Ship Slippi Hub from the SlippiOS repository

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-08 |
| **Deciders** | Ryan Wendell |

## Context

The TV runs Fedora, KDE Plasma Bigscreen and Pegasus. It needs the controller
setup, ROM picker and Slippi Dolphin launch flow from SlippiOS without booting
the USB image. The shell and CLI are already Linux programs; the image adds
NixOS modules, A/B updates, Secure Boot, Wi-Fi setup and release tooling.

The standalone app is branded **Slippi Hub**. The existing
`SlippiOS/slippi-hub` repository is an earlier Tauri prototype, not this code.

Keeping the app in a separate repository would either duplicate the shell and
CLI or make the image consume a second project. The controller profiles,
settings schema and theme are shared, and the app is still changing with them.

## Decision

Build Slippi Hub from the existing shell, CLI and profiles. Add
`SLIPPIOS_MODE=app`, keep state under `$XDG_DATA_HOME/slippios`, hide the OS-only
screens, and ship `packaging/app/` as a tarball and AppImage with a launcher
and a portable Slippi AppImage runner. The GitHub release workflow attaches
both artifacts.

The game build is selectable as stable, beta, or native. Native is the Melee
Unlocked Linux source port, downloaded at runtime from its own GitHub releases
into `$SLIPPIOS_DATA/system/apps/native`. It is not bundled or redistributed,
and keeps its own settings, saves and replays. Native runs through X11 for
60 fps; its SDL2 Wayland path currently drops frames on the TV.

The native disc loader accepts vanilla `GALE01` only. The app resolves the
vanilla image automatically, blocks the ROM picker, and disables the Dolphin
settings while native is selected. Training Mode CE (`GTME01`) and other mods
require the stable or beta Dolphin builds.

Native video, audio and game settings are part of Slippi Hub, not the Melee
Unlocked launcher. The app writes `port-settings.ini` and `launcher.ini` before
each launch; the native panel remains the place for controller bindings, mods,
Gecko codes and online sign-in.

Move image build, flash and release tooling to `os/tooling/` with its own Go
module. Keep the NixOS image in this repository for now. Extract a
`SlippiOS-image` repository only when the image needs a release cadence or
owners that are independent of the app; the `os/tooling` boundary makes that
move mechanical.

The app forces `GDK_SCALE=1` and `QT_SCALE_FACTOR=1` for Slippi Dolphin. Stable
and mainline beta both run through XWayland and otherwise turn a 3x desktop
scale into a 3x-sized render surface.

## Consequences

- One source of truth for controller profiles, settings and shared assets.
- The USB image keeps using the same CLI and shell packages.
- The app has no self-updater or A/B slot; updating means replacing the bundle.
- OS-only actions remain in the CLI for the image and are hidden in app mode.
- If Slippi Hub gains an independent release cadence, the app/backend and
  `os/` trees can be split without moving shared code again. The old
  `SlippiOS/slippi-hub` Tauri prototype is superseded and can be archived or
  reused at that point.
