# 🚀 Qix - Quick Start Guide

Get started with Qix in under 60 seconds!

---

## ⚡ Installation

```bash
# Clone and build
git clone https://github.com/yourusername/qix.git
cd qix
go build -o qix

# Optional: Install globally
sudo mv qix /usr/local/bin/
```

Or use the Makefile:
```bash
make build
# or
make install
```

---

## 🎯 Basic Usage

### Share a File

```bash
qix share document.pdf
```

You'll see:
```
╔════════════════════════════════════════════════════════════╗
║                  🚀 Qix Server Started                     ║
╚════════════════════════════════════════════════════════════╝

📄 File: document.pdf
📊 Size: 2.5 MB

🌐 Access URLs:
   Network:  http://192.168.1.100:8080

📱 On your phone:
   Open browser and go to: http://192.168.1.100:8080
```

### On Your Phone

1. Open browser
2. Type the URL (e.g., `http://192.168.1.100:8080`)
3. Click "Download Now"
4. Done! 🎉

---

## 💡 Common Commands

### Share with Custom Port
```bash
qix share video.mp4 -port 9000
```

### Share from Downloads Folder
```bash
qix share ~/Downloads/presentation.pptx
```

### Specify Host IP
```bash
qix share file.pdf -host 192.168.1.50
```

### Check Version
```bash
qix version
```

### Get Help
```bash
qix help
```

---

## 🔧 Quick Troubleshooting

**Can't connect?**
- Check WiFi (same network for both devices)
- Try different port: `qix share file.pdf -port 9000`
- Check firewall settings

**File not found?**
- Use full path: `qix share /full/path/to/file.pdf`
- Check file exists: `ls -l yourfile.pdf`

**Port in use?**
- Use different port: `qix share file.pdf -port 9001`

---

## 📚 Next Steps

- Read the [full README](README.md) for advanced features
- Check out the [roadmap](README.md#-roadmap-to-v20) for upcoming features
- Star the repo if you find it useful! ⭐

---

**That's it!** You're ready to share files with Qix! 🚀

Simple. Fast. Beautiful.
