package native

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteSettingsPreservesUnknownKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "port-settings.ini")
	original := "# player bindings\nkey_A 1\npad_A 2\nvolume 50\nfullscreen 0\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	values := map[string]any{
		"native": map[string]any{
			"fps":        int64(120),
			"scale":      int64(3),
			"aspect":     int64(3),
			"widescreen": true,
			"vsync":      true,
			"show_fps":   true,
			"volume":     int64(70),
			"music":      int64(30),
		},
	}
	if err := WriteSettings(dir, values); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"key_A 1", "pad_A 2", "volume 70", "fullscreen 1", "fps 120",
		"scale 3", "aspect 3", "truewidescreen 1", "vsync 1", "showfps 1",
		"music 30",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
	if strings.Count(text, "volume ") != 1 {
		t.Fatalf("volume duplicated:\n%s", text)
	}
}

func TestWriteLauncherPreservesSession(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "launcher.ini")
	if err := os.WriteFile(path, []byte("iso=/old/melee.iso\nygextension=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteLauncher(dir, "/new/melee.iso"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Count(text, "iso=") != 1 || !strings.Contains(text, "iso=/new/melee.iso") {
		t.Fatalf("iso not replaced:\n%s", text)
	}
	if !strings.Contains(text, "ygextension=1") {
		t.Fatalf("session setting lost:\n%s", text)
	}
}

func TestWriteSettingsDefaults(t *testing.T) {
	dir := t.TempDir()
	if err := WriteSettings(dir, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "port-settings.ini"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"fps 60", "volume 70", "fullscreen 1", "truewidescreen 1"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("missing %q in:\n%s", want, data)
		}
	}
}
