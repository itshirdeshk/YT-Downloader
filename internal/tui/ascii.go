package tui

import (
	"math/rand"
	"strings"
)

// ASCII Art Logos
var NeonLogo = `
██╗   ██╗████████╗██████╗ ██╗     
╚██╗ ██╔╝╚══██╔══╝██╔══██╗██║     
 ╚████╔╝    ██║   ██║  ██║██║     
  ╚██╔╝     ██║   ██║  ██║██║     
   ██║      ██║   ██████╔╝███████╗
   ╚═╝      ╚═╝   ╚═════╝ ╚══════╝`

var CyberLogo = `
▓██   ██▓▄▄▄█████▓▓█████▄  ██▓    
 ▒██  ██▒▓  ██▒ ▓▒▒██▀ ██▌▓██▒    
  ▒██ ██░▒ ▓██░ ▒░░██   █▌▒██░    
  ░ ▐██▓░░ ▓██▓ ░ ░▓█▄   ▌▒██░    
  ░ ██▒▓░  ▒██▒ ░ ░▒████▓ ░██████▒
   ██▒▒▒   ▒ ░░    ▒▒▓  ▒ ░ ▒░▓  ░
 ▓██ ░▒░     ░     ░ ▒  ▒ ░ ░ ▒  ░
 ▒ ▒ ░░    ░       ░ ░  ░   ░ ░   
 ░ ░                 ░        ░  ░
 ░ ░               ░               `

var MinimalLogo = `
╔╗ ╦╔╦╗╔╦╗  ╔╦╗╔═╗╦ ╦╔╗╔
╚╗ ║ ║ ║║║   ║║║ ║║║║║║║
╚╝ ╩ ╩ ╩ ╩  ═╩╝╚═╝╚╩╝╝╚╝`

var RetroLogo = `
█▄█ ▀█▀ █▀▄ █   
 ▀   █  █▄▀ █▄▄`

var BlockLogo = `
██╗   ██╗████████╗
╚██╗ ██╔╝╚══██╔══╝
 ╚████╔╝    ██║   
  ╚██╔╝     ██║   
   ██║      ██║   
   ╚═╝      ╚═╝   `

var Logos = []string{NeonLogo, CyberLogo, MinimalLogo, RetroLogo, BlockLogo}

func RandomLogo() string {
	return Logos[rand.Intn(len(Logos))]
}

func GetLogoByTheme(themeName string) string {
	switch themeName {
	case "neon":
		return NeonLogo
	case "cyber":
		return CyberLogo
	case "dark":
		return BlockLogo
	default:
		return NeonLogo
	}
}

// GetLogoByName returns a specific logo by name
func GetLogoByName(logoName string) string {
	switch logoName {
	case "neon":
		return NeonLogo
	case "cyber":
		return CyberLogo
	case "minimal":
		return MinimalLogo
	case "retro":
		return RetroLogo
	case "block":
		return BlockLogo
	default:
		return NeonLogo
	}
}

// GetMaxLineWidth returns the maximum width of any line in the ASCII art
func GetMaxLineWidth(art string) int {
	lines := strings.Split(art, "\n")
	maxWidth := 0
	for _, line := range lines {
		width := len([]rune(line))
		if width > maxWidth {
			maxWidth = width
		}
	}
	return maxWidth
}

// TruncateASCII truncates each line of ASCII art to fit within maxWidth
func TruncateASCII(art string, maxWidth int) string {
	if maxWidth <= 0 {
		return art
	}

	lines := strings.Split(art, "\n")
	for i, line := range lines {
		runes := []rune(line)
		if len(runes) > maxWidth {
			lines[i] = string(runes[:maxWidth])
		}
	}
	return strings.Join(lines, "\n")
}

// GetCompactLogo returns the smallest logo
func GetCompactLogo() string {
	return RetroLogo
}

// Banner creates a styled banner
func CreateBanner(text string, width int) string {
	padding := max((width-len(text))/2, 0)
	return strings.Repeat("─", padding) + " " + text + " " + strings.Repeat("─", padding)
}
