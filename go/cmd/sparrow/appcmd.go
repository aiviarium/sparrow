package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// The desktop app is published as GitHub release assets, checked against
// the release's SHA256SUMS:
//
//	sparrow-desktop_linux_<arch>, sparrow-desktop_windows_amd64.exe,
//	sparrow-desktop_darwin_universal.zip (Sparrow.app)
var releasesAPIURL = "https://api.github.com/repos/aiviarium/sparrow/releases"

type release struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
		Size int64  `json:"size"`
	} `json:"assets"`
}

func appAsset() string {
	switch runtime.GOOS {
	case "darwin":
		return "sparrow-desktop_darwin_universal.zip"
	case "windows":
		return "sparrow-desktop_windows_" + runtime.GOARCH + ".exe"
	}
	return "sparrow-desktop_" + runtime.GOOS + "_" + runtime.GOARCH
}

func appDir() (string, error) {
	if d := os.Getenv("SPARROW_APP_DIR"); d != "" {
		return d, nil
	}
	if runtime.GOOS == "darwin" {
		h, err := os.UserHomeDir()
		return filepath.Join(h, "Applications"), err
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "sparrow", "app"), nil
	}
	if runtime.GOOS == "windows" {
		d, err := os.UserCacheDir() // %LocalAppData%
		return filepath.Join(d, "Sparrow"), err
	}
	h, err := os.UserHomeDir()
	return filepath.Join(h, ".local", "share", "sparrow", "app"), err
}

// appBinary returns the installed app's executable.
func appBinary(dir string) string {
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(dir, "Sparrow.app", "Contents", "MacOS", "sparrow-desktop")
	case "windows":
		return filepath.Join(dir, "sparrow-desktop.exe")
	}
	return filepath.Join(dir, "sparrow-desktop")
}

func versionFile(dir string) string { return filepath.Join(dir, ".sparrow-desktop-version") }

func installedVersion(dir string) string {
	b, _ := os.ReadFile(versionFile(dir))
	return strings.TrimSpace(string(b))
}

func getJSON(ctx context.Context, u string, v any) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	if t := os.Getenv("GITHUB_TOKEN"); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: HTTP %d", u, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func download(ctx context.Context, u string, max int64) ([]byte, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", u, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, max))
}

func findRelease(ctx context.Context, version string) (*release, error) {
	var r release
	u := releasesAPIURL + "/latest"
	if version != "" && version != "latest" {
		u = releasesAPIURL + "/tags/" + version
	}
	if err := getJSON(ctx, u, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// sumFor finds name in a SHA256SUMS file.
func sumFor(sums []byte, name string) (string, bool) {
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			return strings.ToLower(f[0]), true
		}
	}
	return "", false
}

func installApp(ctx context.Context, version string, out io.Writer) (string, error) {
	r, err := findRelease(ctx, version)
	if err != nil {
		return "", err
	}
	want := appAsset()
	var assetURL, sumsURL string
	for _, a := range r.Assets {
		switch a.Name {
		case want:
			assetURL = a.URL
		case "SHA256SUMS":
			sumsURL = a.URL
		}
	}
	if assetURL == "" {
		return "", fmt.Errorf("release %s has no desktop app for %s/%s (%s)", r.Tag, runtime.GOOS, runtime.GOARCH, want)
	}
	if sumsURL == "" {
		return "", fmt.Errorf("release %s has no SHA256SUMS, so its files cannot be checked", r.Tag)
	}
	sums, err := download(ctx, sumsURL, 1<<20)
	if err != nil {
		return "", err
	}
	sum, ok := sumFor(sums, want)
	if !ok {
		return "", fmt.Errorf("SHA256SUMS of %s does not list %s", r.Tag, want)
	}
	fmt.Fprintf(out, "downloading %s %s\n", want, r.Tag)
	b, err := download(ctx, assetURL, 512<<20)
	if err != nil {
		return "", err
	}
	got := sha256.Sum256(b)
	if hex.EncodeToString(got[:]) != sum {
		return "", fmt.Errorf("%s does not match its SHA-256 in SHA256SUMS; not installing it", want)
	}
	dir, err := appDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if strings.HasSuffix(want, ".zip") {
		if err := unzipApp(b, dir); err != nil {
			return "", err
		}
	} else {
		bin := appBinary(dir)
		tmp := bin + ".new"
		if err := os.WriteFile(tmp, b, 0o755); err != nil {
			return "", err
		}
		if err := os.Rename(tmp, bin); err != nil {
			return "", err
		}
		if runtime.GOOS == "linux" {
			writeDesktopEntry(bin)
		}
	}
	if err := os.WriteFile(versionFile(dir), []byte(r.Tag+"\n"), 0o644); err != nil {
		return "", err
	}
	fmt.Fprintf(out, "installed Sparrow %s in %s\n", r.Tag, dir)
	return r.Tag, nil
}

// unzipApp extracts Sparrow.app from a zip into dir.
func unzipApp(b []byte, dir string) error {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return err
	}
	dst := filepath.Join(dir, "Sparrow.app")
	tmp := dst + ".new"
	_ = os.RemoveAll(tmp)
	for _, f := range zr.File {
		name := filepath.Clean(f.Name)
		rest, ok := strings.CutPrefix(name, "Sparrow.app")
		if !ok || strings.Contains(name, "..") {
			continue
		}
		p := filepath.Join(tmp, rest)
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(p, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return err
		}
		if err := os.WriteFile(p, data, f.Mode().Perm()|0o600); err != nil {
			return err
		}
	}
	_ = os.RemoveAll(dst)
	return os.Rename(tmp, dst)
}

// writeDesktopEntry adds Sparrow to the desktop's application menu and
// registers it for sparrow:// links.
func writeDesktopEntry(bin string) {
	d := os.Getenv("XDG_DATA_HOME")
	if d == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return
		}
		d = filepath.Join(h, ".local", "share")
	}
	apps := filepath.Join(d, "applications")
	if os.MkdirAll(apps, 0o755) != nil {
		return
	}
	entry := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=Sparrow\nExec=%s %%u\nTerminal=false\nCategories=Network;\nMimeType=x-scheme-handler/sparrow;\n", bin)
	if os.WriteFile(filepath.Join(apps, "sparrow.desktop"), []byte(entry), 0o644) == nil {
		_ = exec.Command("xdg-mime", "default", "sparrow.desktop", "x-scheme-handler/sparrow").Run()
	}
}

func openApp(args []string) error {
	dir, err := appDir()
	if err != nil {
		return err
	}
	bin := appBinary(dir)
	if _, err := os.Stat(bin); err != nil {
		return errors.New("the desktop app is not installed: run sparrow app install")
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", append([]string{"-a", filepath.Join(dir, "Sparrow.app"), "--args"}, args...)...)
	} else {
		cmd = exec.Command(bin, args...)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// appMain is "sparrow app install|update|open|version".
func appMain(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: sparrow app install [-version vX.Y.Z] | update | open [sparrow://...] | version")
		os.Exit(2)
	}
	ctx, cancel := cmdContext(15 * time.Minute)
	defer cancel()
	switch args[0] {
	case "install":
		fs := flag.NewFlagSet("sparrow app install", flag.ExitOnError)
		v := fs.String("version", "latest", "the release to install")
		_ = fs.Parse(args[1:])
		if _, err := installApp(ctx, *v, os.Stderr); err != nil {
			die(err)
		}
	case "update":
		dir, err := appDir()
		if err != nil {
			die(err)
		}
		r, err := findRelease(ctx, "latest")
		if err != nil {
			die(err)
		}
		if cur := installedVersion(dir); cur == r.Tag {
			fmt.Fprintln(os.Stderr, "Sparrow", cur, "is the latest release")
			return
		}
		if _, err := installApp(ctx, r.Tag, os.Stderr); err != nil {
			die(err)
		}
	case "open":
		if err := openApp(args[1:]); err != nil {
			die(err)
		}
	case "version":
		dir, err := appDir()
		if err != nil {
			die(err)
		}
		if v := installedVersion(dir); v != "" {
			fmt.Println(v)
		} else {
			die(errors.New("the desktop app is not installed"))
		}
	default:
		die(fmt.Errorf("unknown app command %q", args[0]))
	}
}
