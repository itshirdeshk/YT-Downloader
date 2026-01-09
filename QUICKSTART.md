# 🚀 YTDL Quick Start Guide

Get up and running with YTDL in 5 minutes!

## 📥 Installation

### Prerequisites
Make sure you have these installed:
```bash
# Check Go
go version

# Check yt-dlp
yt-dlp --version

# Check FFmpeg
ffmpeg -version

# Check Node.js
node -v
```

If missing, install them:
- **Go**: https://golang.org/dl/
- **yt-dlp**: `pip install yt-dlp` or `scoop install yt-dlp`
- **FFmpeg**: `scoop install ffmpeg` or download from https://ffmpeg.org
- **Node.js**: https://nodejs.org/

### Build YTDL

```bash
# Clone
git clone https://github.com/itshirdeshk/yt-downloader.git
cd yt-downloader

# Build
go build -o ytdl.exe

# Test
.\ytdl.exe --help
```

## ⚡ First Download

### Download a Video
```bash
ytdl video "https://youtube.com/watch?v=..."
```

### Download Audio Only
```bash
ytdl audio "https://youtube.com/watch?v=..."
```

That's it! The file will be downloaded to your current directory.

## 🎨 Customize Your Experience

### 1. Create a Config File
```bash
ytdl config init
```

This creates `~/.ytdl.json` with default settings.

### 2. Choose Your Theme

Edit the config file or use the flag:

```bash
# Neon theme (purple & cyan)
ytdl video <url> --theme neon

# Cyber theme (magenta & green)
ytdl video <url> --theme cyber

# Dark theme (monochrome)
ytdl video <url> --theme dark
```

### 3. Set Default Quality

Edit `~/.ytdl.json`:
```json
{
  "default_quality": "1080p",
  "default_bitrate": "320k"
}
```

Now all downloads will use these defaults!

## 📚 Common Tasks

### Download High Quality Video
```bash
ytdl video <url> --quality 1080p
```

### Download High Quality Audio
```bash
ytdl audio <url> --bitrate 320k
```

### Download to Specific Folder
```bash
ytdl video <url> --output "C:\Videos"
```

### Download Multiple Videos
```bash
ytdl queue <url1> <url2> <url3> --quality 720p
```

## ⌨️ Keyboard Shortcuts

While downloading:
- **↑ / ↓** or **j / k**: Scroll logs
- **PgUp / PgDn**: Page through logs
- **q**: Quit

## 💡 Pro Tips

### 1. Set Your Favorite Theme
```json
{
  "theme": "cyber",
  "logo": "random"
}
```

### 2. Create Aliases

**PowerShell** - Add to `$PROFILE`:
```powershell
function yt { ytdl video $args --theme cyber }
function yta { ytdl audio $args --bitrate 320k }
```

**Bash/Zsh** - Add to `~/.bashrc`:
```bash
alias yt='ytdl video --theme cyber'
alias yta='ytdl audio --bitrate 320k'
```

Now you can just use:
```bash
yt "https://youtube.com/watch?v=..."
yta "https://youtube.com/watch?v=..."
```

### 3. Batch Download

Create `urls.txt`:
```
https://youtube.com/watch?v=...
https://youtube.com/watch?v=...
https://youtube.com/watch?v=...
```

Download all:
```bash
ytdl queue $(cat urls.txt)
```

## 🎯 Quality Reference

### Video Qualities
- `360p` - Low quality (small file)
- `480p` - Standard definition
- `720p` - HD (recommended)
- `1080p` - Full HD (large file)

### Audio Bitrates
- `128k` - Good (small file)
- `192k` - Better (recommended)
- `320k` - Best (large file)

## 🛠️ Troubleshooting

### "yt-dlp not found"
Install yt-dlp:
```bash
pip install yt-dlp
# or
scoop install yt-dlp
```

### "ffmpeg not found"
Install FFmpeg:
```bash
scoop install ffmpeg
# or download from https://ffmpeg.org
```

### "No configuration file"
Create one:
```bash
ytdl config init
```

### Downloads are slow
Try a different format:
```bash
ytdl video <url> --quality 720p
```

## 📖 Learn More

- [README.md](README.md) - Full documentation
- [FEATURES.md](FEATURES.md) - Detailed feature guide
- `.ytdl.example.json` - Example configuration

## 🎉 Enjoy!

You're all set! Download some videos and enjoy the beautiful CLI experience.

**Quick command reference:**
```bash
ytdl video <url>           # Download video
ytdl audio <url>           # Download audio
ytdl queue <url1> <url2>   # Queue downloads
ytdl config show           # View settings
ytdl --help                # Show help
```

**Need help?** Check the [README](README.md) or open an issue on GitHub!

---

Made with ❤️ by the YTDL team
