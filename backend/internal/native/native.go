// Package native manages the Melee Unlocked native Linux build.
package native

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	api             = "https://api.github.com/repos/Hero88go/melee-unlocked/releases?per_page=10"
	userAgent       = "SlippiOS/0.2"
	fallbackVersion = "1.0.64"
	fallbackURL     = "https://github.com/Hero88go/melee-unlocked/releases/download/v1.0.64/MeleeUnlocked-1.0.64-linux-x86_64.tar.gz"
	assetSuffix     = "-linux-x86_64.tar.gz"
)

type Release struct {
	Version string
	URL     string
}

func Dir(dataDir string) string {
	return filepath.Join(dataDir, "system", "apps", "native")
}

func Binary(dataDir string) string {
	return filepath.Join(Dir(dataDir), "MeleeUnlocked")
}

func Version(dataDir string) string {
	data, err := os.ReadFile(filepath.Join(Dir(dataDir), ".version"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func Installed(dataDir string) bool {
	info, err := os.Stat(Binary(dataDir))
	return err == nil && !info.IsDir()
}

// Latest returns the newest Linux release asset. Callers fall back to the
// pinned build when GitHub is unavailable or rate-limited.
func Latest() (Release, error) {
	request, err := http.NewRequest(http.MethodGet, api, nil)
	if err != nil {
		return Release{}, err
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "application/vnd.github+json")
	client := &http.Client{Timeout: 20 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return Release{}, err
	}
	defer response.Body.Close()
	if response.StatusCode >= 400 {
		return Release{}, fmt.Errorf("%s returned %s", api, response.Status)
	}
	var payload []struct {
		TagName string `json:"tag_name"`
		Draft   bool   `json:"draft"`
		Assets  []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return Release{}, err
	}
	for _, release := range payload {
		if release.Draft {
			continue
		}
		for _, asset := range release.Assets {
			if strings.HasSuffix(asset.Name, assetSuffix) {
				return Release{
					Version: strings.TrimPrefix(release.TagName, "v"),
					URL:     asset.BrowserDownloadURL,
				}, nil
			}
		}
	}
	return Release{}, errors.New("no Linux asset in recent Melee Unlocked releases")
}

// Ensure installs the native build under the app data directory. Existing
// installs are kept so the native launcher can update itself in place.
func Ensure(dataDir string, progress func(done, total int64), log func(string)) (string, error) {
	if log == nil {
		log = func(string) {}
	}
	if progress == nil {
		progress = func(int64, int64) {}
	}
	if Installed(dataDir) {
		return Dir(dataDir), nil
	}
	release, err := Latest()
	if err != nil {
		log("Using pinned Melee Unlocked release: " + err.Error())
		release = Release{Version: fallbackVersion, URL: fallbackURL}
	}
	if release.URL == "" || release.Version == "" {
		return "", errors.New("cannot find a Melee Unlocked Linux release")
	}

	parent := filepath.Dir(Dir(dataDir))
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	archive := filepath.Join(parent, "native-"+release.Version+".tar.gz")
	log("Downloading Melee Unlocked " + release.Version + "…")
	if err := download(release.URL, archive, progress); err != nil {
		return "", err
	}
	defer os.Remove(archive)

	staging := Dir(dataDir) + ".tmp"
	_ = os.RemoveAll(staging)
	if err := extractTarGz(archive, staging); err != nil {
		_ = os.RemoveAll(staging)
		return "", err
	}
	if info, err := os.Stat(filepath.Join(staging, "MeleeUnlocked")); err != nil || info.IsDir() {
		_ = os.RemoveAll(staging)
		return "", errors.New("Melee Unlocked archive has no launcher")
	}
	_ = os.RemoveAll(Dir(dataDir))
	if err := os.Rename(staging, Dir(dataDir)); err != nil {
		_ = os.RemoveAll(staging)
		return "", err
	}
	if err := os.WriteFile(filepath.Join(Dir(dataDir), ".version"), []byte(release.Version+"\n"), 0o644); err != nil {
		return "", err
	}
	return Dir(dataDir), nil
}

func download(url, destination string, progress func(done, total int64)) error {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", userAgent)
	client := &http.Client{Timeout: 15 * time.Minute}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 400 {
		return fmt.Errorf("download returned %s", response.Status)
	}
	partial := destination + ".part"
	file, err := os.Create(partial)
	if err != nil {
		return err
	}
	total := response.ContentLength
	var done int64
	buffer := make([]byte, 64*1024)
	for {
		count, readErr := response.Body.Read(buffer)
		if count > 0 {
			if _, err := file.Write(buffer[:count]); err != nil {
				file.Close()
				_ = os.Remove(partial)
				return err
			}
			done += int64(count)
			progress(done, total)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			file.Close()
			_ = os.Remove(partial)
			return readErr
		}
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(partial)
		return err
	}
	return os.Rename(partial, destination)
}

// extractTarGz strips the archive's single top-level directory.
func extractTarGz(archive, destination string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gzipReader.Close()

	root := filepath.Clean(destination) + string(os.PathSeparator)
	reader := tar.NewReader(gzipReader)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(filepath.ToSlash(header.Name), "./")
		parts := strings.SplitN(name, "/", 2)
		if len(parts) < 2 || strings.TrimSpace(parts[1]) == "" {
			continue
		}
		relative := filepath.Clean(parts[1])
		if relative == "." || relative == ".." ||
			strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
			return fmt.Errorf("archive entry escapes destination: %s", header.Name)
		}
		target := filepath.Join(destination, relative)
		if target != filepath.Clean(destination) &&
			!strings.HasPrefix(target, root) {
			return fmt.Errorf("archive entry escapes destination: %s", header.Name)
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, os.FileMode(header.Mode)&0o7777); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			output, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
				os.FileMode(header.Mode)&0o7777)
			if err != nil {
				return err
			}
			if _, err := io.Copy(output, reader); err != nil {
				output.Close()
				return err
			}
			if err := output.Close(); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			_ = os.Remove(target)
			if err := os.Symlink(header.Linkname, target); err != nil {
				return err
			}
		}
	}
}
