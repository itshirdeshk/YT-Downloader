package tui

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/itshirdeshk/yt-downloder/internal/config"
	"github.com/itshirdeshk/yt-downloder/internal/engine"
)

// Message types
type tickMsg struct{}
type doneMsg struct{ err error }
type progressMsg struct{ line string }

// LogEntry represents a colored log message
type LogEntry struct {
	Text  string
	Level string // info, success, error, warning
}

// Model represents the TUI state
type Model struct {
	spinner        spinner.Model
	logs           []LogEntry
	step           int
	done           bool
	err            error
	ytArgs         []string
	progress       int
	theme          Theme
	config         *config.Config
	viewport       viewport.Model
	confettiFrame  int
	animationFrame int
	width          int
	height         int
	selectedLogo   string // Store logo at initialization to prevent flickering
}

var steps = []string{
	"Preparing download...",
	"Fetching metadata...",
	"Solving YouTube magic...",
	"Downloading media...",
	"Merging streams...",
}

// New creates a new model with configuration
func New(args []string, cfg *config.Config) Model {
	if cfg == nil {
		cfg = config.DefaultConfig()
	}

	s := spinner.New()
	s.Spinner = spinner.Dot

	theme := GetTheme(cfg.Theme)
	s.Style = theme.Spinner

	vp := viewport.New(80, 15)
	vp.Style = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(theme.Secondary.GetForeground())

	// Select logo once at initialization to prevent flickering
	var selectedLogo string
	switch cfg.Logo {
	case "random":
		selectedLogo = RandomLogo()
	case "theme", "":
		selectedLogo = GetLogoByTheme(cfg.Theme)
	default:
		// Specific logo requested (neon, cyber, minimal, retro, block)
		selectedLogo = GetLogoByName(cfg.Logo)
	}

	return Model{
		spinner:      s,
		ytArgs:       args,
		logs:         []LogEntry{},
		theme:        theme,
		config:       cfg,
		viewport:     vp,
		width:        80,
		height:       24,
		selectedLogo: selectedLogo,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		tick(),
		runYTDLPWithProgress(m.ytArgs),
	)
}

func tick() tea.Cmd {
	return tea.Tick(300*time.Millisecond, func(time.Time) tea.Msg {
		return tickMsg{}
	})
}

// runYTDLPWithProgress runs yt-dlp and streams output for progress parsing
func runYTDLPWithProgress(args []string) tea.Cmd {
	return func() tea.Msg {
		// Add progress template to args
		progressArgs := append([]string{"--newline", "--progress"}, args...)

		cmd := exec.Command("yt-dlp", progressArgs...)

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return doneMsg{err}
		}

		if err := cmd.Start(); err != nil {
			return doneMsg{err}
		}

		// Read output line by line
		scanner := bufio.NewScanner(stdout)
		go func() {
			for scanner.Scan() {
				line := scanner.Text()
				// Send progress updates (this would need proper channel handling)
				_ = line
			}
		}()

		err = cmd.Wait()
		return doneMsg{err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.viewport.Width = msg.Width - 4
		m.viewport.Height = msg.Height - 12
		return m, nil

	case tickMsg:
		m.animationFrame++

		// Update confetti animation
		if m.config.ShowConfetti && m.done && m.err == nil {
			m.confettiFrame = (m.confettiFrame + 1) % len(ConfettiFrames)
		}

		// Add log steps
		if m.step < len(steps) && !m.done {
			m.addLog(steps[m.step], "info")
			m.step++
		}

		return m, tick()

	case progressMsg:
		// Parse progress from yt-dlp output
		if percent, ok := engine.ParseProgress(msg.line); ok {
			m.progress = percent
		}

		// Add interesting log messages
		if strings.Contains(msg.line, "Downloading") {
			m.addLog(msg.line, "info")
		} else if strings.Contains(msg.line, "ERROR") {
			m.addLog(msg.line, "error")
		}

		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)

	case doneMsg:
		m.done = true
		m.err = msg.err

		if msg.err != nil {
			m.addLog("Download failed: "+msg.err.Error(), "error")
			if m.config.AnimateSuccess {
				// Show error animation
				for _, line := range AnimateError() {
					m.addLog(line, "error")
				}
			}
		} else {
			m.addLog("Download completed successfully!", "success")
			if m.config.AnimateSuccess {
				// Show success animation
				for _, line := range AnimateSuccess() {
					m.addLog(line, "success")
				}
			}
		}

		return m, nil

	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		// Viewport navigation
		switch msg.String() {
		case "up", "k":
			m.viewport.ScrollUp(1)
		case "down", "j":
			m.viewport.ScrollDown(1)
		case "pgup":
			m.viewport.PageUp()
		case "pgdown":
			m.viewport.PageDown()
		}
	}

	return m, tea.Batch(cmds...)
}

// addLog adds a log entry with color coding
func (m *Model) addLog(text string, level string) {
	entry := LogEntry{Text: text, Level: level}
	m.logs = append(m.logs, entry)

	// Limit log size
	if len(m.logs) > m.config.MaxLogLines {
		m.logs = m.logs[len(m.logs)-m.config.MaxLogLines:]
	}

	// Update viewport content
	m.updateViewportContent()
}

// updateViewportContent updates the viewport with current logs
func (m *Model) updateViewportContent() {
	var content strings.Builder

	for _, entry := range m.logs {
		styledLine := m.styleLogEntry(entry)
		content.WriteString(styledLine + "\n")
	}

	m.viewport.SetContent(content.String())
	m.viewport.GotoBottom()
}

// styleLogEntry styles a log entry based on its level
func (m *Model) styleLogEntry(entry LogEntry) string {
	if !m.config.ColorMessages {
		return entry.Text
	}

	var style lipgloss.Style
	prefix := ""

	switch entry.Level {
	case "success":
		style = m.theme.Success
		prefix = "✓ "
	case "error":
		style = m.theme.Error
		prefix = "✗ "
	case "warning":
		style = m.theme.Warning
		prefix = "⚠ "
	case "info":
		style = m.theme.Info
		prefix = "ℹ "
	default:
		style = m.theme.Secondary
	}

	return style.Render(prefix + entry.Text)
}

func (m Model) View() string {
	var output strings.Builder

	// Logo (use stored logo to prevent flickering)
	styledLogo := m.theme.Primary.Render(m.selectedLogo)
	output.WriteString(styledLogo)
	output.WriteString("\n")

	// Banner
	banner := CreateBanner("YouTube Downloader", 50)
	output.WriteString(m.theme.Secondary.Render(banner))
	output.WriteString("\n\n")

	// Progress bar
	if m.config.ShowProgress && !m.done {
		progressBar := CreateProgressBar(m.progress, 50)
		output.WriteString(m.theme.Progress.Render(progressBar))
		output.WriteString("\n\n")
	}

	// Confetti animation on success
	if m.config.ShowConfetti && m.done && m.err == nil {
		confetti := GetConfettiFrame(m.confettiFrame)
		output.WriteString(m.theme.Success.Render(confetti))
		output.WriteString("\n")
	}

	// Scrollable log viewport
	output.WriteString(m.viewport.View())
	output.WriteString("\n\n")

	// Status line
	if !m.done {
		status := fmt.Sprintf("%s Processing... (step %d/%d)",
			m.spinner.View(), m.step, len(steps))
		output.WriteString(m.theme.Info.Render(status))
	} else {
		if m.err != nil {
			output.WriteString(m.theme.Error.Render("❌ Failed"))
		} else {
			output.WriteString(m.theme.Success.Render("✅ Success"))
		}
	}

	// Help
	output.WriteString("\n\n")
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#666666"))
	if !m.done {
		output.WriteString(helpStyle.Render("↑/↓: scroll | q: quit"))
	} else {
		output.WriteString(helpStyle.Render("Press q to exit"))
	}

	return output.String()
}

// Start starts the TUI with configuration
func Start(args []string) error {
	cfg, _ := config.LoadConfig()
	return StartWithConfig(args, cfg)
}

// StartWithConfig starts the TUI with explicit configuration
func StartWithConfig(args []string, cfg *config.Config) error {
	p := tea.NewProgram(
		New(args, cfg),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)
	_, err := p.Run()
	return err
}
