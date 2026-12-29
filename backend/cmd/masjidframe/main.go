package main

import (
	"fmt"
	"log"
	"os"

	"github.com/X-Calibre/MasjidFrame/backend/internal/app"
	"github.com/X-Calibre/MasjidFrame/backend/internal/updates"
	"github.com/X-Calibre/MasjidFrame/backend/internal/version"
)

func main() {
	if handleCommandLine(os.Args[1:]) {
		return
	}

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func handleCommandLine(args []string) bool {
	if len(args) == 0 {
		return false
	}

	switch args[0] {
	case "--standalone-update-worker":
		if len(args) != 2 {
			log.Fatal("standalone update worker requires an attempt identifier")
		}
		if err := updates.RunStandaloneWorker(args[1], version.Version); err != nil {
			log.Fatal(err)
		}
		return true
	case "--help", "-h":
		printUsage()
		return true
	case "--version", "-v":
		fmt.Println(version.Version)
		return true
	default:
		return false
	}
}

func printUsage() {
	fmt.Printf(`%s - lightweight internet radio for masājid streams

Usage:
  masjidframe [options]

Options:
  -h, --help       Show this help message and exit
  -v, --version    Show the application version and exit

With no options, MasjidFrame starts the application and HTTP server.
`, version.AppName)
}
