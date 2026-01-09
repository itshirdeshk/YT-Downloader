package tui

import "github.com/charmbracelet/lipgloss"

type Theme struct {
	Name      string
	Primary   lipgloss.Style
	Secondary lipgloss.Style
	Success   lipgloss.Style
	Error     lipgloss.Style
	Warning   lipgloss.Style
	Info      lipgloss.Style
	Spinner   lipgloss.Style
	Progress  lipgloss.Style
}

var NeonTheme = Theme{
	Name:      "neon",
	Primary:   lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Bold(true),
	Secondary: lipgloss.NewStyle().Foreground(lipgloss.Color("#00FFFF")),
	Success:   lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF87")).Bold(true),
	Error:     lipgloss.NewStyle().Foreground(lipgloss.Color("#FF005F")).Bold(true),
	Warning:   lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD700")),
	Info:      lipgloss.NewStyle().Foreground(lipgloss.Color("#00BFFF")),
	Spinner:   lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")),
	Progress:  lipgloss.NewStyle().Foreground(lipgloss.Color("#00FFFF")),
}

var CyberTheme = Theme{
	Name:      "cyber",
	Primary:   lipgloss.NewStyle().Foreground(lipgloss.Color("#FF00FF")).Bold(true),
	Secondary: lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00")),
	Success:   lipgloss.NewStyle().Foreground(lipgloss.Color("#39FF14")).Bold(true),
	Error:     lipgloss.NewStyle().Foreground(lipgloss.Color("#FF006E")).Bold(true),
	Warning:   lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFF00")),
	Info:      lipgloss.NewStyle().Foreground(lipgloss.Color("#00FFFF")),
	Spinner:   lipgloss.NewStyle().Foreground(lipgloss.Color("#FF00FF")),
	Progress:  lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00")),
}

var DarkTheme = Theme{
	Name:      "dark",
	Primary:   lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Bold(true),
	Secondary: lipgloss.NewStyle().Foreground(lipgloss.Color("#888888")),
	Success:   lipgloss.NewStyle().Foreground(lipgloss.Color("#A6E22E")).Bold(true),
	Error:     lipgloss.NewStyle().Foreground(lipgloss.Color("#F92672")).Bold(true),
	Warning:   lipgloss.NewStyle().Foreground(lipgloss.Color("#E6DB74")),
	Info:      lipgloss.NewStyle().Foreground(lipgloss.Color("#66D9EF")),
	Spinner:   lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")),
	Progress:  lipgloss.NewStyle().Foreground(lipgloss.Color("#AE81FF")),
}

// GetTheme returns a theme by name
func GetTheme(name string) Theme {
	switch name {
	case "neon":
		return NeonTheme
	case "cyber":
		return CyberTheme
	case "dark":
		return DarkTheme
	default:
		return NeonTheme
	}
}
