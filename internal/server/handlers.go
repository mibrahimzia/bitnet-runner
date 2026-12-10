package server

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/mibrahimzia/bitnet-runner/internal/engine"
	"github.com/mibrahimzia/bitnet-runner/pkg/api"
)

// HandleListModels returns all available local models
func (s *Server) HandleListModels(c *gin.Context) {
	list, err := s.modelManager.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// HandlePullModel triggers a background download
func (s *Server) HandlePullModel(c *gin.Context) {
	var req api.ModelDownloadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, api.ErrorResponse{Error: "Invalid JSON"})
		return
	}

	_, err := s.modelManager.Download(req.Url, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"status": "download_started", "model": req.Name})
}

// HandleChatStream manages the WebSocket connection and Engine execution
func (s *Server) HandleChatStream(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	var req api.ChatRequest
	if err := conn.ReadJSON(&req); err != nil {
		_ = conn.WriteJSON(api.ErrorResponse{Error: "Invalid request payload"})
		return
	}

	// Resolve model ID/filename to local filepath
	modelPath := ""
	list, _ := s.modelManager.List()
	for _, m := range list {
		if m.ID == req.Model || m.Filename == req.Model {
			modelPath = m.FilePath
			break
		}
	}
	if modelPath == "" {
		if info, statErr := os.Stat(req.Model); statErr == nil && !info.IsDir() {
			modelPath = req.Model
		}
	}
	if modelPath == "" {
		_ = conn.WriteJSON(api.ErrorResponse{Error: "Model not found"})
		return
	}

	binPath, err := s.getBinaryPath()
	if err != nil {
		_ = conn.WriteJSON(api.ErrorResponse{Error: err.Error()})
		return
	}

	cfg := engine.InferenceConfig{
		ModelPath:     modelPath,
		Prompt:        req.Prompt,
		SystemPrompt:  req.System,
		Temperature:   req.Temperature,
		TopP:          req.TopP,
		TopK:          req.TopK,
		MaxTokens:     req.MaxTokens,
		RepeatPenalty: 1.1,
		Threads:       4,
	}

	exec := engine.NewExecutor(binPath)
	stream, err := exec.StartInference(cfg)
	if err != nil {
		_ = conn.WriteJSON(api.ErrorResponse{Error: err.Error()})
		return
	}

	for token := range stream {
		resp := api.ChatResponse{
			Content: token,
			Done:    false,
		}
		if err := conn.WriteJSON(resp); err != nil {
			_ = exec.Stop()
			return
		}
	}

	_ = conn.WriteJSON(api.ChatResponse{Done: true})
}
