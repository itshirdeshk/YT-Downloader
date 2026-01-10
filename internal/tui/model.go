package tui

import (
	"fmt"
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
type outputMsg struct{ line string }
type previewMsg struct{ preview string }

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
	videoURL       string // Store video URL for preview fetching
	progress       int
	theme          Theme
	config         *config.Config
	viewport       viewport.Model
	confettiFrame  int
	animationFrame int
	width          int
	height         int
	selectedLogo   string            // Store logo at initialization to prevent flickering
	eventChan      chan engine.Event // Channel for receiving download events
	asciiPreview   string            // ASCII art preview of video thumbnail
	previewLoaded  bool              // Whether preview has been loaded
	downloadedFile string            // Path to downloaded file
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

	// For narrow terminals, use compact logo
	logoWidth := GetMaxLineWidth(selectedLogo)
	if logoWidth > 70 {
		selectedLogo = GetCompactLogo()
	}

	// Extract video URL from args
	videoURL := ""
	for _, arg := range args {
		if strings.Contains(arg, "youtube.com") || strings.Contains(arg, "youtu.be") {
			videoURL = arg
			break
		}
	}

	return Model{
		spinner:       s,
		ytArgs:        args,
		videoURL:      videoURL,
		logs:          []LogEntry{},
		theme:         theme,
		config:        cfg,
		viewport:      vp,
		width:         80,
		height:        24,
		selectedLogo:  selectedLogo,
		eventChan:     make(chan engine.Event, 100),
		asciiPreview:  "",
		previewLoaded: false,
	}
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{
		m.spinner.Tick,
		tick(),
		m.startDownload(),
	}

	// Load ASCII preview if enabled and we have a video URL
	if m.config.ShowPreview && m.videoURL != "" {
		cmds = append(cmds, m.loadPreview())
	}

	return tea.Batch(cmds...)
}

func tick() tea.Cmd {
	return tea.Tick(300*time.Millisecond, func(time.Time) tea.Msg {
		return tickMsg{}
	})
}

// startDownload initiates the download process
func (m Model) startDownload() tea.Cmd {
	return func() tea.Msg {
		// Add progress flags for better output
		progressArgs := append([]string{"--newline", "--no-colors"}, m.ytArgs...)

		// Start engine in background
		go engine.Run(progressArgs, m.eventChan)

		// Return command to listen for events
		return m.waitForEvent()()
	}
}

// waitForEvent waits for the next event from yt-dlp
func (m Model) waitForEvent() tea.Cmd {
	return func() tea.Msg {
		event, ok := <-m.eventChan
		if !ok {
			return doneMsg{nil}
		}

		if event.Done {
			return doneMsg{event.Err}
		}

		return outputMsg{line: event.Line}
	}
}

// loadPreview loads the ASCII preview of the video thumbnail
func (m Model) loadPreview() tea.Cmd {
	return func() tea.Msg {
		if m.videoURL == "" {
			return previewMsg{preview: ""}
		}

		// Adjust preview dimensions for narrow terminals
		previewWidth := m.config.PreviewWidth
		previewHeight := m.config.PreviewHeight
		if m.width > 0 && m.width < 100 {
			previewWidth = m.width - 10
			if previewWidth < 30 {
				previewWidth = 30
			}
			previewHeight = (previewHeight * previewWidth) / m.config.PreviewWidth
		}

		// Fetch and convert thumbnail to ASCII
		preview, err := FetchVideoPreview(
			m.videoURL,
			previewWidth,
			previewHeight,
		)

		if err != nil {
			// Return empty preview on error
			return previewMsg{preview: ""}
		}

		// Add border to preview
		bordered := CreateASCIIBorder(preview, previewWidth)
		return previewMsg{preview: bordered}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.viewport.Width = msg.Width - 4
		// Increase viewport height to show more content
		m.viewport.Height = msg.Height - 18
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

	case outputMsg:
		// Parse progress from yt-dlp output
		if percent, ok := engine.ParseProgress(msg.line); ok {
			m.progress = percent
		}

		// Capture downloaded file path - try multiple patterns
		if strings.Contains(msg.line, "has already been downloaded") {
			// Pattern: [download] <file> has already been downloaded
			parts := strings.Split(msg.line, " has already been downloaded")
			if len(parts) > 0 {
				// Remove [download] prefix
				filePath := strings.TrimPrefix(parts[0], "[download]")
				filePath = strings.TrimSpace(filePath)
				if filePath != "" {
					m.downloadedFile = filePath
				}
			}
		} else if strings.Contains(msg.line, "[download] Destination:") {
			// Pattern: [download] Destination: <file>
			m.downloadedFile = strings.TrimPrefix(msg.line, "[download] Destination:")
			m.downloadedFile = strings.TrimSpace(m.downloadedFile)
		} else if strings.Contains(msg.line, "Merging formats into") {
			// Pattern: [Merger] Merging formats into "<file>"
			parts := strings.Split(msg.line, "\"")
			if len(parts) >= 2 {
				m.downloadedFile = parts[1]
			}
		} else if strings.Contains(msg.line, "[download] 100%") {
			// Pattern: [download] 100% of <size> in <time>
			// Store last mentioned file if we see 100%
		} else if strings.HasPrefix(msg.line, "[download]") && strings.Contains(msg.line, ".") {
			// Try to extract filename from any [download] line that contains a file extension
			// This is a fallback pattern
			parts := strings.Fields(msg.line)
			for _, part := range parts {
				if strings.Contains(part, ".mp4") || strings.Contains(part, ".mkv") ||
					strings.Contains(part, ".webm") || strings.Contains(part, ".avi") {
					m.downloadedFile = part
					break
				}
			}
		}

		// Add interesting log messages
		if strings.Contains(msg.line, "Downloading") ||
			strings.Contains(msg.line, "[download]") ||
			strings.Contains(msg.line, "ETA") {
			m.addLog(msg.line, "info")
		} else if strings.Contains(msg.line, "ERROR") || strings.Contains(msg.line, "error") {
			m.addLog(msg.line, "error")
		} else if strings.Contains(msg.line, "WARNING") || strings.Contains(msg.line, "warning") {
			m.addLog(msg.line, "warning")
		}

		// Continue listening for more events
		return m, m.waitForEvent()

	case progressMsg:
		// Legacy support - handle old progress messages
		if percent, ok := engine.ParseProgress(msg.line); ok {
			m.progress = percent
		}

		if strings.Contains(msg.line, "Downloading") {
			m.addLog(msg.line, "info")
		} else if strings.Contains(msg.line, "ERROR") {
			m.addLog(msg.line, "error")
		}

		return m, nil

	case previewMsg:
		// Store the ASCII preview
		m.asciiPreview = msg.preview
		m.previewLoaded = true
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
		var cmd tea.Cmd
		switch msg.String() {
		case "up", "k":
			m.viewport.LineUp(3)
		case "down", "j":
			m.viewport.LineDown(3)
		case "pgup":
			m.viewport.PageUp()
		case "pgdown":
			m.viewport.PageDown()
		case "home", "g":
			m.viewport.GotoTop()
		case "end", "G":
			m.viewport.GotoBottom()
		}

		// Also pass key events to viewport for mouse wheel support
		m.viewport, cmd = m.viewport.Update(msg)
		cmds = append(cmds, cmd)

	case tea.MouseMsg:
		// Handle mouse wheel scrolling
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		cmds = append(cmds, cmd)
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
	logo := m.selectedLogo
	if m.width > 0 && m.width < 100 {
		logo = TruncateASCII(logo, m.width-4)
	}
	styledLogo := m.theme.Primary.Render(logo)
	output.WriteString(styledLogo)
	output.WriteString("\n")

	// Banner
	bannerWidth := 50
	if m.width > 0 && m.width < 60 {
		bannerWidth = m.width - 10
	}
	banner := CreateBanner("YouTube Downloader", bannerWidth)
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

	// ASCII Video Preview at the end (if enabled and loaded)
	if m.config.ShowPreview && m.previewLoaded && m.asciiPreview != "" {
		previewTitle := m.theme.Info.Render("━━━ Video Preview ━━━")
		output.WriteString(previewTitle)
		output.WriteString("\n")
		preview := m.asciiPreview
		if m.width > 0 && m.width < 100 {
			preview = TruncateASCII(preview, m.width-4)
		}
		output.WriteString(m.theme.Secondary.Render(preview))
		output.WriteString("\n\n")
	} else if m.config.ShowPreview && !m.previewLoaded && !m.done {
		loadingPreview := m.theme.Secondary.Render("⏳ Loading video preview...")
		output.WriteString(loadingPreview)
		output.WriteString("\n\n")
	}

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
func Start(args []string) (string, error) {
	cfg, _ := config.LoadConfig()
	return StartWithConfig(args, cfg)
}

// StartWithConfig starts the TUI with explicit configuration and returns downloaded file path
func StartWithConfig(args []string, cfg *config.Config) (string, error) {
	model := New(args, cfg)
	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)
	finalModel, err := p.Run()

	// Extract downloaded file path from final model
	if m, ok := finalModel.(Model); ok {
		return m.downloadedFile, err
	}

	return "", err
}
