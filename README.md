# 🚀 Qix - Quick File Share

A blazing-fast, beautiful CLI tool written in Go that transforms your laptop into a local file server. Share files with your phone in seconds over WiFi.

```bash
qix share document.pdf
```

That's it! Open the URL on your phone and download. ✨

---

## ✨ Features

- **⚡ Lightning Fast** - Built with Go for maximum performance
- **🎨 Beautiful UI** - Stunning gradient design that works on any device
- **📱 Mobile First** - Responsive interface optimized for phones
- **🔒 Secure** - Local network only, no cloud uploads
- **📊 Real-time Stats** - See transfer speed and progress
- **🎯 Simple CLI** - Intuitive commands, zero configuration
- **🌈 Smart Icons** - Automatic file type detection with emojis
- **🔧 Extensible** - Clean architecture ready for v2.0 features

---

## 🚀 Quick Start

### Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/qix.git
cd qix

# Build
go build -o qix

# Optional: Install globally
sudo mv qix /usr/local/bin/
```

### Usage

```bash
# Share a file
qix share document.pdf

# Use custom port
qix share video.mp4 -port 9000

# Specify host
qix share photo.jpg -host 192.168.1.100
```

---

## 📖 Commands

### `qix share`

Share a specific file over the network.

```bash
qix share <file-path> [options]
```

**Options:**
- `-port <number>` - Port to run server on (default: 8080)
- `-host <ip>` - Host IP to bind to (auto-detect if not specified)

**Examples:**
```bash
qix share ~/Documents/report.pdf
qix share /path/to/video.mp4 -port 9000
qix share image.png -host 192.168.1.50 -port 8000
```

### `qix start`

*Coming in v2.0* - Interactive mode for advanced features.

### `qix version`

Show version information.

### `qix help`

Display help message with all available commands.

---

## 📱 How It Works

1. **Start sharing on your laptop:**
   ```bash
   qix share vacation-video.mp4
   ```

2. **You'll see:**
   ```
   ╔════════════════════════════════════════════════════════════╗
   ║                  🚀 Qix Server Started                     ║
   ╚════════════════════════════════════════════════════════════╝

   📄 File: vacation-video.mp4
   📊 Size: 150.5 MB
   📁 Path: /home/user/Videos/vacation-video.mp4

   🌐 Access URLs:
      Local:    http://localhost:8080
      Network:  http://192.168.1.100:8080

   📱 On your phone:
      Open browser and go to: http://192.168.1.100:8080
   ```

3. **Open the URL on your phone** - See a beautiful interface with your file

4. **Click "Download Now"** - File transfers at maximum speed

5. **Done!** Server logs show transfer speed and completion

---

## 🎨 Features Showcase

### Beautiful Web Interface
- Modern gradient design (indigo → purple → pink)
- Responsive layout for all screen sizes
- File type icons (📕 PDF, 🎬 Video, 🖼️ Image, etc.)
- Smooth animations and transitions
- One-click download

### Smart File Detection
Qix automatically detects file types and shows appropriate icons:
- 📕 Documents (PDF, DOCX, TXT)
- 🎬 Videos (MP4, AVI, MKV)
- 🖼️ Images (JPG, PNG, GIF)
- 🎵 Audio (MP3, WAV, FLAC)
- 💻 Code (GO, PY, JS)
- 📦 Archives (ZIP, RAR, 7Z)
- And many more!

### Transfer Statistics
Real-time logging with detailed stats:
```
📤 Download started: video.mp4 (150.5 MB)
✅ Download completed: 150.5 MB in 3.45s (43.62 MB/s)
```

---

## 🏗️ Project Structure

```
qix/
├── main.go                 # Entry point with CLI routing
├── cmd/
│   ├── share.go           # Share command implementation
│   └── start.go           # Interactive mode (coming soon)
├── internal/
│   ├── network/
│   │   └── network.go     # Network utilities (IP detection)
│   └── utils/
│       └── utils.go       # Helper functions (file icons, formatting)
├── go.mod
├── Makefile
└── README.md
```

### Architecture Highlights

- **Clean separation** - Commands, network logic, and utilities in separate packages
- **Extensible** - Easy to add new commands and features
- **Maintainable** - Well-organized code with clear responsibilities
- **Testable** - Modular design ready for unit tests

---

## 🔮 Roadmap to v2.0

### Planned Features

- [ ] **Interactive Mode** (`qix start`)
  - File browser interface
  - Multiple file sharing
  - Directory sharing
  - Real-time file list updates

- [ ] **QR Code Generation**
  - Auto-generate QR codes for easy mobile access
  - Display in terminal and web interface

- [ ] **Upload Support**
  - Send files from phone to laptop
  - Drag-and-drop interface

- [ ] **Session Management**
  - Multiple concurrent connections
  - Session history and logs
  - Connection notifications

- [ ] **Security Enhancements**
  - Optional password protection
  - HTTPS support
  - Access logs

- [ ] **Configuration**
  - Config file support
  - Custom themes
  - Default preferences

- [ ] **Progress Tracking**
  - Real-time upload/download progress bars
  - Pause/resume support
  - ETA calculations

---

## 💻 Development

### Building

```bash
# Build for current platform
make build

# Build for all platforms
make build-all

# Install locally
make install

# Clean build artifacts
make clean
```

### Building for Different Platforms

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o qix-linux

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o qix-mac-intel

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o qix-mac-arm

# Windows
GOOS=windows GOARCH=amd64 go build -o qix.exe
```

---

## 🐛 Troubleshooting

### Can't connect from phone?

**Check WiFi:**
- Both devices must be on the same WiFi network
- Corporate/public WiFi may block device-to-device connections

**Check Firewall:**
```bash
# On Linux (Ubuntu/Debian)
sudo ufw allow 8080

# On macOS
# System Preferences → Security & Privacy → Firewall → Firewall Options
# Allow incoming connections for Qix

# On Windows
# Windows Defender Firewall → Allow an app
```

**Try Different Port:**
```bash
qix share file.pdf -port 9000
```

### File not found?

**Use absolute path:**
```bash
qix share /full/path/to/file.pdf
```

**Check permissions:**
```bash
ls -l yourfile.pdf
# Make sure you have read permissions
```

### Server won't start?

**Port already in use:**
```bash
# Use a different port
qix share file.pdf -port 9001
```

**Check what's using the port:**
```bash
# On Linux/Mac
lsof -i :8080

# On Windows
netstat -ano | findstr :8080
```

---

## 🤝 Contributing

Contributions are welcome! Here's how you can help:

1. **Report Bugs** - Open an issue with details
2. **Suggest Features** - Share your ideas for v2.0
3. **Submit PRs** - Fix bugs or add features
4. **Improve Docs** - Help make the docs better
5. **Share** - Tell others about Qix!

### Development Guidelines

- Follow Go best practices
- Add tests for new features
- Update documentation
- Keep commits atomic and descriptive

---

## 📋 Requirements

- **Go 1.21+** for building
- **Same WiFi network** for laptop and phone
- **Modern browser** on phone (any recent browser works)

---

## 📜 License

MIT License - feel free to use, modify, and distribute!

---

## 🙏 Acknowledgments

- Built with ❤️ using Go
- Inspired by the need for simple, fast file sharing
- Community feedback drives development

---

<div align="center">

**Made with Go** 🚀

*Quick. Simple. Beautiful.*

</div>
