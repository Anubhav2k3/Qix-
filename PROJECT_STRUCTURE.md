# 📂 Qix Project Structure

Complete overview of the Qix project organization.

---

## 🌲 Directory Tree

```
qix/
├── main.go                          # Entry point with CLI router
├── go.mod                           # Go module definition
├── Makefile                         # Build automation
├── README.md                        # Main documentation
├── QUICKSTART.md                    # Quick start guide
├── CONTRIBUTING.md                  # Contribution guidelines
├── LICENSE                          # MIT License
├── .gitignore                       # Git ignore rules
│
├── cmd/                             # Command implementations
│   ├── share.go                     # Share command (main feature)
│   └── start.go                     # Interactive mode (v2.0)
│
└── internal/                        # Internal packages (not exported)
    ├── network/
    │   └── network.go               # IP detection and network utils
    └── utils/
        └── utils.go                 # File formatting and icons
```

---

## 📄 File Descriptions

### Root Files

**main.go**
- Entry point for the application
- Routes commands (share, start, version, help)
- Displays usage information
- Version: 1.0.0

**go.mod**
- Go module definition
- Module name: `qix`
- Go version: 1.21

**Makefile**
- Build automation
- Commands: build, install, clean, run, test, build-all
- Cross-platform compilation support

### Documentation

**README.md**
- Comprehensive project documentation
- Features, installation, usage, troubleshooting
- Roadmap for v2.0
- 300+ lines of detailed docs

**QUICKSTART.md**
- 60-second quick start guide
- Basic usage examples
- Common troubleshooting

**CONTRIBUTING.md**
- Contribution guidelines
- Development setup
- Code style guide
- PR process

**LICENSE**
- MIT License
- Open source, permissive

**.gitignore**
- Ignores build artifacts
- IDE files
- OS-specific files

---

## 🔧 Command Implementations (cmd/)

### share.go (~250 lines)
**Purpose:** Core file sharing functionality

**Key Components:**
- `Share()` - Main command handler
- `homeHandler()` - Serves web interface
- `downloadHandler()` - Handles file downloads
- `printServerInfo()` - Displays server info

**Features:**
- HTML template with beautiful UI
- File icon detection
- Real-time transfer stats
- Custom port and host support

### start.go (~30 lines)
**Purpose:** Interactive mode placeholder

**Features:**
- Coming soon message
- Roadmap preview
- V2.0 feature list

---

## 🔨 Internal Packages (internal/)

### network/network.go (~40 lines)
**Purpose:** Network utilities

**Functions:**
- `GetLocalIP()` - Get primary local IP
- `GetAllLocalIPs()` - Get all local IPs

**Usage:**
```go
ip, err := network.GetLocalIP()
// Returns: "192.168.1.100"
```

### utils/utils.go (~150 lines)
**Purpose:** File and formatting utilities

**Functions:**
- `FormatBytes(int64)` - Convert bytes to human-readable
- `GetFileIcon(string)` - Get emoji for file type
- `GetFileType(string)` - Get file type description

**Usage:**
```go
size := utils.FormatBytes(1024000)
// Returns: "1.0 MB"

icon := utils.GetFileIcon("document.pdf")
// Returns: "📕"
```

**Supported File Types:**
- Documents: PDF, DOCX, TXT, MD
- Images: JPG, PNG, GIF, SVG
- Videos: MP4, AVI, MKV, MOV
- Audio: MP3, WAV, FLAC
- Archives: ZIP, RAR, 7Z
- Code: GO, PY, JS, TS, etc.
- 40+ file types total

---

## 🎨 Web Interface

### HTML Template (in cmd/share.go)
**Features:**
- Responsive design (mobile-first)
- Gradient background (indigo → purple → pink)
- Qix branding
- File information card
- Download button
- Smooth animations

**Technologies:**
- Pure CSS (no frameworks)
- Mobile-optimized
- Works offline
- No JavaScript required

---

## 🏗️ Architecture Patterns

### Clean Architecture
```
main.go
   ↓
cmd/ (commands)
   ↓
internal/ (business logic)
```

### Separation of Concerns
- **main.go** - CLI routing only
- **cmd/** - Command implementations
- **internal/** - Reusable utilities

### Package Organization
- **Public API** - main.go, cmd/
- **Private API** - internal/
- **No external dependencies** - Pure Go standard library

---

## 🚀 Build Targets

The project can be built for multiple platforms:

| Platform | Architecture | Binary Name |
|----------|-------------|-------------|
| Linux | amd64 | qix-linux-amd64 |
| macOS | amd64 (Intel) | qix-darwin-amd64 |
| macOS | arm64 (M1/M2) | qix-darwin-arm64 |
| Windows | amd64 | qix-windows-amd64.exe |

**Build command:**
```bash
make build-all
```

---

## 📊 Code Statistics

| Metric | Count |
|--------|-------|
| Total files | 13 |
| Go files | 5 |
| Lines of Go code | ~470 |
| Packages | 3 |
| Commands | 4 |
| Supported file types | 40+ |
| Documentation lines | 600+ |

---

## 🔮 Extension Points

### For v2.0 Development

**Easy to add:**
- New commands in `cmd/`
- New utilities in `internal/utils/`
- New network features in `internal/network/`

**Planned additions:**
- `cmd/upload.go` - File upload feature
- `cmd/browse.go` - Directory browsing
- `internal/qrcode/` - QR code generation
- `internal/auth/` - Password protection

---

## 🧪 Testing Strategy

### Current State
- Manual testing recommended
- Build verification via Makefile

### Future (v2.0)
```
qix/
├── cmd/
│   ├── share.go
│   └── share_test.go      ← Unit tests
├── internal/
│   ├── utils/
│   │   ├── utils.go
│   │   └── utils_test.go  ← Unit tests
│   └── network/
│       ├── network.go
│       └── network_test.go ← Unit tests
```

---

## 📦 Dependencies

**Zero external dependencies!**

Uses only Go standard library:
- `net/http` - HTTP server
- `html/template` - HTML templating
- `flag` - CLI flags
- `path/filepath` - File path handling
- `os` - File system operations
- `io` - I/O operations
- `fmt`, `log` - Formatting and logging

---

## 🎯 Design Principles

1. **Simplicity** - Easy to use, easy to understand
2. **Performance** - Fast transfers, low overhead
3. **Zero config** - Works out of the box
4. **Beautiful** - Great UI/UX on all devices
5. **Extensible** - Clean architecture for future growth
6. **Portable** - Single binary, no dependencies

---

This structure provides a solid foundation for v1.0 and makes v2.0 development straightforward!
