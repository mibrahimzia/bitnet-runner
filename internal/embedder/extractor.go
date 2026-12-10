package embedder

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/mibrahimzia/bitnet-runner/internal/utils"
	"github.com/mibrahimzia/bitnet-runner/native/bitnet-engine/darwin"
	"github.com/mibrahimzia/bitnet-runner/native/bitnet-engine/linux"
	"github.com/mibrahimzia/bitnet-runner/native/bitnet-engine/windows"
)

func engineBinaryName() string {
	if runtime.GOOS == "windows" {
		return "bitnet.exe"
	}
	return "bitnet"
}

func getPlatformFS() embed.FS {
	switch runtime.GOOS {
	case "windows":
		return windows.GetFS()
	case "darwin":
		return darwin.GetFS()
	default:
		return linux.GetFS()
	}
}

// ExtractEngine unpacks embedded engine files (if present) or locates an existing engine binary.
func ExtractEngine() (string, error) {
	targetDir, err := utils.GetRuntimeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get runtime dir: %w", err)
	}

	if err := utils.EnsureDir(targetDir); err != nil {
		return "", fmt.Errorf("failed to create runtime dir: %w", err)
	}

	assets := getPlatformFS()
	extractedAny := false

	walkErr := fs.WalkDir(assets, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || path == "." || filepath.Base(path) == ".gitkeep" {
			return nil
		}

		data, err := assets.Open(path)
		if err != nil {
			return err
		}
		defer data.Close()

		destPath := filepath.Join(targetDir, filepath.Base(path))
		out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
		if err != nil {
			return fmt.Errorf("failed to create file %s: %w", destPath, err)
		}
		_, copyErr := io.Copy(out, data)
		closeErr := out.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}

		extractedAny = true
		return nil
	})
	if walkErr != nil {
		return "", fmt.Errorf("extraction failed: %w", walkErr)
	}

	binName := engineBinaryName()
	expectedPath := filepath.Join(targetDir, binName)
	if info, err := os.Stat(expectedPath); err == nil && !info.IsDir() {
		if runtime.GOOS != "windows" {
			_ = os.Chmod(expectedPath, 0755)
		}
		return expectedPath, nil
	}

	// Fallback: check system PATH for bitnet or llama-server
	for _, candidate := range []string{binName, "llama-server"} {
		if found, lookErr := exec.LookPath(candidate); lookErr == nil {
			return found, nil
		}
	}

	if !extractedAny {
		return "", fmt.Errorf("engine binary %s not found in %s or PATH", binName, targetDir)
	}
	return expectedPath, nil
}
