package cmd

import (
	"flag"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"qix/internal/network"
	"qix/internal/utils"
)

const htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Qix - File Share</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background: linear-gradient(135deg, #6366f1 0%, #8b5cf6 50%, #d946ef 100%);
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 20px;
        }
        .container {
            background: white;
            border-radius: 24px;
            box-shadow: 0 25px 50px -12px rgba(0,0,0,0.25);
            padding: 48px;
            max-width: 500px;
            width: 100%;
            animation: slideUp 0.4s ease-out;
        }
        @keyframes slideUp {
            from { opacity: 0; transform: translateY(20px); }
            to { opacity: 1; transform: translateY(0); }
        }
        .logo {
            text-align: center;
            margin-bottom: 24px;
        }
        .logo-text {
            font-size: 36px;
            font-weight: 800;
            background: linear-gradient(135deg, #6366f1 0%, #8b5cf6 50%, #d946ef 100%);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            background-clip: text;
        }
        h1 {
            color: #1f2937;
            margin-bottom: 8px;
            font-size: 24px;
            text-align: center;
        }
        .subtitle {
            text-align: center;
            color: #6b7280;
            font-size: 14px;
            margin-bottom: 32px;
        }
        .file-info {
            background: linear-gradient(135deg, #f3f4f6 0%, #e5e7eb 100%);
            border-radius: 16px;
            padding: 24px;
            margin: 24px 0;
            border: 2px solid #e5e7eb;
        }
        .file-icon {
            text-align: center;
            font-size: 48px;
            margin-bottom: 12px;
        }
        .file-name {
            font-size: 18px;
            font-weight: 600;
            color: #1f2937;
            word-break: break-all;
            margin-bottom: 8px;
            text-align: center;
        }
        .file-size {
            color: #6b7280;
            font-size: 14px;
            text-align: center;
        }
        .download-btn {
            background: linear-gradient(135deg, #6366f1 0%, #8b5cf6 50%, #d946ef 100%);
            color: white;
            border: none;
            padding: 18px 32px;
            font-size: 18px;
            border-radius: 16px;
            cursor: pointer;
            width: 100%;
            font-weight: 600;
            transition: all 0.3s ease;
            text-decoration: none;
            display: block;
            text-align: center;
            box-shadow: 0 10px 25px -5px rgba(99, 102, 241, 0.4);
        }
        .download-btn:hover {
            transform: translateY(-2px);
            box-shadow: 0 20px 35px -5px rgba(99, 102, 241, 0.5);
        }
        .download-btn:active {
            transform: translateY(0);
        }
        .footer {
            margin-top: 24px;
            text-align: center;
            color: #9ca3af;
            font-size: 13px;
        }
        .powered-by {
            margin-top: 8px;
            font-weight: 600;
            background: linear-gradient(135deg, #6366f1 0%, #8b5cf6 50%, #d946ef 100%);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            background-clip: text;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="logo">
            <div class="logo-text">Qix</div>
        </div>
        <h1>📁 Your File is Ready</h1>
        <div class="subtitle">Download securely from your laptop</div>
        <div class="file-info">
            <div class="file-icon">{{.FileIcon}}</div>
            <div class="file-name">{{.FileName}}</div>
            <div class="file-size">{{.FileSize}}</div>
        </div>
        <a href="/download" class="download-btn">⬇️ Download Now</a>
        <div class="footer">
            Shared via your local network
            <div class="powered-by">Powered by Qix</div>
        </div>
    </div>
</body>
</html>
`

type PageData struct {
	FileName string
	FileSize string
	FileIcon string
}

var (
	filePath string
	port     string
	host     string
)

func Share(args []string) {
	fs := flag.NewFlagSet("share", flag.ExitOnError)
	fs.StringVar(&port, "port", "8080", "Port to run the server on")
	fs.StringVar(&host, "host", "", "Host IP to bind to (auto-detect if empty)")
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Println("❌ Error: No file specified")
		fmt.Println("\nUsage:")
		fmt.Println("  qix share <file-path> [options]")
		fmt.Println("\nOptions:")
		fmt.Println("  -port <number>    Port to run server on (default: 8080)")
		fmt.Println("  -host <ip>        Host IP to bind to (default: auto-detect)")
		fmt.Println("\nExamples:")
		fmt.Println("  qix share document.pdf")
		fmt.Println("  qix share -port 9000 video.mp4")
		fmt.Println("  qix share ~/Downloads/photo.jpg -port 8000")
		os.Exit(1)
	}

	filePath = fs.Arg(0)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		log.Fatalf("❌ File not found: %s", filePath)
	}

	// Get absolute path
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		log.Fatalf("❌ Error resolving file path: %v", err)
	}
	filePath = absPath

	// Get file info
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		log.Fatalf("❌ Error reading file: %v", err)
	}

	// Get local IP
	var localIP string
	if host != "" {
		localIP = host
	} else {
		localIP, err = network.GetLocalIP()
		if err != nil {
			log.Printf("⚠️  Warning: Could not determine local IP: %v", err)
			localIP = "localhost"
		}
	}

	// Setup HTTP handlers
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/download", downloadHandler)

	// Print startup information
	printServerInfo(fileInfo, localIP)

	// Start server
	addr := fmt.Sprintf(":%s", port)
	log.Printf("🚀 Server listening on port %s...\n", port)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("❌ Server error: %v", err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	tmpl, err := template.New("page").Parse(htmlTemplate)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	data := PageData{
		FileName: filepath.Base(filePath),
		FileSize: utils.FormatBytes(fileInfo.Size()),
		FileIcon: utils.GetFileIcon(filePath),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl.Execute(w, data)
}

func downloadHandler(w http.ResponseWriter, r *http.Request) {
	file, err := os.Open(filePath)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		log.Printf("Error opening file: %v", err)
		return
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		http.Error(w, "Error reading file", http.StatusInternalServerError)
		return
	}

	fileName := filepath.Base(filePath)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", fileInfo.Size()))

	log.Printf("📤 Download started: %s (%s)", fileName, utils.FormatBytes(fileInfo.Size()))

	startTime := time.Now()
	bytesWritten, err := io.Copy(w, file)
	duration := time.Since(startTime)

	if err != nil {
		log.Printf("❌ Download interrupted: %v", err)
		return
	}

	speed := float64(bytesWritten) / duration.Seconds() / 1024 / 1024
	log.Printf("✅ Download completed: %s in %.2fs (%.2f MB/s)",
		utils.FormatBytes(bytesWritten), duration.Seconds(), speed)
}

func printServerInfo(fileInfo os.FileInfo, localIP string) {
	fmt.Println()
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                  🚀 Qix Server Started                     ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Printf("📄 File: %s\n", filepath.Base(filePath))
	fmt.Printf("📊 Size: %s\n", utils.FormatBytes(fileInfo.Size()))
	fmt.Printf("📁 Path: %s\n", filePath)
	fmt.Println()
	fmt.Println("🌐 Access URLs:")
	fmt.Printf("   Local:    http://localhost:%s\n", port)
	fmt.Printf("   Network:  http://%s:%s\n", localIP, port)
	fmt.Println()
	fmt.Println("📱 On your phone:")
	fmt.Printf("   Open browser and go to: http://%s:%s\n", localIP, port)
	fmt.Println()
	fmt.Println("💡 Tips:")
	fmt.Println("   • Ensure both devices are on the same WiFi network")
	fmt.Println("   • Press Ctrl+C to stop the server")
	fmt.Println("   • Check firewall if connection fails")
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println()
}
