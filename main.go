package main

import (
	"context"
	"fmt"
	"os"

	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/gallery"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	ctx := context.Background()

	eng, err := engine.New(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize WASM engine: %v\n", err)
		os.Exit(1)
	}
	defer eng.Close(ctx)

	p := tea.NewProgram(gallery.New(eng), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
