package main

import (
	"fmt"
	"os"

	"github.com/Bloby22/andtls/internal/app"
	"github.com/Bloby22/andtls/internal/ui"
)

// Build metadata, injected via -ldflags
// "-X main.Version=... -X main.Commit=... -X main.BuildDate=..."
// by the Makefile, build.sh and scripts/release.sh.
// Defaults match the current release (VERSION in the Makefile).
var (
	Version   = "1.0.0"
	Commit    = "unknown"
	BuildDate = "unknown"
)

func main() {
	// Show the real build version in the TUI header instead of the
	// hardcoded fallback in internal/ui.
	ui.AppVersion = Version

	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
