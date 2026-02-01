package utils

import (
	"fmt"
	"path/filepath"
	"strings"
)

// FormatBytes converts bytes to human-readable format
func FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// GetFileIcon returns an emoji icon based on file extension
func GetFileIcon(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))

	iconMap := map[string]string{
		// Documents
		".pdf":  "📕",
		".doc":  "📘",
		".docx": "📘",
		".txt":  "📄",
		".md":   "📝",
		".rtf":  "📄",

		// Spreadsheets
		".xls":  "📊",
		".xlsx": "📊",
		".csv":  "📊",

		// Presentations
		".ppt":  "📊",
		".pptx": "📊",

		// Images
		".jpg":  "🖼️",
		".jpeg": "🖼️",
		".png":  "🖼️",
		".gif":  "🖼️",
		".bmp":  "🖼️",
		".svg":  "🖼️",
		".webp": "🖼️",
		".ico":  "🖼️",

		// Videos
		".mp4":  "🎬",
		".avi":  "🎬",
		".mkv":  "🎬",
		".mov":  "🎬",
		".wmv":  "🎬",
		".flv":  "🎬",
		".webm": "🎬",

		// Audio
		".mp3":  "🎵",
		".wav":  "🎵",
		".flac": "🎵",
		".aac":  "🎵",
		".ogg":  "🎵",
		".m4a":  "🎵",

		// Archives
		".zip": "📦",
		".rar": "📦",
		".7z":  "📦",
		".tar": "📦",
		".gz":  "📦",

		// Code
		".go":   "💻",
		".py":   "💻",
		".js":   "💻",
		".ts":   "💻",
		".java": "💻",
		".cpp":  "💻",
		".c":    "💻",
		".rs":   "💻",
		".php":  "💻",
		".rb":   "💻",
		".html": "🌐",
		".css":  "🎨",
		".json": "📋",
		".xml":  "📋",
		".yaml": "📋",
		".yml":  "📋",

		// Executables
		".exe": "⚙️",
		".app": "⚙️",
		".dmg": "💿",
		".iso": "💿",

		// Fonts
		".ttf":  "🔤",
		".otf":  "🔤",
		".woff": "🔤",
	}

	if icon, ok := iconMap[ext]; ok {
		return icon
	}

	return "📄" // Default icon
}

// GetFileType returns a human-readable file type
func GetFileType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))

	typeMap := map[string]string{
		".pdf":  "PDF Document",
		".doc":  "Word Document",
		".docx": "Word Document",
		".txt":  "Text File",
		".jpg":  "JPEG Image",
		".jpeg": "JPEG Image",
		".png":  "PNG Image",
		".gif":  "GIF Image",
		".mp4":  "MP4 Video",
		".mp3":  "MP3 Audio",
		".zip":  "ZIP Archive",
		".go":   "Go Source Code",
		".py":   "Python Script",
		".js":   "JavaScript File",
	}

	if fileType, ok := typeMap[ext]; ok {
		return fileType
	}

	if ext != "" {
		return strings.ToUpper(ext[1:]) + " File"
	}

	return "File"
}
