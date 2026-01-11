# 🎬 YTDL – YouTube Video & Audio Downloader (Go CLI)

A fast, simple, and **visually stunning** CLI-based YouTube downloader written in Go, powered by yt-dlp, FFmpeg, and Node.js.

**Supports:**

- 🎥 Video downloads (with quality control) (also 30s video preview in ASCII Art)
- 🎵 Audio-only downloads (MP3 with bitrate selection)
- 📁 Custom output directories
- 🎨 **Multiple themes (Neon, Cyber, Dark)**
- 📊 **Real-time progress tracking**
- 🎯 **Download queue management**
- ✨ **Animated success/error feedback**
- 🎉 **ASCII confetti celebrations**
- 📜 **Scrollable color-coded logs**
- ⚙️ **Fully configurable UI**

## ✨ Features

### Core Features
- Download YouTube videos in selected quality (360p / 480p /720p / 1080p)
- Download audio only as MP3
- Control audio bitrate (128k / 192k / 320k)
- Custom output directory
- Dependency checks (yt-dlp, ffmpeg, node)
- Versioned binary

### 🎨 Advanced UI Features
- **3 Beautiful Themes**: Neon (purple/cyan), Cyber (magenta/green), Dark (monochrome)
- **Multiple ASCII Logos**: 5 different logo styles (Neon, Cyber, Minimal, Retro, Block)
- **Real Progress Bar**: Live percentage tracking parsed from yt-dlp
- **Color-Coded Logs**: Different colors for info, success, error, and warning messages
- **Scrollable Viewport**: Navigate through logs with arrow keys
- **Success Animations**: Animated checkmarks and confetti on successful downloads
- **Error Animations**: Styled error feedback with cross marks
- **ASCII Confetti**: Animated celebration on download completion 🎉

### ⚙️ Configuration System
- **Persistent Config**: JSON-based configuration at `~/.ytdl.json`
- **Theme Selection**: Choose your favorite theme
- **Logo Customization**: Select or randomize ASCII logos
- **Toggle Features**: Enable/disable progress bars, confetti, animations
- **Default Settings**: Set default quality, bitrate, and output directory

### 📋 Queue Management
- **Multi-Download**: Queue multiple videos for batch downloading
- **Sequential Processing**: Downloads process one after another
- **Progress Tracking**: See which download is currently processing

## 📦 Prerequisites

Make sure the following are installed and available in PATH:

### 1️⃣ Go (for building)
```bash
go version
```

### 2️⃣ yt-dlp
```bash
yt-dlp --version
```

### 3️⃣ FFmpeg
```bash
ffmpeg -version
```

### 4️⃣ Node.js (required by yt-dlp)
```bash
node -v
```

## ⚙️ Recommended yt-dlp Configuration (Important)

Create this file:
```
C:\Users\<your-username>\yt-dlp.conf
```

Add:
```
--js-runtimes node
--remote-components ejs:github
```

This ensures:
- Full format availability
- No JS warnings
- Stable downloads

## 🛠️ Installation

### Clone the repository
```bash
git clone https://github.com/itshirdeshk/yt-downloader.git
cd ytdl
```

### Build the binary
```bash
go build -o ytdl.exe
```

### Cross-platform builds
```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o ytdl.exe

# Linux
GOOS=linux GOARCH=amd64 go build -o ytdl

# macOS
GOOS=darwin GOARCH=amd64 go build -o ytdl
```

(Optional) Move it to a folder in PATH for global usage.

## 💡 Tips & Tricks

### 1. Set Up Default Configuration

Create a config file with your preferences:
```bash
ytdl config init
```

Edit `~/.ytdl.json` to set:
- Favorite theme
- Default output directory
- Preferred quality and bitrate

### 2. Create Shell Aliases

**PowerShell** (`$PROFILE`):
```powershell
function ytdl-hq { ytdl video $args --quality 1080p --theme cyber }
function ytdl-music { ytdl audio $args --bitrate 320k --output "C:\Music" }
```

**Bash/Zsh** (`~/.bashrc` or `~/.zshrc`):
```bash
alias ytdl-hq='ytdl video --quality 1080p --theme cyber'
alias ytdl-music='ytdl audio --bitrate 320k --output ~/Music'
```

### 3. Batch Downloads

Create a text file with URLs (`urls.txt`):
```
https://youtube.com/watch?v=...
https://youtube.com/watch?v=...
https://youtube.com/watch?v=...
```

Download all:
```bash
# PowerShell
Get-Content urls.txt | ForEach-Object { ytdl video $_ --quality 720p }

# Bash
while read url; do ytdl video "$url" --quality 720p; done < urls.txt
```

Or use the queue command:
```bash
ytdl queue $(cat urls.txt)
```

### 4. Watch Folders

Set up a default output directory in config:
```json
{
  "output_dir": "C:\\Users\\YourName\\Downloads\\YouTube"
}
```

### 5. Keyboard Navigation

Master the shortcuts:
- `j/k` for vim-style scrolling
- `PgUp/PgDn` for quick navigation
- `q` for quick exit

### 6. Theme Customization

Try different themes for different moods:
- Morning: `--theme dark` (easy on eyes)
- Evening: `--theme neon` (vibrant)
- Night: `--theme cyber` (colorful but not bright)

## 🚀 Usage

### General syntax
```bash
ytdl <command> <url> [flags]
```

## 🎥 Download Video

### Basic video download
```bash
ytdl video <youtube-url>
```

### Download with specific quality
```bash
ytdl video <youtube-url> --quality 720p
```

### Download with custom theme
```bash
ytdl video <youtube-url> --theme cyber
```

### Download to a custom directory
```bash
ytdl video <youtube-url> --output downloads
```

### Full example
```bash
ytdl video <youtube-url> --quality 1080p --output videos --theme neon
```

**Supported qualities:**
- 360p
- 480p
- 720p
- 1080p

**Available themes:**
- `neon` - Purple and cyan (default)
- `cyber` - Magenta and green (cyberpunk style)
- `dark` - Monochrome with subtle colors

## 🎵 Download Audio (MP3)

### Basic audio download
```bash
ytdl audio <youtube-url>
```

### Download with bitrate
```bash
ytdl audio <youtube-url> --bitrate 320k
```

### Download with theme
```bash
ytdl audio <youtube-url> --theme dark
```

### Download to custom directory
```bash
ytdl audio <youtube-url> --output music
```

### Full example
```bash
ytdl audio <youtube-url> --bitrate 192k --output music --theme cyber
```

**Supported bitrates:**
- 128k
- 192k
- 320k

## 📋 Queue Downloads (NEW!)

Download multiple videos in sequence:

```bash
ytdl queue <url1> <url2> <url3> --quality 720p
```

### Queue with custom settings
```bash
ytdl queue <url1> <url2> --quality 1080p --output downloads
```

## ⚙️ Configuration Management (NEW!)

### Create default config file
```bash
ytdl config init
```

This creates `~/.ytdl.json` with default settings.

### Show current configuration
```bash
ytdl config show
```

### Get config file path
```bash
ytdl config path
```

### Example Configuration File

`~/.ytdl.json`:
```json
{
  "theme": "neon",
  "logo": "random",
  "show_progress": true,
  "show_confetti": true,
  "max_log_lines": 20,
  "animate_success": true,
  "color_messages": true,
  "output_dir": "",
  "default_quality": "720p",
  "default_bitrate": "192k",
  "enable_queue": false,
  "max_concurrent": 1
}
```

### Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `theme` | string | `"neon"` | UI theme: neon, cyber, or dark |
| `logo` | string | `"random"` | ASCII logo: neon, cyber, minimal, retro, block, or random |
| `show_progress` | bool | `true` | Show real-time progress bar |
| `show_confetti` | bool | `true` | Show confetti animation on success |
| `max_log_lines` | int | `20` | Maximum log lines in viewport |
| `animate_success` | bool | `true` | Animate success/error messages |
| `color_messages` | bool | `true` | Color-code log messages by type |
| `output_dir` | string | `""` | Default output directory |
| `default_quality` | string | `"720p"` | Default video quality |
| `default_bitrate` | string | `"192k"` | Default audio bitrate |
| `enable_queue` | bool | `false` | Enable queue management |
| `max_concurrent` | int | `1` | Max concurrent downloads |

## ℹ️ Version Information
```bash
ytdl version
```

Example output:
```
ytdl version: 1.0.0
```

## 🎨 UI Features Showcase

### Themes

**Neon Theme (Default)**
- Primary: Purple (#7D56F4)
- Secondary: Cyan (#00FFFF)
- Perfect for: Futuristic, vibrant look

**Cyber Theme**
- Primary: Magenta (#FF00FF)
- Secondary: Green (#00FF00)
- Perfect for: Cyberpunk enthusiasts

**Dark Theme**
- Primary: White (#FFFFFF)
- Secondary: Gray (#888888)
- Perfect for: Minimal, professional look

### ASCII Logos

The tool includes 5 different ASCII art logos:
- **Neon**: Classic block letters
- **Cyber**: Glitchy, futuristic style
- **Minimal**: Simple and clean
- **Retro**: Old-school terminal vibes
- **Block**: Bold and prominent

Set to `"random"` in config to see a different logo each time!

### Interactive Features

While downloading:
- **↑/↓ or j/k**: Scroll through logs
- **PgUp/PgDn**: Page through logs
- **q**: Quit application

### Progress Bar

Real-time progress tracking:
```
[████████████░░░░░░░░] 65%
```

### Color-Coded Messages

- ℹ **Info** (Blue): General information
- ✓ **Success** (Green): Successful operations
- ⚠ **Warning** (Yellow): Important notices
- ✗ **Error** (Red): Errors and failures

### Success Animation

When download completes successfully:
```
   ━━━━━━━━━━━━━━━━   
  ✓ ━━━━━━━━━━━━━━━  
 ✓✓ ━━━━━━━━━━━━━━━ 
✓✓✓ ━━━━━━━━━━━━━━━✓
🎉 SUCCESS! 🎉
    ✨  🎉  ✨
```

## 🧪 Development

Run directly without building:
```bash
go run . video <url>
go run . audio <url>
go run . config init
go run . queue <url1> <url2>
```

### Build from source
```bash
# Clone repository
git clone https://github.com/itshirdeshk/yt-downloader.git
cd yt-downloader

# Install dependencies
go mod download

# Build
go build -o ytdl.exe

# Run
./ytdl.exe video <url>
```

### Project Structure
```
yt-downloader/
├── cmd/                    # CLI commands
│   ├── root.go            # Root command
│   ├── video.go           # Video download command
│   ├── audio.go           # Audio download command
│   ├── queue.go           # Queue management
│   ├── config.go          # Configuration commands
│   └── version.go         # Version command
├── internal/
│   ├── config/            # Configuration management
│   │   └── config.go
│   ├── engine/            # Download engine
│   │   ├── runner.go      # yt-dlp runner
│   │   ├── progress.go    # Progress parser
│   │   └── queue.go       # Queue system
│   └── tui/               # Terminal UI
│       ├── model.go       # Bubble Tea model
│       ├── theme.go       # Theme definitions
│       ├── ascii.go       # ASCII art
│       └── animations.go  # Animations
├── main.go                # Entry point
├── deps.go                # Dependency checks
└── go.mod                 # Go modules

```

## ⌨️ Keyboard Shortcuts

### During Download
| Key | Action |
|-----|--------|
| `↑` or `k` | Scroll log up |
| `↓` or `j` | Scroll log down |
| `PgUp` | Page up |
| `PgDn` | Page down |
| `q` | Quit application |
| `Ctrl+C` | Force quit |

## 🎬 Demo

### Recording a Demo GIF

To create a demo GIF for GitHub:

1. **Install a terminal recorder** (Windows):
   ```powershell
   # Using Scoop
   scoop install terminalizer
   
   # Or using npm
   npm install -g terminalizer
   ```

2. **Record your session**:
   ```bash
   terminalizer record demo
   
   # Then run your commands:
   ytdl video https://youtube.com/watch?v=... --theme cyber
   
   # Stop recording with Ctrl+D
   ```

3. **Render to GIF**:
   ```bash
   terminalizer render demo
   ```

4. **Alternative: Use Windows Terminal + ScreenToGif**:
   - Download [ScreenToGif](https://www.screentogif.com/)
   - Record your terminal session
   - Export as GIF

### Example Commands for Demo

```bash
# Show the help
ytdl --help

# Initialize config
ytdl config init

# Show config
ytdl config show

# Download with neon theme
ytdl video <url> --theme neon --quality 720p

# Download with cyber theme
ytdl audio <url> --theme cyber --bitrate 320k

# Queue multiple downloads
ytdl queue <url1> <url2> <url3>

# Show version
ytdl version
```

## 🧠 How It Works (Architecture)

```
┌─────────────────────────────────────────────┐
│                   User                       │
│              (CLI Commands)                  │
└──────────────────┬──────────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────────┐
│           Cobra CLI Router                   │
│  (video/audio/queue/config commands)         │
└──────────────────┬──────────────────────────┘
                   │
        ┌──────────┴──────────┐
        ▼                     ▼
┌──────────────┐      ┌──────────────┐
│Config Manager│      │  TUI Engine  │
│  (JSON based)│      │ (Bubble Tea) │
└──────────────┘      └──────┬───────┘
                             │
                   ┌─────────┴─────────┐
                   ▼                   ▼
            ┌──────────┐        ┌──────────┐
            │  Theme   │        │  Queue   │
            │  System  │        │  Manager │
            └──────────┘        └─────┬────┘
                                      │
                                      ▼
                            ┌──────────────────┐
                            │  Download Engine │
                            │   (runner.go)    │
                            └────────┬─────────┘
                                     │
                                     ▼
                            ┌──────────────────┐
                            │     yt-dlp       │
                            │  (YouTube API)   │
                            └────────┬─────────┘
                                     │
                         ┌───────────┴───────────┐
                         ▼                       ▼
                   ┌──────────┐          ┌──────────┐
                   │  FFmpeg  │          │ Node.js  │
                   │ (Merge)  │          │ (JS Exec)│
                   └────┬─────┘          └──────────┘
                        │
                        ▼
                ┌───────────────┐
                │ Downloaded    │
                │ File (MP4/MP3)│
                └───────────────┘
```

### Component Breakdown

**1. CLI Layer (Cobra)**
- Command routing and argument parsing
- Flag handling (--quality, --theme, --output)
- Help generation

**2. Configuration Layer**
- JSON-based persistent config (~/.ytdl.json)
- Default value management
- Runtime config overrides

**3. TUI Layer (Bubble Tea + Lipgloss)**
- Theme rendering (Neon/Cyber/Dark)
- Progress bar display
- Log viewport with scrolling
- ASCII art and animations
- Color-coded messages

**4. Engine Layer**
- yt-dlp process management
- Progress parsing (regex-based)
- Queue management
- Event streaming

**5. External Tools**
- **yt-dlp**: YouTube metadata extraction and download
- **FFmpeg**: Audio/video stream merging and conversion
- **Node.js**: JavaScript challenge execution for YouTube

## ❗ Error Handling

The CLI will fail gracefully if:
- yt-dlp is missing
- ffmpeg is missing
- node is missing
- URL is invalid
- Network issues occur

Clear error messages are shown with proper exit codes.

## ⚠️ Legal Disclaimer

**This tool is intended for educational and personal use only.**

- Downloading content from YouTube may violate YouTube's Terms of Service.
- The author is not responsible for misuse.

## 🛣️ Roadmap

### ✅ Completed
- ✓ Multiple themes (Neon, Cyber, Dark)
- ✓ Real-time progress parsing
- ✓ ASCII art logos and banners
- ✓ Download queue system
- ✓ Scrollable log view
- ✓ Color-coded messages
- ✓ Success/error animations
- ✓ ASCII confetti celebrations
- ✓ Configuration management

### 🚧 In Progress
- Playlist support
- Concurrent downloads
- Download resume capability

### 📅 Planned
- Cross-platform binary releases
- Auto-update command
- GUI wrapper (Electron/Wails)
- Download history tracking
- Video preview/thumbnail display
- Custom color schemes
- Plugin system
- Interactive TUI menu for URL selection

## 🤝 Contributing

Contributions are welcome!

1. Fork the repo
2. Create a feature branch
3. Submit a PR

## 📄 License

MIT License
