package engine

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type ServerRequest struct {
	Prompt        string  `json:"prompt"`
	NPredict      int     `json:"n_predict"`
	Temperature   float64 `json:"temperature"`
	TopP          float64 `json:"top_p"`
	TopK          int     `json:"top_k"`
	RepeatPenalty float64 `json:"repeat_penalty"`
	Stream        bool    `json:"stream"`
}

type ServerResponse struct {
	Content string `json:"content"`
	Stop    bool   `json:"stop"`
}

type Executor struct {
	binPath     string
	cmd         *exec.Cmd
	mu          sync.Mutex
	running     bool
	activeModel string
	serverPort  string

	cancelRequest context.CancelFunc
}

func NewExecutor(binaryPath string) *Executor {
	return &Executor{
		binPath:    binaryPath,
		serverPort: "8080",
	}
}

// LoadModel starts the server without running inference
func (e *Executor) LoadModel(modelPath string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.binPath == "" {
		return fmt.Errorf("engine binary path is not configured")
	}

	if e.running && e.activeModel == modelPath {
		return nil // Already loaded
	}

	return e.restartServerLocked(modelPath)
}

func (e *Executor) StartInference(config InferenceConfig) (<-chan string, error) {
	e.mu.Lock()
	if e.binPath == "" {
		e.mu.Unlock()
		return nil, fmt.Errorf("engine binary path is not configured")
	}

	if !e.running || e.activeModel != config.ModelPath {
		if err := e.restartServerLocked(config.ModelPath); err != nil {
			e.mu.Unlock()
			return nil, err
		}
	}

	if e.cancelRequest != nil {
		e.cancelRequest()
	}

	ctx, cancel := context.WithCancel(context.Background())
	e.cancelRequest = cancel
	serverPort := e.serverPort
	e.mu.Unlock()

	repeatPenalty := config.RepeatPenalty
	if repeatPenalty <= 0 {
		repeatPenalty = 1.1
	}

	fullPrompt := fmt.Sprintf("System: %sUser: %s<|eot_id|>Assistant:", config.SystemPrompt, config.Prompt)

	reqBody := ServerRequest{
		Prompt:        fullPrompt,
		NPredict:      config.MaxTokens,
		Temperature:   config.Temperature,
		TopP:          config.TopP,
		TopK:          config.TopK,
		RepeatPenalty: repeatPenalty,
		Stream:        true,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		cancel()
		return nil, err
	}

	url := fmt.Sprintf("http://127.0.0.1:%s/completion", serverPort)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		cancel()
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("connection failed: %w", err)
	}

	outputChan := make(chan string)

	go func() {
		defer close(outputChan)
		defer resp.Body.Close()
		defer cancel()

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data: ") {
				jsonStr := strings.TrimPrefix(line, "data: ")
				if strings.Contains(jsonStr, "[DONE]") {
					return
				}
				var data ServerResponse
				if err := json.Unmarshal([]byte(jsonStr), &data); err == nil {
					outputChan <- data.Content
					if data.Stop {
						return
					}
				}
			}
		}
	}()

	return outputChan, nil
}

// Stop cancels the current generation but keeps the server running
func (e *Executor) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.cancelRequest != nil {
		e.cancelRequest()
		e.cancelRequest = nil
	}
	return nil
}

// Shutdown kills the server process when closing the app
func (e *Executor) Shutdown() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.cancelRequest != nil {
		e.cancelRequest()
		e.cancelRequest = nil
	}

	if e.cmd != nil && e.cmd.Process != nil {
		e.running = false
		return e.cmd.Process.Kill()
	}
	return nil
}

func (e *Executor) restartServerLocked(modelPath string) error {
	if e.cmd != nil && e.cmd.Process != nil {
		_ = e.cmd.Process.Kill()
		_ = e.cmd.Wait()
	}

	args := []string{
		"-m", modelPath,
		"--port", e.serverPort,
		"-c", "2048",
		"--host", "127.0.0.1",
	}

	cmd := exec.Command(e.binPath, args...)
	configureHiddenProcess(cmd)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	e.cmd = cmd
	e.running = true
	e.activeModel = modelPath

	healthClient := &http.Client{Timeout: 1 * time.Second}
	healthURL := fmt.Sprintf("http://127.0.0.1:%s/health", e.serverPort)

	for i := 0; i < 30; i++ {
		time.Sleep(500 * time.Millisecond)
		resp, err := healthClient.Get(healthURL)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
	}

	return fmt.Errorf("timed out waiting for model server health on port %s", e.serverPort)
}
