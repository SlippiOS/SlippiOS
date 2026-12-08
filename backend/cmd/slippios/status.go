package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/SlippiOS/SlippiOS/backend/internal/apps"
	"github.com/SlippiOS/SlippiOS/backend/internal/controllers"
	"github.com/SlippiOS/SlippiOS/backend/internal/dolphin"
	"github.com/SlippiOS/SlippiOS/backend/internal/network"
	"github.com/SlippiOS/SlippiOS/backend/internal/settings"
	"github.com/spf13/cobra"
)

func newStatusCommand(mode *modes) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show settings, login, Dolphin, and adapter status",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			payload := statusPayload()
			return mode.emit(payload, func() { printStatus(mode, payload) })
		},
	}
}

func statusPayload() map[string]any {
	paths := settings.DefaultPaths()
	summary := map[string]any{"exists": false, "path": paths.SettingsFile}
	values, loadErr := paths.Load()
	if loadErr == nil {
		summary["exists"] = true
		raw, _ := values["game"].(map[string]any)["iso"].(string)
		valid, reason := paths.ISOStatus(raw)
		summary["iso"] = raw
		summary["iso_path"] = ""
		if raw != "" {
			summary["iso_path"] = paths.ISOPath(raw)
		}
		summary["iso_valid"] = valid
		summary["iso_reason"] = reason
		if display, ok := values["display"].(map[string]any); ok {
			summary["refresh_hz"] = display["refresh_hz"]
			summary["resolution"] = display["resolution"]
		}
		if dolphin, ok := values["dolphin"].(map[string]any); ok {
			summary["dolphin"] = dolphin
			if build, _ := dolphin["build"].(string); build == "native" {
				if iso, found := paths.NativeISO(values); found {
					summary["native_iso"] = iso
				}
			}
		}
	} else if _, statErr := os.Stat(paths.SettingsFile); statErr == nil {
		summary["error"] = loadErr.Error()
	}

	login, loginDetail := paths.LoginStatus(paths.DolphinUserFile)
	if !login {
		login, loginDetail = paths.LoginStatus(filepath.Join(paths.DolphinStableDir, "Slippi", "user.json"))
	}
	adapter := controllers.AdapterPresent()
	currentDolphin := dolphinCurrent()
	build := "stable"
	if dolphinSettings, ok := values["dolphin"].(map[string]any); ok {
		if value, ok := dolphinSettings["build"].(string); ok && value != "" {
			build = value
		}
	}
	stableVersion := readTrimmed(filepath.Join(apps.StableDir(paths.DataDir), ".version"))
	if stableVersion == "" {
		stableVersion = apps.StableVersion()
	}
	return map[string]any{
		"ok":       true,
		"settings": summary,
		"login":    map[string]any{"signed_in": login, "detail": loginDetail},
		"dolphin": map[string]any{
			"current":        currentDolphin,
			"build":          build,
			"stable_version": stableVersion,
		},
		"apps":    appsStatusPayload(),
		"adapter": map[string]any{"present": adapter},
		"network": network.StatusNow(),
		"os":      map[string]any{"version": osVersion(), "build": osBuild()},
	}
}

func osVersion() string {
	return readTrimmed("/etc/slippios/version")
}

func osBuild() string {
	return readTrimmed("/etc/slippios/build")
}

func readTrimmed(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func dolphinCurrent() string {
	if tag, ok := dolphin.DefaultPaths().CurrentTag(); ok {
		return tag
	}
	return ""
}

func printStatus(mode *modes, payload map[string]any) {
	summary := payload["settings"].(map[string]any)
	state := "missing"
	if summary["exists"] == true {
		state = "ok"
	}
	mode.printf("Settings:  %s (%s)\n", summary["path"], state)
	if summary["iso"] != nil {
		gameState := "ok"
		if summary["iso_valid"] != true {
			gameState, _ = summary["iso_reason"].(string)
		}
		mode.printf("Game:      %s (%s)\n", summary["iso_path"], gameState)
		if summary["refresh_hz"] != nil {
			mode.printf("Display:   %v Hz\n", summary["refresh_hz"])
		}
	} else {
		mode.println("Game:      not configured")
	}
	login := payload["login"].(map[string]any)
	if login["signed_in"] == true {
		mode.printf("Login:     signed in (%s)\n", login["detail"])
	} else {
		mode.println("Login:     not signed in")
	}
	dolphinInfo := payload["dolphin"].(map[string]any)
	current, _ := dolphinInfo["current"].(string)
	build, _ := dolphinInfo["build"].(string)
	stableVersion, _ := dolphinInfo["stable_version"].(string)
	if build == "beta" {
		if current == "" {
			current = "not installed"
		}
		mode.printf("Dolphin:   beta %s (selected)\n", current)
	} else {
		if stableVersion == "" {
			stableVersion = "not installed"
		}
		mode.printf("Dolphin:   stable %s (selected)\n", stableVersion)
	}
	if osInfo, ok := payload["os"].(map[string]any); ok {
		if version, _ := osInfo["version"].(string); version != "" {
			mode.printf("SlippiOS:  %s\n", version)
		}
		if build, _ := osInfo["build"].(string); build != "" {
			if len(build) > 12 {
				build = build[:12]
			}
			mode.printf("Build:     %s\n", build)
		}
	}
	adapter := payload["adapter"].(map[string]any)
	if adapter["present"] == true {
		mode.println("Adapter:   connected")
	} else {
		mode.println("Adapter:   not connected")
	}
}
