# 🎨 YTDL Features Documentation

## Table of Contents
1. [Themes](#themes)
2. [ASCII Logos](#ascii-logos)
3. [Progress System](#progress-system)
4. [Animations](#animations)
5. [Log System](#log-system)
6. [Configuration](#configuration)
7. [Queue Management](#queue-management)
8. [Keyboard Controls](#keyboard-controls)

---

## 🎨 Themes

YTDL supports three beautiful themes that transform your CLI experience.

### Neon Theme (Default)
**Color Palette:**
- Primary: `#7D56F4` (Electric Purple)
- Secondary: `#00FFFF` (Cyan)
- Success: `#00FF87` (Neon Green)
- Error: `#FF005F` (Hot Pink)
- Warning: `#FFD700` (Gold)
- Info: `#00BFFF` (Deep Sky Blue)

**Best for:** Vibrant, futuristic interfaces

**Usage:**
```bash
ytdl video <url> --theme neon
```

### Cyber Theme
**Color Palette:**
- Primary: `#FF00FF` (Magenta)
- Secondary: `#00FF00` (Lime Green)
- Success: `#39FF14` (Neon Green)
- Error: `#FF006E` (Electric Rose)
- Warning: `#FFFF00` (Yellow)
- Info: `#00FFFF` (Cyan)

**Best for:** Cyberpunk aesthetics, retro-futuristic look

**Usage:**
```bash
ytdl video <url> --theme cyber
```

### Dark Theme
**Color Palette:**
- Primary: `#FFFFFF` (White)
- Secondary: `#888888` (Gray)
- Success: `#A6E22E` (Green)
- Error: `#F92672` (Red)
- Warning: `#E6DB74` (Yellow)
- Info: `#66D9EF` (Blue)

**Best for:** Professional look, minimal distraction, easy on eyes

**Usage:**
```bash
ytdl video <url> --theme dark
```

---

## 🎭 ASCII Logos

YTDL includes 5 different ASCII art logos to personalize your experience.

### 1. Neon Logo
```
██╗   ██╗████████╗██████╗ ██╗     
╚██╗ ██╔╝╚══██╔══╝██╔══██╗██║     
 ╚████╔╝    ██║   ██║  ██║██║     
  ╚██╔╝     ██║   ██║  ██║██║     
   ██║      ██║   ██████╔╝███████╗
   ╚═╝      ╚═╝   ╚═════╝ ╚══════╝
```
**Style:** Classic, bold block letters

### 2. Cyber Logo
```
▓██   ██▓▄▄▄████████▓▓████████▄  ██▓    
 ▒██  ██▒▓  ██▒ ▓▒▓▒▒██▀ ██▌▓██▒    
  ▒██ ██▒▒ ▓██░ ▒░▒░▒██   █▌▒██░    
  ▒ ▐██▓░░ ▓██▓ ░░░░▓█▄   ▌▒██░    
  ░ ██▒▓░  ▒██▒▓░ ░░▒████▓ ░██████▒
   ██▒▒▒   ▒ ░▒░   ▒▒▓  ▒ ░ ▒░▓  ░
 ▓██▒ ░▒░     ░     ░ ▒  ▒ ░ ░ ▒  ░
 ▒▒ ▒ ░░    ░       ░ ░  ░   ░ ░   
 ░ ░ ░                ░        ░  ░
 ░ ░               ░               
```
**Style:** Glitchy, futuristic with gradient effect

### 3. Minimal Logo
```
╔╗ ╦╔╦╗╔╦╗  ╔╦╗╔═╗╦ ╦╔╗╔
╚╗ ║ ║ ║║║   ║║║ ║║║║║║║
╚╝ ╩ ╩ ╩ ╩  ═╩╝╚═╝╚╩╝╝╚╝
```
**Style:** Simple and clean

### 4. Retro Logo
```
█▄█ ▀█▀ █▀▄ █   
 ▀   █  █▄▀ █▄▄
```
**Style:** Old-school terminal vibes

### 5. Block Logo
```
██╗   ██╗████████╗
╚██╗ ██╔╝╚══██╔══╝
 ╚████╔╝    ██║   
  ╚██╔╝     ██║   
   ██║      ██║   
   ╚═╝      ╚═╝   
```
**Style:** Bold and prominent

### Configuration

In your `~/.ytdl.json`:
```json
{
  "logo": "neon"    // or "cyber", "minimal", "retro", "block", "random"
}
```

Setting `"random"` will display a different logo each time!

---

## 📊 Progress System

### Real-Time Progress Bar

YTDL parses yt-dlp output in real-time to show accurate progress:

```
[████████████████░░░░░░] 75%
```

**Features:**
- Width: 50 characters (configurable)
- Updates: Real-time streaming
- Format: Filled blocks (█) and empty blocks (░)

### Progress Parsing

The engine uses regex to extract percentage from yt-dlp output:
```go
var progressRegex = regexp.MustCompile(`(\d+\.\d+)%`)
```

**Parsed Events:**
- Download progress
- Conversion progress
- Merge progress

### Configuration

```json
{
  "show_progress": true  // Enable/disable progress bar
}
```

---

## ✨ Animations

### Success Animation

When a download completes successfully:

```
   ━━━━━━━━━━━━━━━━   
  ✓ ━━━━━━━━━━━━━━━  
 ✓✓ ━━━━━━━━━━━━━━━ 
✓✓✓ ━━━━━━━━━━━━━━━✓
🎉 SUCCESS! 🎉
```

### Error Animation

When a download fails:

```
   ━━━━━━━━━━━━━━━━   
  ✗ ━━━━━━━━━━━━━━━  
 ✗✗ ━━━━━━━━━━━━━━━ 
✗✗✗ ━━━━━━━━━━━━━━━✗
❌ ERROR! ❌
```

### ASCII Confetti

Animated confetti celebration:

```
Frame 1:     ✨        🎉    
Frame 2:   🎉    ✨      🎊  
Frame 3:     🎊  🎉    ✨    
Frame 4:   ✨      🎊    🎉  
Frame 5: 🎉    ✨    🎊      
```

**Animation Speed:** 300ms per frame

### Configuration

```json
{
  "show_confetti": true,      // Show confetti on success
  "animate_success": true     // Show success/error animations
}
```

---

## 📜 Log System

### Scrollable Viewport

**Features:**
- Maximum visible lines: Configurable (default: 20)
- Auto-scroll to bottom
- Keyboard navigation
- Border styling based on theme

### Color-Coded Messages

Each message type has a unique color and icon:

| Type | Icon | Color | Usage |
|------|------|-------|-------|
| Info | ℹ | Blue | General information |
| Success | ✓ | Green | Successful operations |
| Error | ✗ | Red | Errors and failures |
| Warning | ⚠ | Yellow | Important notices |

### Log Entry Structure

```go
type LogEntry struct {
    Text  string    // Message content
    Level string    // info, success, error, warning
}
```

### Viewport Controls

| Key | Action |
|-----|--------|
| `↑` or `k` | Scroll up one line |
| `↓` or `j` | Scroll down one line |
| `PgUp` | Scroll up one page |
| `PgDn` | Scroll down one page |

### Configuration

```json
{
  "max_log_lines": 20,        // Maximum lines in viewport
  "color_messages": true      // Enable color-coding
}
```

---

## ⚙️ Configuration

### Configuration File Location

**Path:** `~/.ytdl.json`

**Get path:**
```bash
ytdl config path
```

### Complete Configuration Schema

```json
{
  "theme": "neon",              // UI theme: neon, cyber, dark
  "logo": "random",             // Logo style or random
  "show_progress": true,        // Show progress bar
  "show_confetti": true,        // Show confetti animation
  "max_log_lines": 20,          // Max visible log lines
  "animate_success": true,      // Animate success/error
  "color_messages": true,       // Color-code messages
  "output_dir": "",             // Default output directory
  "default_quality": "720p",    // Default video quality
  "default_bitrate": "192k",    // Default audio bitrate
  "enable_queue": false,        // Enable queue features
  "max_concurrent": 1           // Max concurrent downloads
}
```

### Configuration Commands

```bash
# Create default config
ytdl config init

# Show current config
ytdl config show

# Get config file path
ytdl config path
```

### Configuration Priority

1. **Command-line flags** (highest priority)
2. **Configuration file** (`~/.ytdl.json`)
3. **Built-in defaults** (lowest priority)

**Example:**
```bash
# Uses config file theme unless overridden
ytdl video <url> --theme cyber  # Override config theme
```

---

## 📋 Queue Management

### Queue System

Download multiple videos sequentially or concurrently.

### Basic Usage

```bash
# Queue multiple URLs
ytdl queue <url1> <url2> <url3>

# With quality
ytdl queue <url1> <url2> --quality 1080p

# With output directory
ytdl queue <url1> <url2> --output downloads
```

### Queue Processing

**Sequential Mode (Default):**
- Downloads process one at a time
- Shows progress for each download
- Displays queue position (e.g., "Processing 2/5")

**Statistics:**
- Total queued
- Completed successfully
- Failed downloads

### Example Output

```
📋 Queued 3 downloads

⏳ Processing 1/3
[Download UI for first video]

⏳ Processing 2/3
[Download UI for second video]

⏳ Processing 3/3
[Download UI for third video]

✅ Queue complete! Success: 3, Failed: 0
```

### Batch Files

Create a file with URLs (`urls.txt`):
```
https://youtube.com/watch?v=...
https://youtube.com/watch?v=...
https://youtube.com/watch?v=...
```

Process all:
```bash
# PowerShell
ytdl queue $(Get-Content urls.txt)

# Bash
ytdl queue $(cat urls.txt)
```

---

## ⌨️ Keyboard Controls

### Global Shortcuts

| Key | Action |
|-----|--------|
| `q` | Quit application |
| `Ctrl+C` | Force quit |

### Viewport Navigation

| Key | Action |
|-----|--------|
| `↑` | Scroll up one line |
| `↓` | Scroll down one line |
| `k` | Scroll up one line (vim-style) |
| `j` | Scroll down one line (vim-style) |
| `PgUp` | Scroll up one page |
| `PgDn` | Scroll down one page |

### Mouse Support

YTDL supports mouse interactions:
- **Scroll wheel:** Navigate logs
- **Click:** Not yet implemented

---

## 🚀 Advanced Features

### Custom Spinner Styles

The spinner adapts to the selected theme:
- **Neon:** Purple dots
- **Cyber:** Magenta glitch
- **Dark:** White dots

### Banner System

Dynamic banners with theme-based styling:
```
━━━━━━━━━━━━ YouTube Downloader ━━━━━━━━━━━━
```

### Event System

Internal event-driven architecture:
- `tickMsg`: Animation frame updates
- `progressMsg`: Download progress updates
- `doneMsg`: Completion notification
- `confettiMsg`: Confetti animation frame

---

## 📚 Library Usage

### Using YTDL as a Library

```go
import (
    "github.com/itshirdeshk/yt-downloder/internal/tui"
    "github.com/itshirdeshk/yt-downloder/internal/config"
)

func main() {
    cfg := config.DefaultConfig()
    cfg.Theme = "cyber"
    cfg.ShowConfetti = true
    
    args := []string{"-f", "best", "https://youtube.com/watch?v=..."}
    
    err := tui.StartWithConfig(args, cfg)
    if err != nil {
        panic(err)
    }
}
```

### Custom Theme Creation

```go
import "github.com/charmbracelet/lipgloss"

customTheme := tui.Theme{
    Name:      "custom",
    Primary:   lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000")),
    Secondary: lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00")),
    Success:   lipgloss.NewStyle().Foreground(lipgloss.Color("#0000FF")),
    // ... more colors
}
```

---

## 🎯 Best Practices

1. **Use configuration file** for frequently used settings
2. **Set default output directory** to organize downloads
3. **Choose theme based on lighting** (dark for bright rooms)
4. **Use queue for batch downloads** instead of manual loops
5. **Enable all animations** for the best experience
6. **Master keyboard shortcuts** for efficiency
7. **Create shell aliases** for common tasks

---

## 🐛 Troubleshooting

### Progress bar not showing?
Check `show_progress` in config.

### Logs scrolling too fast?
Increase `max_log_lines` in config.

### Theme not applying?
Make sure config file exists and is valid JSON.

### Confetti not displaying?
Enable `show_confetti` in config.

---

## 📖 Further Reading

- [README.md](README.md) - Main documentation
- [go.mod](go.mod) - Dependencies
- [internal/tui/](internal/tui/) - TUI implementation
- [internal/config/](internal/config/) - Configuration system

---

**Made with ❤️ and lots of ✨**
