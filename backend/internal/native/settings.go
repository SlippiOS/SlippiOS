package native

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// WriteSettings applies the Slippi Hub native choices to Melee Unlocked's
// port-settings.ini. Unknown lines, including controller bindings and mods,
// are preserved.
func WriteSettings(dir string, values map[string]any) error {
	section, _ := values["native"].(map[string]any)
	if section == nil {
		section = map[string]any{}
	}
	number := func(key string, fallback int64) int64 {
		switch value := section[key].(type) {
		case int64:
			return value
		case int:
			return int64(value)
		case float64:
			return int64(value)
		}
		return fallback
	}
	flag := func(key string, fallback bool) bool {
		if value, ok := section[key].(bool); ok {
			return value
		}
		return fallback
	}
	wide := flag("widescreen", true)
	updates := map[string]string{
		"fps":            strconv.FormatInt(number("fps", 60), 10),
		"scale":          strconv.FormatInt(number("scale", 0), 10),
		"aspect":         strconv.FormatInt(number("aspect", 0), 10),
		"widescreen":     "0",
		"truewidescreen": boolSetting(wide),
		"truewsaspect":   "0",
		"vsync":          boolSetting(flag("vsync", false)),
		"showfps":        boolSetting(flag("show_fps", false)),
		"volume":         strconv.FormatInt(number("volume", 70), 10),
		"music":          strconv.FormatInt(number("music", 100), 10),
		"fullscreen":     "1",
	}
	keys := make([]string, 0, len(updates))
	for key := range updates {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	path := filepath.Join(dir, "port-settings.ini")
	lines := []string{}
	if data, err := os.ReadFile(path); err == nil {
		lines = strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	}
	kept := make([]string, 0, len(lines)+len(updates))
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) > 0 {
			if _, managed := updates[fields[0]]; managed {
				continue
			}
		}
		kept = append(kept, line)
	}
	for _, key := range keys {
		kept = append(kept, key+" "+updates[key])
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(dir, ".port-settings.*")
	if err != nil {
		return err
	}
	name := temporary.Name()
	if _, err := temporary.WriteString(strings.Join(kept, "\n") + "\n"); err != nil {
		temporary.Close()
		_ = os.Remove(name)
		return err
	}
	if err := temporary.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Chmod(name, 0o644); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("cannot save native settings: %w", err)
	}
	return nil
}

// WriteLauncher points the Melee Unlocked launcher at the vanilla ISO while
// preserving its replay and YouGame settings.
func WriteLauncher(dir, iso string) error {
	if iso == "" {
		return nil
	}
	path := filepath.Join(dir, "launcher.ini")
	lines := []string{}
	if data, err := os.ReadFile(path); err == nil {
		lines = strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	}
	kept := make([]string, 0, len(lines)+1)
	for _, line := range lines {
		if strings.HasPrefix(line, "iso=") {
			continue
		}
		kept = append(kept, line)
	}
	kept = append(kept, "iso="+iso)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(dir, ".launcher.*")
	if err != nil {
		return err
	}
	name := temporary.Name()
	if _, err := temporary.WriteString(strings.Join(kept, "\n") + "\n"); err != nil {
		temporary.Close()
		_ = os.Remove(name)
		return err
	}
	if err := temporary.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Chmod(name, 0o600); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("cannot save native launcher settings: %w", err)
	}
	return nil
}

func boolSetting(value bool) string {
	if value {
		return "1"
	}
	return "0"
}
