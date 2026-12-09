package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/SlippiOS/SlippiOS/backend/internal/desktop"
	"github.com/SlippiOS/SlippiOS/backend/internal/native"
	"github.com/SlippiOS/SlippiOS/backend/internal/settings"
	"github.com/spf13/cobra"
)

type nativeInstallOptions struct {
	progress string
}

func newNativeCommand(mode *modes) *cobra.Command {
	command := &cobra.Command{
		Use:   "native",
		Short: "Run or install the Melee Unlocked native build",
		RunE: func(cmd *cobra.Command, args []string) error {
			return mode.fail("usage: slippios native config|install|status")
		},
	}
	command.AddCommand(&cobra.Command{
		Use:   "config",
		Short: "Open the Melee Unlocked settings window",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNativeSettings(mode)
		},
	})
	command.AddCommand(&cobra.Command{
		Use:   "launcher",
		Short: "Open the Melee Unlocked launcher",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNativeLauncher(mode)
		},
	})
	options := nativeInstallOptions{}
	install := &cobra.Command{
		Use:   "install",
		Short: "Download the Melee Unlocked native build",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNativeInstall(mode, options)
		},
	}
	install.Flags().StringVar(&options.progress, "progress", "", "write download progress as JSON to this file")
	command.AddCommand(install)
	command.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Show whether the native build is installed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNativeStatus(mode)
		},
	})
	command.AddCommand(&cobra.Command{
		Use:   "apply",
		Short: "Write Slippi Hub's native settings and ISO to Melee Unlocked",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNativeApply(mode)
		},
	})
	return command
}

func runNativeApply(mode *modes) error {
	paths := settings.DefaultPaths()
	values, err := paths.Load()
	if err != nil {
		return mode.fail(err.Error())
	}
	iso, ok := paths.NativeISO(values)
	if !ok {
		return mode.fail("native build requires a vanilla Melee 1.02 ISO")
	}
	dir, err := native.Ensure(paths.DataDir, nil, func(message string) {
		fmt.Fprintln(mode.stderr(), message)
	})
	if err != nil {
		return mode.fail(err.Error())
	}
	if err := native.WriteSettings(dir, values); err != nil {
		return mode.fail(err.Error())
	}
	if err := native.WriteLauncher(dir, iso); err != nil {
		return mode.fail(err.Error())
	}
	return mode.emit(map[string]any{
		"ok":      true,
		"path":    dir,
		"iso":     iso,
		"version": native.Version(paths.DataDir),
	}, func() {
		mode.println("Applied Slippi Hub native settings.")
	})
}

func runNativeStatus(mode *modes) error {
	paths := settings.DefaultPaths()
	return mode.emit(map[string]any{
		"ok":        true,
		"installed": native.Installed(paths.DataDir),
		"path":      native.Binary(paths.DataDir),
		"version":   native.Version(paths.DataDir),
	}, func() {
		if native.Installed(paths.DataDir) {
			mode.printf("Native:    installed (%s)\n", native.Version(paths.DataDir))
			return
		}
		mode.println("Native:    not installed")
	})
}

func runNativeInstall(mode *modes, options nativeInstallOptions) error {
	report := func(value map[string]any) {}
	if options.progress != "" {
		report = func(value map[string]any) { writeProgress(options.progress, value) }
	}
	paths := settings.DefaultPaths()
	report(map[string]any{"phase": "native"})
	path, err := native.Ensure(paths.DataDir, func(done, total int64) {
		report(map[string]any{"phase": "native", "done": done, "total": total})
	}, func(message string) {
		fmt.Fprintln(mode.stderr(), message)
	})
	if err != nil {
		report(map[string]any{"phase": "error", "error": err.Error()})
		return mode.fail(err.Error())
	}
	report(map[string]any{"phase": "ready"})
	return mode.emit(map[string]any{
		"ok":      true,
		"path":    path,
		"version": native.Version(paths.DataDir),
	}, func() {
		mode.println("Installed the Melee Unlocked native build.")
	})
}

func runNativeSettings(mode *modes) error {
	dir, err := prepareNative(mode)
	if err != nil {
		return err
	}
	command := exec.Command(filepath.Join(dir, "melee_source"),
		"--settings-window", "--settings-tab", "controls",
		"--settings-path", filepath.Join(dir, "port-settings.ini"))
	return runNativeCommand(mode, command, dir, true)
}

func runNativeLauncher(mode *modes) error {
	dir, err := prepareNative(mode)
	if err != nil {
		return err
	}
	command := exec.Command(filepath.Join(dir, "MeleeUnlocked"))
	return runNativeCommand(mode, command, dir, false)
}

func settingsScaleLibrary() string {
	executable, err := os.Executable()
	if err != nil {
		return ""
	}
	path := filepath.Clean(filepath.Join(filepath.Dir(executable), "..",
		"share", "native", "libsettings-scale.so"))
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		return path
	}
	return ""
}

func prepareNative(mode *modes) (string, error) {
	paths := settings.DefaultPaths()
	dir, err := native.Ensure(paths.DataDir, nil, func(message string) {
		fmt.Fprintln(mode.stderr(), message)
	})
	if err != nil {
		return "", mode.fail(err.Error())
	}
	if values, err := paths.Load(); err == nil {
		if err := native.WriteSettings(dir, values); err != nil {
			fmt.Fprintln(mode.stderr(), "native settings: "+err.Error())
		}
		if iso, ok := paths.NativeISO(values); ok {
			if err := native.WriteLauncher(dir, iso); err != nil {
				fmt.Fprintln(mode.stderr(), "native launcher: "+err.Error())
			}
		}
	}
	return dir, nil
}

func runNativeCommand(mode *modes, command *exec.Cmd, dir string, preload bool) error {
	command.Dir = dir
	environment := os.Environ()
	if os.Getenv("SDL_VIDEODRIVER") == "" {
		environment = append(environment, "SDL_VIDEODRIVER=x11")
	}
	if preload {
		if os.Getenv("SLIPPIOS_NATIVE_SETTINGS_SCALE") == "" {
			if w, h, err := desktop.CurrentResolution(); err == nil {
				scale := int(math.Floor(math.Min(float64(w)/860.0, float64(h)/700.0)))
				scale = max(1, min(scale, 3))
				environment = append(environment,
					fmt.Sprintf("SLIPPIOS_NATIVE_SETTINGS_SCALE=%d", scale))
			}
		}
		if library := settingsScaleLibrary(); library != "" {
			existing := ""
			filtered := make([]string, 0, len(environment))
			for _, value := range environment {
				if strings.HasPrefix(value, "LD_PRELOAD=") {
					existing = strings.TrimPrefix(value, "LD_PRELOAD=")
					continue
				}
				filtered = append(filtered, value)
			}
			if existing != "" {
				library += ":" + existing
			}
			environment = append(filtered, "LD_PRELOAD="+library)
		}
	}
	command.Env = environment
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) {
			return mode.fail(fmt.Sprintf("Melee Unlocked exited with status %d", exitError.ExitCode()))
		}
		return mode.fail(err.Error())
	}
	return mode.emit(map[string]any{"ok": true}, nil)
}
