package tui

import (
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/qeesung/image2ascii/convert"
)

// VideoPlayer represents an ASCII video player
type VideoPlayer struct {
	videoPath    string
	frames       []string
	currentFrame int
	playing      bool
	fps          int
	width        int
	height       int
	theme        Theme
	totalFrames  int
	duration     float64
}

type frameTickMsg time.Time
type framesLoadedMsg struct {
	frames []string
	err    error
}

// NewVideoPlayer creates a new video player
func NewVideoPlayer(videoPath string, theme Theme) *VideoPlayer {
	return &VideoPlayer{
		videoPath:    videoPath,
		frames:       []string{},
		currentFrame: 0,
		playing:      false,
		fps:          10, // 10 FPS for terminal performance
		width:        80,
		height:       24,
		theme:        theme,
	}
}

// Init initializes the video player
func (vp *VideoPlayer) Init() tea.Cmd {
	return vp.tickFrame()
}

// loadFrames extracts frames from video and converts to ASCII
func (vp *VideoPlayer) loadFrames() tea.Cmd {
	return func() tea.Msg {
		frames, err := vp.extractAndConvertFrames()
		return framesLoadedMsg{frames: frames, err: err}
	}
}

// extractAndConvertFrames uses ffmpeg to extract frames and convert to ASCII
func (vp *VideoPlayer) extractAndConvertFrames() ([]string, error) {
	// Create temp directory for frames
	tempDir, err := os.MkdirTemp("", "ytdl-frames-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// Get video duration first to limit frame extraction
	fmt.Print("🔍 Checking video duration... ")
	durationCmd := exec.Command("ffprobe",
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		vp.videoPath)

	durationOut, err := durationCmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe not found or failed. Please ensure FFmpeg is installed: %w", err)
	}

	var duration float64
	fmt.Sscanf(string(durationOut), "%f", &duration)

	// Limit to first 30 seconds for performance
	maxDuration := 30.0
	if duration > maxDuration {
		duration = maxDuration
	}
	fmt.Printf("%.1fs\n", duration)

	// Extract frames using ffmpeg (limit to 10 fps and first 30 seconds)
	fmt.Printf("🎞️  Extracting frames (%.0fs at %d FPS)... ", duration, vp.fps)
	framePattern := filepath.Join(tempDir, "frame_%04d.jpg")
	cmd := exec.Command("ffmpeg",
		"-i", vp.videoPath,
		"-vf", fmt.Sprintf("fps=%d,scale=320:240", vp.fps),
		"-t", fmt.Sprintf("%.2f", duration),
		"-q:v", "2",
		framePattern)

	// Capture stderr for error messages
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("\n❌ FFmpeg error: %s\n", string(output))
		return nil, fmt.Errorf("ffmpeg frame extraction failed: %w", err)
	}
	fmt.Println("Done!")

	// Read all frame files
	frameFiles, err := filepath.Glob(filepath.Join(tempDir, "frame_*.jpg"))
	if err != nil {
		return nil, fmt.Errorf("failed to read frames: %w", err)
	}

	if len(frameFiles) == 0 {
		return nil, fmt.Errorf("no frames extracted - video may be corrupted or format unsupported")
	}

	fmt.Printf("🎨 Converting %d frames to ASCII art...\n", len(frameFiles))

	// Convert each frame to ASCII
	frames := make([]string, 0, len(frameFiles))

	// Create converter with optimal settings
	convertOptions := convert.DefaultOptions
	convertOptions.Colored = false
	convertOptions.FixedWidth = vp.width
	convertOptions.FixedHeight = vp.height
	convertOptions.Ratio = 0.5 // Aspect ratio adjustment

	converter := convert.NewImageConverter()

	for i, framePath := range frameFiles {
		// Show progress for every 10th frame
		if i%10 == 0 {
			fmt.Printf("\rConverting frames: %d/%d", i, len(frameFiles))
		}

		// Open image
		file, err := os.Open(framePath)
		if err != nil {
			continue
		}

		img, _, err := image.Decode(file)
		file.Close()
		if err != nil {
			continue
		}

		// Convert to ASCII
		ascii := converter.Image2ASCIIString(img, &convertOptions)
		frames = append(frames, ascii)
	}

	fmt.Println() // New line after progress

	vp.totalFrames = len(frames)
	vp.duration = duration

	return frames, nil
}

// tickFrame returns a command that ticks at the video framerate
func (vp *VideoPlayer) tickFrame() tea.Cmd {
	return tea.Tick(time.Second/time.Duration(vp.fps), func(t time.Time) tea.Msg {
		return frameTickMsg(t)
	})
}

// Update handles messages
func (vp *VideoPlayer) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return vp, tea.Quit
		case " ", "p":
			vp.playing = !vp.playing
		case "r":
			vp.currentFrame = 0
			vp.playing = true
		case "left":
			if vp.currentFrame > 0 {
				vp.currentFrame--
			}
		case "right":
			if vp.currentFrame < len(vp.frames)-1 {
				vp.currentFrame++
			}
		}

	case frameTickMsg:
		if vp.playing && len(vp.frames) > 0 {
			vp.currentFrame++
			if vp.currentFrame >= len(vp.frames) {
				vp.currentFrame = 0 // Loop
			}
		}
		return vp, vp.tickFrame()

	case framesLoadedMsg:
		if msg.err != nil {
			return vp, tea.Quit
		}
		vp.frames = msg.frames
		vp.playing = true
	}

	return vp, nil
}

// View renders the player
func (vp *VideoPlayer) View() string {
	var b strings.Builder

	if len(vp.frames) == 0 {
		loading := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FFFF")).
			Bold(true).
			Render("⏳ Loading video frames...")
		b.WriteString(loading)
		b.WriteString("\n\n")
		b.WriteString(vp.theme.Secondary.Render("This may take a moment..."))
		return b.String()
	}

	// Display current frame
	if vp.currentFrame < len(vp.frames) {
		frame := vp.frames[vp.currentFrame]
		b.WriteString(vp.theme.Primary.Render(frame))
		b.WriteString("\n\n")
	}

	// Progress bar
	progress := float64(vp.currentFrame) / float64(len(vp.frames)) * 100
	progressBar := CreateProgressBar(int(progress), 60)
	b.WriteString(vp.theme.Progress.Render(progressBar))
	b.WriteString("\n")

	// Status
	status := fmt.Sprintf("Frame %d/%d", vp.currentFrame+1, len(vp.frames))
	if vp.playing {
		status += " ▶️  PLAYING"
	} else {
		status += " ⏸️  PAUSED"
	}
	b.WriteString(vp.theme.Info.Render(status))
	b.WriteString("\n\n")

	// Controls
	controls := vp.theme.Secondary.Render(
		"Controls: [SPACE/P] Play/Pause | [R] Restart | [←/→] Seek | [Q/ESC] Quit",
	)
	b.WriteString(controls)

	return b.String()
}

// PlayVideo starts the ASCII video player
func PlayVideo(videoPath string, theme Theme) error {
	// Check if file exists
	if _, err := os.Stat(videoPath); os.IsNotExist(err) {
		return fmt.Errorf("video file not found: %s", videoPath)
	}

	fmt.Println("📹 Extracting frames from video...")
	fmt.Println("⏳ This may take a moment (converting first 30 seconds)...")

	player := NewVideoPlayer(videoPath, theme)

	// Extract frames before starting TUI so we can show progress
	frames, err := player.extractAndConvertFrames()
	if err != nil {
		return fmt.Errorf("failed to extract frames: %w", err)
	}

	if len(frames) == 0 {
		return fmt.Errorf("no frames extracted from video")
	}

	player.frames = frames
	player.playing = true

	fmt.Printf("✅ Extracted %d frames! Starting playback...\n", len(frames))
	time.Sleep(1 * time.Second)

	p := tea.NewProgram(player, tea.WithAltScreen())
	_, err = p.Run()
	return err
}
