package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/SlippiOS/SlippiOS/backend/internal/settings"
	"github.com/spf13/cobra"
)

func newISOsCommand(mode *modes) *cobra.Command {
	return &cobra.Command{
		Use:   "isos",
		Short: "List Melee images",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			paths := settings.DefaultPaths()
			entries := filterGameIDs(paths.FindISOs(), os.Getenv("SLIPPIOS_GAME_IDS"))
			payload := make([]map[string]any, 0, len(entries))
			for _, entry := range entries {
				payload = append(payload, map[string]any{
					"path": entry.Path, "name": entry.Name,
					"valid": entry.Valid, "reason": entry.Reason,
				})
			}
			mountError := ""
			if data, err := os.ReadFile(filepath.Join(paths.DataDir, "system", "isos-mount")); err == nil {
				text := strings.TrimSpace(string(data))
				if text != "" && text != "mounted" {
					mountError = text
				}
			}
			mounted := os.Getenv("SLIPPIOS_ISOS") != "" || isMountpoint(paths.ISODir)
			if mounted {
				mountError = ""
			}
			return mode.emit(map[string]any{
				"ok":          true,
				"isos":        payload,
				"mounted":     mounted,
				"mount_error": mountError,
			}, func() {
				if len(entries) == 0 {
					mode.println("No game images found in " + paths.ISODir + ".")
					return
				}
				for _, entry := range entries {
					state := "ok"
					if !entry.Valid {
						state = entry.Reason
					}
					mode.printf("%s: %s\n", entry.Name, state)
				}
			})
		},
	}
}

// filterGameIDs keeps only images whose six-byte disc ID starts with one of
// the comma-separated prefixes. An empty filter keeps everything, matching the
// console behavior; the app uses GALE,GTME for the homelab library.
func filterGameIDs(entries []settings.ISO, prefixes string) []settings.ISO {
	prefixes = strings.TrimSpace(prefixes)
	if prefixes == "" {
		return entries
	}
	allowed := make([]string, 0, 2)
	for _, prefix := range strings.Split(prefixes, ",") {
		prefix = strings.ToUpper(strings.TrimSpace(prefix))
		if prefix != "" {
			allowed = append(allowed, prefix)
		}
	}
	if len(allowed) == 0 {
		return entries
	}
	filtered := make([]settings.ISO, 0, len(entries))
	for _, entry := range entries {
		file, err := os.Open(entry.Path)
		if err != nil {
			continue
		}
		header := make([]byte, 6)
		_, readErr := file.ReadAt(header, 0)
		file.Close()
		if readErr != nil {
			continue
		}
		gameID := strings.ToUpper(string(header))
		for _, prefix := range allowed {
			if strings.HasPrefix(gameID, prefix) {
				filtered = append(filtered, entry)
				break
			}
		}
	}
	return filtered
}

func isMountpoint(path string) bool {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) > 4 && fields[4] == path {
			return true
		}
	}
	return false
}
