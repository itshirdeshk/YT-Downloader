package tui

import (
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"os/exec"
	"strings"
)

// ASCII character ramp from darkest to brightest
var asciiChars = []rune{' ', '.', ':', '-', '=', '+', '*', '#', '%', '@'}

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

// DownloadImage downloads an image from URL
func DownloadImage(url string) (image.Image, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	img, _, err := image.Decode(resp.Body)
	return img, err
}

// ImageToASCII converts an image to ASCII art
func ImageToASCII(img image.Image, width, height int) string {
	bounds := img.Bounds()
	imgWidth := bounds.Dx()
	imgHeight := bounds.Dy()

	// Calculate scaling factors
	scaleX := float64(imgWidth) / float64(width)
	scaleY := float64(imgHeight) / float64(height)

	// Adjust for character aspect ratio (characters are taller than wide)
	scaleY *= 0.5

	var ascii strings.Builder

	for y := 0; y < height; y++ {
		for x := range width {
			// Map ASCII coordinates to image coordinates
			imgX := int(float64(x) * scaleX)
			imgY := int(float64(y) * scaleY)

			// Ensure we're within bounds
			if imgX >= imgWidth {
				imgX = imgWidth - 1
			}
			if imgY >= imgHeight {
				imgY = imgHeight - 1
			}

			// Get pixel color
			c := img.At(imgX, imgY)
			gray := colorToGrayscale(c)

			// Map grayscale to ASCII character
			char := grayscaleToASCII(gray)
			ascii.WriteRune(char)
		}
		ascii.WriteRune('\n')
	}

	return ascii.String()
}

// colorToGrayscale converts a color to grayscale value (0-255)
func colorToGrayscale(c color.Color) uint8 {
	r, g, b, _ := c.RGBA()
	// Convert to 8-bit and apply luminosity formula
	gray := 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)
	return uint8(gray / 256)
}

// grayscaleToASCII maps a grayscale value to an ASCII character
func grayscaleToASCII(gray uint8) rune {
	// Map 0-255 to index in asciiChars
	index := int(math.Floor(float64(gray) / 255.0 * float64(len(asciiChars)-1)))
	if index >= len(asciiChars) {
		index = len(asciiChars) - 1
	}
	return asciiChars[index]
}

// FetchVideoPreview fetches and converts video thumbnail to ASCII
func FetchVideoPreview(url string, width, height int) (string, error) {
	// Get thumbnail URL
	thumbnailURL, err := GetVideoThumbnail(url)
	if err != nil {
		return "", err
	}

	// Download thumbnail
	img, err := DownloadImage(thumbnailURL)
	if err != nil {
		return "", err
	}

	// Convert to ASCII
	ascii := ImageToASCII(img, width, height)
	return ascii, nil
}

// FetchVideoPreviewFromReader converts an image reader to ASCII
func FetchVideoPreviewFromReader(reader io.Reader, width, height int) (string, error) {
	img, _, err := image.Decode(reader)
	if err != nil {
		return "", err
	}

	ascii := ImageToASCII(img, width, height)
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
