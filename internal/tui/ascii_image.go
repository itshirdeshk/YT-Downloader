package tui

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"os/exec"
	"strings"

	"github.com/qeesung/image2ascii/convert"
)

// GetVideoThumbnail fetches thumbnail URL from yt-dlp
func GetVideoThumbnail(url string) (string, error) {
	cmd := exec.Command("yt-dlp", "--get-thumbnail", "--no-warnings", url)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	thumbnailURL := strings.TrimSpace(string(output))
	return thumbnailURL, nil
}

// FetchVideoPreview fetches and converts video thumbnail to ASCII using image2ascii
func FetchVideoPreview(url string, width, height int) (string, error) {
	// Get thumbnail URL
	thumbnailURL, err := GetVideoThumbnail(url)
	if err != nil {
		return "", err
	}

	// Download thumbnail
	resp, err := http.Get(thumbnailURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Decode image
	img, _, err := image.Decode(resp.Body)
	if err != nil {
		return "", err
	}

	// Create converter with options for better quality
	convertOptions := convert.DefaultOptions
	convertOptions.FixedWidth = width
	convertOptions.FixedHeight = height
	convertOptions.Colored = false // Disable colored output to avoid ANSI codes
	convertOptions.FitScreen = false
	convertOptions.StretchedScreen = false
	convertOptions.Reversed = false

	// Use a more detailed character set for better quality
	convertOptions.Ratio = 1.0

	converter := convert.NewImageConverter()
	ascii := converter.Image2ASCIIString(img, &convertOptions)

	return ascii, nil
}

// CreateASCIIBorder creates a border around ASCII art
func CreateASCIIBorder(content string, width int) string {
	var result strings.Builder

	// Top border
	result.WriteString("╔")
	result.WriteString(strings.Repeat("═", width))
	result.WriteString("╗\n")

	// Content with side borders
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	for _, line := range lines {
		result.WriteString("║")
		// Pad or trim line to exact width
		if len(line) < width {
			result.WriteString(line)
			result.WriteString(strings.Repeat(" ", width-len(line)))
		} else if len(line) > width {
			result.WriteString(line[:width])
		} else {
			result.WriteString(line)
		}
		result.WriteString("║\n")
	}

	// Bottom border
	result.WriteString("╚")
	result.WriteString(strings.Repeat("═", width))
	result.WriteString("╝")

	return result.String()
}
