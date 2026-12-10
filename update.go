package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/creativeprojects/go-selfupdate"
)

type installMethod int

const (
	methodUnknown installMethod = iota
	methodAppImage
	methodFlatpak
	methodDeb
	methodRPM
	methodDMG
	methodMSIX
	methodWindowsZip
	methodArchive
	methodAPK
	methodIPA
)

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type ghRelease struct {
	TagName string    `json:"tag_name"`
	Assets  []ghAsset `json:"assets"`
}

type updateInfo struct {
	Version string
	Method  installMethod
	Asset   *ghAsset
}

type upgradeCmd struct {
	Run      string
	Copy     string
	Elevated bool
}

func startUpdateCheck(currentVersion string) <-chan *updateInfo {
	ch := make(chan *updateInfo, 1)

	if currentVersion == "" || currentVersion == "dev" {
		ch <- nil
		return ch
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		repo := selfupdate.ParseSlug(repoSlug)
		latest, found, err := selfupdate.DetectLatest(ctx, repo)
		if err != nil || !found {
			ch <- nil
			return
		}
		if latest.LessOrEqual(currentVersion) {
			ch <- nil
			return
		}

		rel, err := fetchLatestRelease(ctx)
		if err != nil || rel == nil {
			ch <- &updateInfo{Version: latest.Version(), Method: detectInstallMethod(), Asset: nil}
			return
		}

		method := detectInstallMethod()
		asset := selectAsset(rel.Assets, method)

		ch <- &updateInfo{
			Version: latest.Version(),
			Method:  method,
			Asset:   asset,
		}
	}()

	return ch
}

func fetchLatestRelease(ctx context.Context) (*ghRelease, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesAPI, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned %s", resp.Status)
	}

	var rel ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, err
	}
	return &rel, nil
}

func detectInstallMethod() installMethod {
	exe, err := os.Executable()
	if err != nil {
		return methodUnknown
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}

	if os.Getenv("APPIMAGE") != "" {
		return methodAppImage
	}
	if fileExists("/.flatpak-info") {
		return methodFlatpak
	}

	switch runtime.GOOS {
	case "android":
		return methodAPK
	case "ios":
		return methodIPA
	case "linux":
		if strings.HasPrefix(exe, "/usr/bin/") {
			if fileExists("/var/lib/dpkg/info/mtproxy-checker-gui.list") {
				return methodDeb
			}
			if globExists("/var/lib/pacman/local/mtproxy-checker-gui-*") {
				return methodRPM
			}
			if fileExists("/lib/apk/db/installed") && fileContains("/lib/apk/db/installed", "P:mtproxy-checker-gui\n") {
				return methodRPM
			}
			return methodDeb
		}
	case "darwin":
		if strings.Contains(exe, "/Applications/") ||
			strings.Contains(exe, "/Caskroom/") ||
			strings.Contains(exe, "/Cellar/") {
			return methodDMG
		}
	case "windows":
		if strings.Contains(strings.ToLower(exe), `\windowsapps\`) {
			return methodMSIX
		}
		return methodWindowsZip
	}

	return methodArchive
}

func selectAsset(assets []ghAsset, method installMethod) *ghAsset {
	archAliases := archAliases()

	switch method {
	case methodAppImage:
		return findAsset(assets, ".AppImage", archAliases)
	case methodDeb:
		return findAsset(assets, ".deb", archAliases)
	case methodRPM:
		return findAsset(assets, ".rpm", archAliases)
	case methodFlatpak:
		return findAsset(assets, ".flatpak", archAliases)
	case methodDMG:
		return findAsset(assets, ".dmg", archAliases)
	case methodMSIX:
		return findAsset(assets, ".msix", archAliases)
	case methodWindowsZip:
		return findAsset(assets, ".zip", archAliases)
	case methodAPK:
		return findAsset(assets, ".apk", archAliases)
	case methodIPA:
		return nil
	case methodArchive:
		return findAsset(assets, ".tar.gz", archAliases)
	}
	return nil
}

func findAsset(assets []ghAsset, suffix string, archAliases []string) *ghAsset {
	var best *ghAsset
	for i := range assets {
		a := &assets[i]
		name := strings.ToLower(a.Name)
		if !strings.HasSuffix(name, strings.ToLower(suffix)) {
			continue
		}
		matched := false
		for _, alias := range archAliases {
			if strings.Contains(name, alias) {
				matched = true
				break
			}
		}
		if !matched && (strings.Contains(name, "all") || strings.Contains(name, "universal")) {
			matched = true
		}
		if !matched {
			continue
		}
		if best == nil {
			best = a
			continue
		}
		bestName := strings.ToLower(best.Name)
		bestIsGeneric := strings.Contains(bestName, "all") || strings.Contains(bestName, "universal")
		currentIsGeneric := strings.Contains(name, "all") || strings.Contains(name, "universal")
		if bestIsGeneric && !currentIsGeneric {
			best = a
		}
	}
	return best
}

func archAliases() []string {
	switch runtime.GOARCH {
	case "amd64":
		return []string{"amd64", "x86_64"}
	case "arm64":
		return []string{"arm64", "aarch64"}
	default:
		return []string{runtime.GOARCH}
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func globExists(pattern string) bool {
	m, _ := filepath.Glob(pattern)
	return len(m) > 0
}

func fileContains(path, needle string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return strings.Contains(string(b), needle)
}

func performSelfUpdate(ctx context.Context, info *updateInfo) error {
	if info.Asset == nil {
		return fmt.Errorf("no asset selected for update")
	}
	exe, err := selfupdate.ExecutablePath()
	if err != nil {
		return fmt.Errorf("could not locate executable path: %w", err)
	}
	return selfupdate.UpdateTo(ctx, info.Asset.BrowserDownloadURL, info.Asset.Name, exe)
}

func downloadAsset(url, name string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, "Downloads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dest := filepath.Join(dir, name)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("server responded with %s", resp.Status)
	}

	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(f, resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return dest, nil
}

func upgradeCommand(method installMethod, path string) upgradeCmd {
	quoted := shellQuote(path)

	switch method {
	case methodDeb:
		return upgradeCmd{
			Run:      "apt-get install -y " + quoted,
			Copy:     "sudo apt install " + quoted,
			Elevated: true,
		}
	case methodRPM:
		if _, err := exec.LookPath("dnf"); err == nil {
			return upgradeCmd{
				Run:      "dnf install -y " + quoted,
				Copy:     "sudo dnf install " + quoted,
				Elevated: true,
			}
		}
		if _, err := exec.LookPath("zypper"); err == nil {
			return upgradeCmd{
				Run:      "zypper --non-interactive install " + quoted,
				Copy:     "sudo zypper install " + quoted,
				Elevated: true,
			}
		}
		return upgradeCmd{
			Run:      "dnf install -y " + quoted,
			Copy:     "sudo dnf install " + quoted,
			Elevated: true,
		}
	case methodFlatpak:
		return upgradeCmd{
			Run:  "flatpak install --user --reinstall -y " + quoted,
			Copy: "flatpak install --user --reinstall " + quoted,
		}
	case methodDMG:
		return upgradeCmd{
			Run:  "open " + quoted,
			Copy: "open " + quoted,
		}
	case methodMSIX:
		ps := "Add-AppxPackage -Path '" + strings.ReplaceAll(path, `'`, "") + `'`
		return upgradeCmd{
			Run:  `powershell -NoProfile -ExecutionPolicy Bypass -Command "` + ps + `"`,
			Copy: `powershell -NoProfile -Command "` + ps + `"`,
		}
	case methodWindowsZip:
		return upgradeCmd{
			Run:  "explorer " + winQuote(filepath.Dir(path)),
			Copy: "explorer " + winQuote(filepath.Dir(path)),
		}
	default:
		return upgradeCmd{}
	}
}

func shellQuote(s string) string {
	if runtime.GOOS == "windows" {
		return winQuote(s)
	}
	return `'` + strings.ReplaceAll(s, `'`, `'\''`) + `'`
}

func winQuote(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, "") + `"`
}

func installInstructions(method installMethod, path string) string {
	switch method {
	case methodDeb:
		return fmt.Sprintf("To install, run:\n\nsudo apt install %s", path)
	case methodRPM:
		return fmt.Sprintf("To install, run:\n\nsudo dnf install %s\n\nor\n\nsudo zypper install %s", path, path)
	case methodFlatpak:
		return fmt.Sprintf("To install, run:\n\nflatpak install --user --reinstall %s", path)
	case methodDMG:
		return fmt.Sprintf("Open the downloaded DMG and drag the app to Applications:\n\n%s", path)
	case methodMSIX:
		return fmt.Sprintf("To install, run in PowerShell:\n\nAdd-AppxPackage -Path \"%s\"", path)
	case methodWindowsZip:
		return fmt.Sprintf("Extract the new version and replace the old executable:\n\n%s", path)
	case methodAPK:
		return fmt.Sprintf("Open the downloaded APK to install the update:\n\n%s", path)
	default:
		return fmt.Sprintf("Downloaded to:\n%s\n\nInstall it the same way you installed the current version.", path)
	}
}
