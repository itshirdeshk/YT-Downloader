package tui

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// Confetti frames for animation
var ConfettiFrames = []string{
	"    ✨        🎉    ",
	"  🎉    ✨      🎊  ",
	"    🎊  🎉    ✨    ",
	"  ✨      🎊    🎉  ",
	"🎉    ✨    🎊      ",
}

var SparkleFrames = []string{
	"✦",
	"✧",
	"★",
	"✧",
}

var LoadingFrames = []string{
	"⠋",
	"⠙",
	"⠹",
	"⠸",
	"⠼",
	"⠴",
	"⠦",
	"⠧",
	"⠇",
	"⠏",
}

// GetConfettiFrame returns a confetti frame for animation
func GetConfettiFrame(frame int) string {
	return ConfettiFrames[frame%len(ConfettiFrames)]
}

// AnimateSuccess creates a success animation sequence
func AnimateSuccess() []string {
	return []string{
		"   ━━━━━━━━━━━━━━━━   ",
		"  ✓ ━━━━━━━━━━━━━━━  ",
		" ✓✓ ━━━━━━━━━━━━━━━ ",
		"✓✓✓ ━━━━━━━━━━━━━━━✓",
		"🎉 SUCCESS! 🎉",
	}
}

// AnimateError creates an error animation sequence
func AnimateError() []string {
	return []string{
		"   ━━━━━━━━━━━━━━━━   ",
		"  ✗ ━━━━━━━━━━━━━━━  ",
		" ✗✗ ━━━━━━━━━━━━━━━ ",
		"✗✗✗ ━━━━━━━━━━━━━━━✗",
		"❌ ERROR! ❌",
	}
}

// CreateProgressBar creates a styled progress bar
func CreateProgressBar(percent int, width int) string {
	if width < 10 {
		width = 10
	}

	filledWidth := min(int(float64(width)*float64(percent)/100.0), width)

	filled := strings.Repeat("█", filledWidth)
	empty := strings.Repeat("░", width-filledWidth)

	return fmt.Sprintf("[%s%s] %d%%", filled, empty, percent)
}

// AnimatedText creates animated text effect
func AnimatedText(text string, frame int) string {
	colors := []string{"#FF00FF", "#00FFFF", "#00FF00", "#FFFF00", "#FF0000"}
	colorIdx := frame % len(colors)
	_ = colors[colorIdx] // For future use with lipgloss
	return text
}

// GetRandomEmoji returns a random emoji for celebrations
func GetRandomEmoji() string {
	emojis := []string{"🎉", "✨", "🎊", "🌟", "⭐", "💫", "🎆", "🎇"}
	rand.NewSource(time.Now().UnixNano())
	return emojis[rand.Intn(len(emojis))]
}
