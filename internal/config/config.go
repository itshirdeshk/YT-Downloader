package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds application configuration
type Config struct {
	Theme          string `json:"theme"`           // neon, cyber, dark
	Logo           string `json:"logo"`            // neon, cyber, minimal, retro, block, random
	ShowProgress   bool   `json:"show_progress"`   // Show real-time progress
	ShowConfetti   bool   `json:"show_confetti"`   // Show confetti on success
	ShowPreview    bool   `json:"show_preview"`    // Show ASCII video preview
	PreviewWidth   int    `json:"preview_width"`   // Width of ASCII preview
	PreviewHeight  int    `json:"preview_height"`  // Height of ASCII preview
	MaxLogLines    int    `json:"max_log_lines"`   // Maximum log lines to display
	AnimateSuccess bool   `json:"animate_success"` // Animate success messages
	ColorMessages  bool   `json:"color_messages"`  // Color-code log messages
	OutputDir      string `json:"output_dir"`      // Default output directory
	DefaultQuality string `json:"default_quality"` // Default video quality
	DefaultBitrate string `json:"default_bitrate"` // Default audio bitrate
	EnableQueue    bool   `json:"enable_queue"`    // Enable download queue
	MaxConcurrent  int    `json:"max_concurrent"`  // Max concurrent downloads
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		Theme:          "neon",
		Logo:           "theme", // Changed from "random" to "theme" to prevent flickering
		ShowProgress:   true,
		ShowConfetti:   true,
		ShowPreview:    true, // Show ASCII video preview
		PreviewWidth:   60,   // Width of preview in characters
		PreviewHeight:  20,   // Height of preview in characters
		MaxLogLines:    40,
		AnimateSuccess: true,
		ColorMessages:  true,
		OutputDir:      "",
		DefaultQuality: "720p",
		DefaultBitrate: "192k",
		EnableQueue:    false,
		MaxConcurrent:  1,
	}
}

// GetConfigPath returns the path to the config file
func GetConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, ".ytdl.json"), nil
}

// LoadConfig loads configuration from file or returns default
func LoadConfig() (*Config, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return DefaultConfig(), nil
	}

	// If config doesn't exist, return default
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return DefaultConfig(), nil
	}

	// Read config file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return DefaultConfig(), nil
	}

	// Parse JSON
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig(), nil
	}

	return &cfg, nil
}

// SaveConfig saves configuration to file
func SaveConfig(cfg *Config) error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	// Write to file
	return os.WriteFile(configPath, data, 0644)
}

// CreateDefaultConfig creates a default config file
func CreateDefaultConfig() error {
	cfg := DefaultConfig()
	return SaveConfig(cfg)
}
