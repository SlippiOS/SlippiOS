package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/SlippiOS/SlippiOS/backend/internal/auth"
	"github.com/SlippiOS/SlippiOS/backend/internal/settings"
)

func TestFilterGameIDs(t *testing.T) {
	dir := t.TempDir()
	write := func(name, id string) settings.ISO {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(id), 0o644); err != nil {
			t.Fatal(err)
		}
		return settings.ISO{Path: path, Name: name, Valid: true}
	}
	melee := write("melee.iso", "GALE01")
	training := write("training.iso", "GTME01")
	other := write("other.iso", "GMSE04")
	entries := []settings.ISO{melee, training, other}

	filtered := filterGameIDs(entries, "GALE,GTME")
	if len(filtered) != 2 || filtered[0].Path != melee.Path || filtered[1].Path != training.Path {
		t.Fatalf("filtered = %+v", filtered)
	}
	if got := filterGameIDs(entries, ""); len(got) != len(entries) {
		t.Fatalf("empty filter kept %d of %d", len(got), len(entries))
	}
}

func TestReadCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")
	if err := os.WriteFile(path, []byte(`{"email":"a@example.com","password":"secret"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	value, err := readCredentials(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if value.Email != "a@example.com" || value.Password != "secret" {
		t.Fatalf("credentials = %#v", value)
	}

	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readCredentials(bad, false); err == nil {
		t.Fatal("invalid file accepted")
	}
	if _, err := readCredentials(filepath.Join(t.TempDir(), "missing"), false); err == nil {
		t.Fatal("missing file accepted")
	}
}

func TestLoginCommandInstallsLogin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/identity":
			_, _ = w.Write([]byte(`{"idToken":"token","localId":"uid"}`))
		case "/graphql":
			_, _ = w.Write([]byte(`{"data":{"getUser":{
				"displayName":"Player One",
				"connectCode":{"code":"PLR#1"},
				"private":{"playKey":"key"}
			}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	savedKey, savedIdentity, savedGraphQL, savedClient := auth.APIKey, auth.IdentityURL, auth.GraphQLURL, auth.Client
	auth.APIKey = "test"
	auth.IdentityURL = server.URL + "/identity"
	auth.GraphQLURL = server.URL + "/graphql"
	auth.Client = server.Client()
	t.Cleanup(func() {
		auth.APIKey, auth.IdentityURL, auth.GraphQLURL, auth.Client = savedKey, savedIdentity, savedGraphQL, savedClient
	})

	root := t.TempDir()
	t.Setenv("SLIPPIOS_DATA", root)

	var output bytes.Buffer
	mode := &modes{json: true, out: &output, err: &output}
	if err := runLogin(mode, loginOptions{email: "player@example.com", password: "secret"}); err != nil {
		t.Fatal(err)
	}

	var payload map[string]any
	if err := json.Unmarshal(output.Bytes(), &payload); err != nil {
		t.Fatalf("output = %q: %v", output.String(), err)
	}
	if payload["ok"] != true || payload["connect_code"] != "PLR#1" {
		t.Fatalf("payload = %#v", payload)
	}

	paths := settings.PathsFor(root)
	installed, err := os.ReadFile(paths.DolphinUserFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(installed), `"playKey": "key"`) {
		t.Fatalf("installed = %s", installed)
	}
}

func TestLogoutCommandRemovesLogin(t *testing.T) {
	root := t.TempDir()
	t.Setenv("SLIPPIOS_DATA", root)
	paths := settings.PathsFor(root)
	targets := []string{
		paths.Resolve(settings.DefaultUserJSON),
		paths.DolphinUserFile,
		filepath.Join(paths.DolphinStableDir, "Slippi", "user.json"),
	}
	for _, target := range targets {
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(`{"uid":"u","playKey":"k","connectCode":"A#1"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var output bytes.Buffer
	mode := &modes{json: true, out: &output, err: &output}
	if err := runLogout(mode); err != nil {
		t.Fatal(err)
	}
	for _, target := range targets {
		if _, err := os.Stat(target); !os.IsNotExist(err) {
			t.Fatalf("%s still exists (err=%v)", target, err)
		}
	}
	var payload map[string]any
	if err := json.Unmarshal(output.Bytes(), &payload); err != nil {
		t.Fatalf("output = %q: %v", output.String(), err)
	}
	if payload["ok"] != true || payload["signed_in"] != false {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestWatchCancelStopsProcessGroup(t *testing.T) {
	command := exec.Command("sleep", "30")
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	path := filepath.Join(t.TempDir(), "cancel")
	go watchCancel(path, command.Process.Pid, done)

	wait := make(chan error, 1)
	go func() { wait <- command.Wait() }()
	if err := os.WriteFile(path, []byte("cancel\n"), 0o644); err != nil {
		close(done)
		t.Fatal(err)
	}

	select {
	case <-wait:
	case <-time.After(5 * time.Second):
		close(done)
		t.Fatal("process was not stopped")
	}
	close(done)
}

func TestDolphinArgsPerPort(t *testing.T) {
	values := map[string]any{"dolphin": map[string]any{
		"controller1": "pad",
		"controller2": "adapter",
		"controller3": "keyboard",
		"controller4": "none",
	}}
	args := dolphinArgs(values)
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"Dolphin.Core.SIDevice0=6",
		"Dolphin.Core.SIDevice1=12",
		"Dolphin.Core.SIDevice2=7",
		"Dolphin.Core.SIDevice3=0",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in %s", want, joined)
		}
	}
}

func TestCommandTree(t *testing.T) {
	root := newRootCommand()
	paths := [][]string{
		{"status"},
		{"settings"},
		{"settings", "show"},
		{"settings", "set"},
		{"isos"},
		{"login"},
		{"logout"},
		{"net"},
		{"update"},
		{"os"},
		{"os", "check"},
		{"os", "status"},
		{"os", "update"},
		{"os", "reboot"},
		{"play"},
		{"dolphin"},
		{"dolphin", "config"},
		{"dolphin", "reset"},
		{"controllers"},
		{"controllers", "list"},
		{"controllers", "profiles"},
		{"controllers", "set"},
		{"controllers", "auto"},
		{"gecko"},
		{"gecko", "list"},
		{"gecko", "set"},
		{"gecko", "add"},
		{"gecko", "remove"},
		{"replay"},
		{"replay", "list"},
		{"replay", "play"},
		{"display"},
		{"display", "apply"},
		{"display", "modes"},
		{"display", "mode"},
		{"display", "custom"},
		{"audio"},
		{"audio", "sinks"},
		{"poweroff"},
		{"wifi"},
		{"wifi", "scan"},
		{"wifi", "status"},
		{"wifi", "connect"},
	}
	for _, path := range paths {
		command, _, err := root.Find(path)
		if err != nil {
			t.Fatalf("find %v: %v", path, err)
		}
		if command == nil {
			t.Fatalf("missing command %v", path)
		}
	}
}
