package models

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/mibrahimzia/bitnet-runner/internal/utils"
)

type WriteCounter struct {
	Total      int64
	Downloaded int64
	OnProgress func(int64, int64)
}

func (wc *WriteCounter) Write(p []byte) (int, error) {
	n := len(p)
	wc.Downloaded += int64(n)
	if wc.OnProgress != nil {
		wc.OnProgress(wc.Downloaded, wc.Total)
	}
	return n, nil
}

type DownloadStatus struct {
	ModelName   string  `json:"model_name"`
	TotalBytes  int64   `json:"total_bytes"`
	Downloaded  int64   `json:"downloaded"`
	Progress    float64 `json:"progress"`
	IsCompleted bool    `json:"is_completed"`
	Error       string  `json:"error,omitempty"`
}

// DownloadModel fetches a GGUF file into ~/.bitnet-runner/models/
func DownloadModel(url string, filename string, progressChan chan<- DownloadStatus) (string, error) {
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return "", fmt.Errorf("invalid model download URL scheme")
	}

	safeName := filepath.Base(filename)
	if safeName == "." || safeName == ".." || safeName == "" {
		return "", fmt.Errorf("invalid model filename")
	}

	appDir, err := utils.GetAppDataDir()
	if err != nil {
		return "", fmt.Errorf("failed to locate app data dir: %w", err)
	}

	modelsDir := filepath.Join(appDir, "models")
	if err := os.MkdirAll(modelsDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create models directory: %w", err)
	}

	destPath := filepath.Join(modelsDir, safeName)
	tempPath := destPath + ".tmp"

	out, err := os.Create(tempPath)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file: %w", err)
	}

	resp, err := http.Get(url)
	if err != nil {
		out.Close()
		_ = os.Remove(tempPath)
		return "", fmt.Errorf("failed to get URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		out.Close()
		_ = os.Remove(tempPath)
		return "", fmt.Errorf("bad status: %s", resp.Status)
	}

	counter := &WriteCounter{
		Total: resp.ContentLength,
		OnProgress: func(current, total int64) {
			var progress float64
			if total > 0 {
				progress = float64(current) / float64(total) * 100
			}
			status := DownloadStatus{
				ModelName:   safeName,
				TotalBytes:  total,
				Downloaded:  current,
				Progress:    progress,
				IsCompleted: false,
			}

			select {
			case progressChan <- status:
			default:
			}
		},
	}

	if _, err = io.Copy(out, io.TeeReader(resp.Body, counter)); err != nil {
		out.Close()
		_ = os.Remove(tempPath)
		return "", fmt.Errorf("failed to download file: %w", err)
	}

	// Close before rename so Windows file handles are released
	if err := out.Close(); err != nil {
		_ = os.Remove(tempPath)
		return "", fmt.Errorf("failed to flush model file: %w", err)
	}

	if err := os.Rename(tempPath, destPath); err != nil {
		_ = os.Remove(tempPath)
		return "", fmt.Errorf("failed to rename temporary file: %w", err)
	}

	finalStatus := DownloadStatus{
		ModelName:   safeName,
		TotalBytes:  counter.Total,
		Downloaded:  counter.Downloaded,
		Progress:    100,
		IsCompleted: true,
	}

	progressChan <- finalStatus

	return destPath, nil
}
