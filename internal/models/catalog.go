package models

import (
	"os"
	"path/filepath"

	"github.com/mibrahimzia/bitnet-runner/internal/utils"
)

// CatalogModel describes a pullable model from the built-in catalog
type CatalogModel struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Filename    string `json:"filename"`
	RepoURL     string `json:"repo_url"`
	DownloadURL string `json:"download_url"`
	IsDefault   bool   `json:"is_default"`
	Installed   bool   `json:"installed"`
}

var defaultCatalog = []CatalogModel{
	{
		ID:          "microsoft/bitnet-b1.58-2B-4T-gguf",
		Name:        "BitNet b1.58 2B 4T",
		Filename:    "bitnet-b1.58-2B-4T.gguf",
		RepoURL:     "https://huggingface.co/microsoft/bitnet-b1.58-2B-4T-gguf",
		DownloadURL: "https://huggingface.co/microsoft/bitnet-b1.58-2B-4T-gguf/resolve/main/ggml-model-i2_s.gguf?download=true",
		IsDefault:   true,
	},
}

// ListCatalog returns available catalog models annotated with local installation status
func (m *Manager) ListCatalog() []CatalogModel {
	appDir, err := utils.GetAppDataDir()
	modelsDir := ""
	if err == nil {
		modelsDir = filepath.Join(appDir, "models")
	}

	result := make([]CatalogModel, len(defaultCatalog))
	for i, item := range defaultCatalog {
		if modelsDir != "" {
			if info, statErr := os.Stat(filepath.Join(modelsDir, item.Filename)); statErr == nil && !info.IsDir() {
				item.Installed = true
			}
		}
		result[i] = item
	}
	return result
}

// ResolveCatalogModel finds a catalog entry by ID or filename (defaults to the default model if empty)
func (m *Manager) ResolveCatalogModel(id string) (CatalogModel, bool) {
	if id == "" {
		for _, item := range defaultCatalog {
			if item.IsDefault {
				return item, true
			}
		}
	}
	for _, item := range defaultCatalog {
		if item.ID == id || item.Filename == id || item.RepoURL == id {
			return item, true
		}
	}
	return CatalogModel{}, false
}
