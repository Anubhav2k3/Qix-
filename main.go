package main

import (
	"fmt"
	"os"

	"qix/cmd"
)

const version = "1.0.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "share":
		cmd.Share(os.Args[2:])
	case "start":
		cmd.Start(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("Qix v%s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Printf("❌ Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`
╔════════════════════════════════════════════════════════════╗
║                    Qix - Quick File Share                  ║
║                         v1.0.0                             ║
╚════════════════════════════════════════════════════════════╝

📖 USAGE:
    qix <command> [options]

🚀 COMMANDS:
    share <file>        Share a specific file
    start               Start interactive mode (coming soon)
    version             Show version information
    help                Show this help message

📁 SHARE COMMAND:
    qix share <file-path> [options]
    
    Options:
      -port <number>    Port to run server on (default: 8080)
      -host <ip>        Host IP to bind to (default: auto-detect)
      
    Examples:
      qix share document.pdf
      qix share /path/to/video.mp4 -port 9000
      qix share ~/Downloads/photo.jpg

🔮 START COMMAND:
    qix start [options]
    
    Start an interactive session to share multiple files
    (Feature coming in next version)

💡 TIPS:
    • Make sure your phone and laptop are on the same WiFi
    • Use Ctrl+C to stop the server
    • Check firewall settings if connection fails

📚 For more information, visit: https://github.com/yourusername/qix
`)
}
