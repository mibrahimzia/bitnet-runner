package updater

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const LatestReleaseURL = "https://api.github.com/repos/mibrahimzia/bitnet-runner/releases/latest"

type ReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type GitHubRelease struct {
	TagName     string         `json:"tag_name"`
	Name        string         `json:"name"`
	Body        string         `json:"body"`
	HTMLURL     string         `json:"html_url"`
	PublishedAt string         `json:"published_at"`
	Assets      []ReleaseAsset `json:"assets"`
}

type UpdateInfo struct {
	CurrentVersion  string `json:"currentVersion"`
	LatestVersion   string `json:"latestVersion"`
	UpdateAvailable bool   `json:"updateAvailable"`
	ReleaseNotes    string `json:"releaseNotes"`
	ReleaseURL      string `json:"releaseUrl"`
	AssetName       string `json:"assetName"`
	DownloadURL     string `json:"downloadUrl"`
	AssetSize       int64  `json:"assetSize"`
}

type UpdateProgress struct {
	Stage      string  `json:"stage"`
	Progress   float64 `json:"progress"`
	Downloaded int64   `json:"downloaded"`
	Total      int64   `json:"total"`
	Message    string  `json:"message"`
}

// CheckLatest queries GitHub Releases latest endpoint and matches the current OS asset.
func CheckLatest(currentVersion string) (*UpdateInfo, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, LatestReleaseURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "bitnet-runner-updater")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to check updates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update check returned status %s", resp.Status)
	}

	var release GitHubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("failed to parse release metadata: %w", err)
	}

	latestVer := strings.TrimPrefix(strings.TrimSpace(release.TagName), "v")
	curVer := strings.TrimPrefix(strings.TrimSpace(currentVersion), "v")

	asset := selectPlatformAsset(release.Assets)
	info := &UpdateInfo{
		CurrentVersion:  curVer,
		LatestVersion:   latestVer,
		UpdateAvailable: isNewerVersion(latestVer, curVer) && asset != nil,
		ReleaseNotes:    release.Body,
		ReleaseURL:      release.HTMLURL,
	}
	if asset != nil {
		info.AssetName = asset.Name
		info.DownloadURL = asset.BrowserDownloadURL
		info.AssetSize = asset.Size
	}

	return info, nil
}

// Apply downloads the update asset to a temp folder, preserves all ~/.bitnet-runner data,
// schedules replacement/relaunch, and returns nil so the caller can quit cleanly.
func Apply(info *UpdateInfo, onProgress func(UpdateProgress)) error {
	if info == nil || info.DownloadURL == "" {
		return fmt.Errorf("no compatible update asset found for %s/%s", runtime.GOOS, runtime.GOARCH)
	}

	if err := validateDownloadURL(info.DownloadURL); err != nil {
		return err
	}

	if onProgress != nil {
		onProgress(UpdateProgress{Stage: "downloading", Progress: 0, Message: "Downloading update..."})
	}

	tmpDir, err := os.MkdirTemp("", "bitnet-runner-update-*")
	if err != nil {
		return fmt.Errorf("failed to create temp update dir: %w", err)
	}

	safeAsset := filepath.Base(info.AssetName)
	if safeAsset == "." || safeAsset == ".." || safeAsset == "" {
		return fmt.Errorf("invalid asset name")
	}
	downloadPath := filepath.Join(tmpDir, safeAsset)

	if err := downloadFile(info.DownloadURL, downloadPath, onProgress); err != nil {
		return err
	}

	if onProgress != nil {
		onProgress(UpdateProgress{Stage: "installing", Progress: 100, Message: "Installing update and relaunching..."})
	}

	currentExe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to locate running executable: %w", err)
	}
	currentExe, _ = filepath.EvalSymlinks(currentExe)

	switch runtime.GOOS {
	case "windows":
		return applyWindowsUpdate(downloadPath, currentExe)
	case "darwin":
		return applyDarwinUpdate(downloadPath, tmpDir, currentExe)
	default:
		return applyLinuxUpdate(downloadPath, currentExe)
	}
}

func validateDownloadURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" {
		return fmt.Errorf("refusing non-HTTPS update URL")
	}
	host := strings.ToLower(parsed.Hostname())
	allowed := host == "github.com" ||
		host == "objects.githubusercontent.com" ||
		strings.HasSuffix(host, ".githubusercontent.com")
	if !allowed {
		return fmt.Errorf("unexpected update download host: %s", host)
	}
	return nil
}

func downloadFile(downloadURL string, destPath string, onProgress func(UpdateProgress)) error {
	client := &http.Client{Timeout: 10 * time.Minute}
	req, err := http.NewRequest(http.MethodGet, downloadURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "bitnet-runner-updater")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status %s", resp.Status)
	}

	out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return fmt.Errorf("failed to create staged file: %w", err)
	}

	total := resp.ContentLength
	var downloaded int64
	buf := make([]byte, 32*1024)
	lastEmit := time.Now()

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := out.Write(buf[:n]); writeErr != nil {
				out.Close()
				return fmt.Errorf("failed writing staged file: %w", writeErr)
			}
			downloaded += int64(n)
			if onProgress != nil && time.Since(lastEmit) > 120*time.Millisecond {
				var pct float64
				if total > 0 {
					pct = float64(downloaded) / float64(total) * 100
				}
				onProgress(UpdateProgress{
					Stage:      "downloading",
					Progress:   pct,
					Downloaded: downloaded,
					Total:      total,
					Message:    "Downloading update...",
				})
				lastEmit = time.Now()
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			out.Close()
			return fmt.Errorf("download interrupted: %w", readErr)
		}
	}

	if err := out.Close(); err != nil {
		return fmt.Errorf("failed to close staged file: %w", err)
	}
	return nil
}

func selectPlatformAsset(assets []ReleaseAsset) *ReleaseAsset {
	isInstalledWindows := false
	if runtime.GOOS == "windows" {
		if exe, err := os.Executable(); err == nil {
			uninstaller := filepath.Join(filepath.Dir(exe), "unins000.exe")
			if _, statErr := os.Stat(uninstaller); statErr == nil {
				isInstalledWindows = true
			}
		}
	}

	var fallback *ReleaseAsset
	for i := range assets {
		a := &assets[i]
		name := strings.ToLower(a.Name)

		switch runtime.GOOS {
		case "windows":
			if isInstalledWindows && strings.Contains(name, "setup") && strings.HasSuffix(name, ".exe") {
				return a
			}
			if !isInstalledWindows && strings.Contains(name, "windows") && strings.HasSuffix(name, ".exe") && !strings.Contains(name, "setup") {
				return a
			}
			if strings.Contains(name, "windows") && strings.HasSuffix(name, ".exe") {
				fallback = a
			}
		case "darwin":
			if strings.Contains(name, "darwin") && strings.HasSuffix(name, ".zip") {
				return a
			}
		default:
			if strings.Contains(name, "linux") && !strings.HasSuffix(name, ".txt") {
				return a
			}
		}
	}
	return fallback
}

func applyWindowsUpdate(downloadPath string, currentExe string) error {
	lower := strings.ToLower(downloadPath)
	scriptPath := filepath.Join(filepath.Dir(downloadPath), "apply_update.cmd")

	var script string
	if strings.Contains(lower, "setup") && strings.HasSuffix(lower, ".exe") {
		script = fmt.Sprintf(
			"@echo off\r\n"+
				"timeout /t 2 /nobreak >nul\r\n"+
				"\"%s\" /VERYSILENT /SUPPRESSMSGBOXES /NORESTART\r\n"+
				"start \"\" \"%s\"\r\n"+
				"del \"%%~f0\"\r\n",
			downloadPath, currentExe,
		)
	} else {
		script = fmt.Sprintf(
			"@echo off\r\n"+
				"timeout /t 2 /nobreak >nul\r\n"+
				"move /Y \"%s\" \"%s\"\r\n"+
				"start \"\" \"%s\"\r\n"+
				"del \"%%~f0\"\r\n",
			downloadPath, currentExe, currentExe,
		)
	}

	if err := os.WriteFile(scriptPath, []byte(script), 0600); err != nil {
		return fmt.Errorf("failed to create Windows update script: %w", err)
	}

	cmd := exec.Command("cmd.exe", "/C", scriptPath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to launch updater helper: %w", err)
	}
	return nil
}

func applyLinuxUpdate(downloadPath string, currentExe string) error {
	if err := os.Chmod(downloadPath, 0755); err != nil {
		return fmt.Errorf("failed to mark updated binary executable: %w", err)
	}

	backupPath := currentExe + ".bak"
	_ = os.Remove(backupPath)

	if err := os.Rename(currentExe, backupPath); err != nil {
		return fmt.Errorf("failed to stage current binary backup: %w", err)
	}

	if err := os.Rename(downloadPath, currentExe); err != nil {
		if copyErr := copyExecutableFile(downloadPath, currentExe); copyErr != nil {
			_ = os.Rename(backupPath, currentExe)
			return fmt.Errorf("failed to replace binary: %w", copyErr)
		}
	}
	_ = os.Remove(backupPath)

	cmd := exec.Command(currentExe)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("updated binary installed, but relaunch failed: %w", err)
	}
	return nil
}

func applyDarwinUpdate(downloadPath string, tmpDir string, currentExe string) error {
	extractDir := filepath.Join(tmpDir, "extracted")
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		return err
	}

	if out, err := exec.Command("/usr/bin/ditto", "-xk", downloadPath, extractDir).CombinedOutput(); err != nil {
		return fmt.Errorf("failed to extract macOS update: %v (%s)", err, string(out))
	}

	newAppPath := ""
	entries, err := os.ReadDir(extractDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() && strings.HasSuffix(entry.Name(), ".app") {
			newAppPath = filepath.Join(extractDir, entry.Name())
			break
		}
	}
	if newAppPath == "" {
		return fmt.Errorf("no .app bundle found in macOS release archive")
	}

	// currentExe is typically <App>.app/Contents/MacOS/<bin>
	appBundle := filepath.Clean(filepath.Join(filepath.Dir(currentExe), "..", ".."))
	if !strings.HasSuffix(appBundle, ".app") {
		return fmt.Errorf("cannot determine current .app bundle from %s", currentExe)
	}

	backupApp := appBundle + ".bak"
	_ = os.RemoveAll(backupApp)
	if err := os.Rename(appBundle, backupApp); err != nil {
		return fmt.Errorf("failed to backup current app bundle: %w", err)
	}
	if err := exec.Command("/usr/bin/ditto", newAppPath, appBundle).Run(); err != nil {
		_ = os.Rename(backupApp, appBundle)
		return fmt.Errorf("failed to install updated app bundle: %w", err)
	}
	_ = os.RemoveAll(backupApp)

	cmd := exec.Command("/usr/bin/open", "-n", appBundle)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("updated app installed, but relaunch failed: %w", err)
	}
	return nil
}

func copyExecutableFile(src string, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func isNewerVersion(latest string, current string) bool {
	if latest == "" {
		return false
	}
	if current == "" || current == "dev" {
		return true
	}

	lParts := parseSemver(latest)
	cParts := parseSemver(current)
	for i := 0; i < 3; i++ {
		if lParts[i] > cParts[i] {
			return true
		}
		if lParts[i] < cParts[i] {
			return false
		}
	}
	return false
}

func parseSemver(v string) [3]int {
	var parts [3]int
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexAny(v, "-+"); idx != -1 {
		v = v[:idx]
	}
	segments := strings.Split(v, ".")
	for i := 0; i < 3 && i < len(segments); i++ {
		n, err := strconv.Atoi(segments[i])
		if err == nil {
			parts[i] = n
		}
	}
	return parts
}
