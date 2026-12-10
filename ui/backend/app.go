package backend

import (
	"context"
	"fmt"

	"github.com/mibrahimzia/bitnet-runner/internal/embedder"
	"github.com/mibrahimzia/bitnet-runner/internal/engine"
	"github.com/mibrahimzia/bitnet-runner/internal/models"
	"github.com/mibrahimzia/bitnet-runner/internal/updater"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx          context.Context
	version      string
	modelManager *models.Manager
	executor     *engine.Executor
	engineErr    error
	latestUpdate *updater.UpdateInfo
}

// NewApp creates a new App application struct
func NewApp(version string) *App {
	return &App{
		version:      version,
		modelManager: models.NewManager(),
	}
}

// Startup is called at application startup
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	fmt.Println("App starting up...")

	binPath, err := embedder.ExtractEngine()
	if err != nil {
		a.engineErr = err
		runtime.EventsEmit(ctx, "error", "Failed to load engine: "+err.Error())
		return
	}

	a.executor = engine.NewExecutor(binPath)
}

// Shutdown is called at termination
func (a *App) Shutdown(ctx context.Context) {
	if a.executor != nil {
		_ = a.executor.Shutdown()
	}
}

// -- Exposed Methods (Callable from JS) --

// GetVersion returns the running app version
func (a *App) GetVersion() string {
	return a.version
}

// CheckForUpdates checks GitHub Releases latest endpoint for a newer version
func (a *App) CheckForUpdates() (*updater.UpdateInfo, error) {
	info, err := updater.CheckLatest(a.version)
	if err != nil {
		return nil, err
	}
	a.latestUpdate = info
	return info, nil
}

// ApplyUpdate downloads the latest release, preserves all data in ~/.bitnet-runner, and relaunches
func (a *App) ApplyUpdate() error {
	info := a.latestUpdate
	if info == nil {
		var err error
		info, err = a.CheckForUpdates()
		if err != nil {
			return err
		}
	}
	if !info.UpdateAvailable {
		return fmt.Errorf("already running the latest version (%s)", a.version)
	}

	// Stop any running model server before replacing/relaunching
	if a.executor != nil {
		_ = a.executor.Shutdown()
	}

	err := updater.Apply(info, func(progress updater.UpdateProgress) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "update_progress", progress)
		}
	})
	if err != nil {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "update_error", err.Error())
		}
		return err
	}

	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
	return nil
}

// ListModels returns the available models
func (a *App) ListModels() []models.ModelInfo {
	list, _ := a.modelManager.List()
	return list
}

// ListCatalog returns built-in downloadable models with local install status
func (a *App) ListCatalog() []models.CatalogModel {
	return a.modelManager.ListCatalog()
}

// PullModel downloads a model from the built-in catalog into ~/.bitnet-runner/models/
func (a *App) PullModel(modelID string) string {
	item, ok := a.modelManager.ResolveCatalogModel(modelID)
	if !ok {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "download_error", "Unknown catalog model: "+modelID)
		}
		return "Error: Model not found in catalog"
	}
	return a.DownloadModel(item.DownloadURL, item.Filename)
}

// DownloadModel triggers a download and emits events for progress
func (a *App) DownloadModel(url string, name string) string {
	go func() {
		ch, err := a.modelManager.Download(url, name)
		if err != nil {
			runtime.EventsEmit(a.ctx, "download_error", err.Error())
			return
		}

		for status := range ch {
			if status.Error != "" {
				runtime.EventsEmit(a.ctx, "download_error", status.Error)
				continue
			}
			runtime.EventsEmit(a.ctx, "download_progress", status)
			if status.IsCompleted {
				runtime.EventsEmit(a.ctx, "models_updated", status.ModelName)
			}
		}
	}()
	return "Download started"
}

// LoadModelOnly starts the engine without chatting
func (a *App) LoadModelOnly(modelFile string) string {
	if a.executor == nil {
		msg := "Inference engine is not available"
		if a.engineErr != nil {
			msg = a.engineErr.Error()
		}
		runtime.EventsEmit(a.ctx, "model_load_error", msg)
		return "Error: " + msg
	}

	list, _ := a.modelManager.List()
	var fullPath string
	for _, m := range list {
		if m.ID == modelFile {
			fullPath = m.FilePath
			break
		}
	}
	if fullPath == "" {
		runtime.EventsEmit(a.ctx, "model_load_error", "Model not found")
		return "Error: Model not found"
	}

	go func() {
		err := a.executor.LoadModel(fullPath)
		if err != nil {
			runtime.EventsEmit(a.ctx, "model_load_error", err.Error())
		} else {
			runtime.EventsEmit(a.ctx, "model_loaded", modelFile)
		}
	}()

	return "Loading started..."
}

// StartChat starts the inference and emits tokens via events
func (a *App) StartChat(prompt string, modelFile string, temp float64, system string, topP float64, topK int, maxTokens int) string {
	if a.executor == nil {
		msg := "Inference engine is not available"
		if a.engineErr != nil {
			msg = a.engineErr.Error()
		}
		runtime.EventsEmit(a.ctx, "chat_error", msg)
		return "Error: " + msg
	}

	list, _ := a.modelManager.List()
	var fullPath string
	for _, m := range list {
		if m.ID == modelFile {
			fullPath = m.FilePath
			break
		}
	}

	if fullPath == "" {
		runtime.EventsEmit(a.ctx, "chat_error", "Model not found")
		return "Error: Model not found"
	}

	cfg := engine.InferenceConfig{
		ModelPath:     fullPath,
		Prompt:        prompt,
		SystemPrompt:  system,
		Temperature:   temp,
		TopP:          topP,
		TopK:          topK,
		MaxTokens:     maxTokens,
		RepeatPenalty: 1.1,
		Threads:       4,
	}

	go func() {
		stream, err := a.executor.StartInference(cfg)
		if err != nil {
			runtime.EventsEmit(a.ctx, "chat_error", err.Error())
			return
		}

		for token := range stream {
			runtime.EventsEmit(a.ctx, "chat_token", token)
		}

		runtime.EventsEmit(a.ctx, "chat_done", true)
	}()

	return "Inference started"
}

// StopChat kills the current generation request
func (a *App) StopChat() {
	if a.executor != nil {
		_ = a.executor.Stop()
	}
}
