package models

import "time"

// ModelInfo represents a local BitNet model file
type ModelInfo struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Filename    string    `json:"filename"`
	FilePath    string    `json:"filepath"`
	Size        int64     `json:"size"`
	Modified    time.Time `json:"modified"`
	IsDownloads bool      `json:"is_download"`
}
