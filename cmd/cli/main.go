package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/mibrahimzia/bitnet-runner/internal/embedder"
	"github.com/mibrahimzia/bitnet-runner/internal/engine"
	"github.com/mibrahimzia/bitnet-runner/internal/models"
	"github.com/mibrahimzia/bitnet-runner/internal/server"
	"github.com/spf13/cobra"
)

var (
	hostFlag string
	portFlag string
)

var (
	tempFlag   float64
	promptFlag string
)

var rootCmd = &cobra.Command{
	Use:   "bitnet",
	Short: "BitNet Inference Runner",
	Long:  `A local runner for BitNet b1.58 large language models.`,
}

func main() {
	rootCmd.PersistentFlags().StringVar(&hostFlag, "host", "localhost", "Server host")
	rootCmd.PersistentFlags().StringVar(&portFlag, "port", "8080", "Server port")

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(lsCmd)
	rootCmd.AddCommand(pullCmd)
	rootCmd.AddCommand(runCmd)

	runCmd.Flags().Float64Var(&tempFlag, "temp", 0.8, "Temperature")
	runCmd.Flags().StringVarP(&promptFlag, "prompt", "p", "", "Prompt text")
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the API server",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Initializing BitNet Engine...\n")

		srv, err := server.NewServer(portFlag)
		if err != nil {
			fmt.Printf("Error initializing server: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Server listening on http://%s:%s\n", hostFlag, portFlag)
		if err := srv.Start(); err != nil {
			fmt.Printf("Server crashed: %v\n", err)
			os.Exit(1)
		}
	},
}

var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List installed models",
	Run: func(cmd *cobra.Command, args []string) {
		mgr := models.NewManager()
		list, err := mgr.List()
		if err != nil {
			fmt.Printf("Error listing models: %v\n", err)
			os.Exit(1)
		}

		if len(list) == 0 {
			fmt.Println("No models found in ~/.bitnet-runner/models/")
			return
		}

		fmt.Printf("%-25s %-15s %s\n", "MODEL ID", "SIZE", "PATH")
		fmt.Println("------------------------------------------------------------")
		for _, m := range list {
			sizeMB := m.Size / 1024 / 1024
			fmt.Printf("%-25s %d MB        %s\n", m.ID, sizeMB, m.FilePath)
		}
	},
}

var pullCmd = &cobra.Command{
	Use:   "pull [model-id]",
	Short: "Pull a model from the built-in catalog into ~/.bitnet-runner/models/",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		target := ""
		if len(args) > 0 {
			target = args[0]
		}
		mgr := models.NewManager()
		item, ok := mgr.ResolveCatalogModel(target)
		if !ok {
			fmt.Printf("Model '%s' not found in catalog.\n", target)
			os.Exit(1)
		}

		fmt.Printf("Pulling %s (%s)...\n", item.ID, item.DownloadURL)
		ch, err := mgr.Download(item.DownloadURL, item.Filename)
		if err != nil {
			fmt.Printf("Error starting download: %v\n", err)
			os.Exit(1)
		}

		lastPct := -1
		for status := range ch {
			if status.Error != "" {
				fmt.Printf("\nDownload failed: %s\n", status.Error)
				os.Exit(1)
			}
			pct := int(status.Progress)
			if pct != lastPct && (pct%5 == 0 || status.IsCompleted) {
				fmt.Printf("\rProgress: %d%%", pct)
				lastPct = pct
			}
		}
		fmt.Printf("\nSaved to ~/.bitnet-runner/models/%s\n", item.Filename)
	},
}

var runCmd = &cobra.Command{
	Use:   "run [model_filename]",
	Short: "Run a model inference",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		modelFile := args[0]

		binPath, err := embedder.ExtractEngine()
		if err != nil {
			fmt.Printf("Failed to extract engine: %v\n", err)
			os.Exit(1)
		}

		mgr := models.NewManager()
		list, _ := mgr.List()
		var fullPath string

		for _, m := range list {
			if m.ID == modelFile || m.Filename == modelFile {
				fullPath = m.FilePath
				break
			}
		}

		if fullPath == "" {
			if _, err := os.Stat(modelFile); err == nil {
				fullPath = modelFile
			} else {
				fmt.Printf("Model '%s' not found.\n", modelFile)
				os.Exit(1)
			}
		}

		prompt := promptFlag
		if prompt == "" {
			fmt.Print("Enter prompt: ")
			reader := bufio.NewReader(os.Stdin)
			line, _ := reader.ReadString('\n')
			prompt = strings.TrimSpace(line)
		}

		cfg := engine.InferenceConfig{
			ModelPath:     fullPath,
			Prompt:        prompt,
			Temperature:   tempFlag,
			TopP:          0.9,
			TopK:          40,
			RepeatPenalty: 1.1,
			MaxTokens:     512,
			Threads:       4,
		}

		fmt.Printf("Loading %s...\n", modelFile)

		exec := engine.NewExecutor(binPath)
		defer exec.Shutdown()

		stream, err := exec.StartInference(cfg)
		if err != nil {
			fmt.Printf("Error starting inference: %v\n", err)
			os.Exit(1)
		}

		fmt.Print("\nBitNet: ")
		for token := range stream {
			fmt.Print(token)
		}
		fmt.Print("\n\n")
	},
}
