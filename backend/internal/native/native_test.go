package native

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func writeTarGz(t *testing.T, entries map[string]string) string {
	t.Helper()
	var buffer bytes.Buffer
	gzipWriter := gzip.NewWriter(&buffer)
	tarWriter := tar.NewWriter(gzipWriter)
	for name, body := range entries {
		header := &tar.Header{
			Name: name,
			Mode: 0o755,
			Size: int64(len(body)),
		}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := tarWriter.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "archive.tar.gz")
	if err := os.WriteFile(path, buffer.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExtractTarGzStripsTopLevel(t *testing.T) {
	archive := writeTarGz(t, map[string]string{
		"MeleeUnlocked-1.0.64/MeleeUnlocked": "binary",
		"MeleeUnlocked-1.0.64/lib/libfoo.so": "library",
	})
	destination := filepath.Join(t.TempDir(), "native")
	if err := extractTarGz(archive, destination); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(destination, "MeleeUnlocked"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "binary" {
		t.Fatalf("launcher = %q", data)
	}
	if _, err := os.Stat(filepath.Join(destination, "lib", "libfoo.so")); err != nil {
		t.Fatal(err)
	}
}

func TestExtractTarGzRejectsTraversal(t *testing.T) {
	archive := writeTarGz(t, map[string]string{
		"MeleeUnlocked-1.0.64/../escape": "bad",
	})
	if err := extractTarGz(archive, filepath.Join(t.TempDir(), "native")); err == nil {
		t.Fatal("expected traversal error")
	}
}
