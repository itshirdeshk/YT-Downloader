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

// Banner creates a styled banner
func CreateBanner(text string, width int) string {
	padding := max((width-len(text))/2, 0)
	return strings.Repeat("─", padding) + " " + text + " " + strings.Repeat("─", padding)
}
