package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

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
		Short: "Open the Melee Unlocked launcher and settings",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNativeConfig(mode)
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
	return command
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

func runNativeConfig(mode *modes) error {
	paths := settings.DefaultPaths()
	dir, err := native.Ensure(paths.DataDir, nil, func(message string) {
		fmt.Fprintln(mode.stderr(), message)
	})
	if err != nil {
		return mode.fail(err.Error())
	}
	command := exec.Command(filepath.Join(dir, "MeleeUnlocked"))
	command.Dir = dir
	environment := os.Environ()
	if os.Getenv("SDL_VIDEODRIVER") == "" {
		environment = append(environment, "SDL_VIDEODRIVER=x11")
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
