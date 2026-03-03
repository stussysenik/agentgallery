package components

import (
	"math"
	"strings"

	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	brailleGraphWidth  = 40 // braille chars wide
	brailleGraphHeight = 8  // braille chars tall
	braillePixelW      = brailleGraphWidth * 2  // 80 pixels
	braillePixelH      = brailleGraphHeight * 4 // 32 pixels
)

// BrailleGraph displays a scrolling line chart rendered in braille using braille.wasm.
type BrailleGraph struct {
	eng    *engine.Engine
	data   []float64
	time   float32
	width  int
	height int
}

// NewBrailleGraph creates a new BrailleGraph component.
func NewBrailleGraph(eng *engine.Engine) *BrailleGraph {
	return &BrailleGraph{
		eng:    eng,
		data:   make([]float64, braillePixelW),
		width:  brailleGraphWidth,
		height: brailleGraphHeight,
	}
}

func (g *BrailleGraph) Init() tea.Cmd {
	return anim.FPS(30)
}

func (g *BrailleGraph) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		g.time += 0.1

		// Generate new data point: sine + noise
		noise := g.eng.NoiseWave(1, g.time, 2.0)
		noiseVal := float64(0)
		if len(noise) > 0 {
			noiseVal = float64(noise[0]) * 0.3
		}
		newVal := math.Sin(float64(g.time)*0.5) + noiseVal

		// Normalize to [0, 1]
		newVal = (newVal + 1.5) / 3.0

		// Scroll data left and append new point
		g.data = append(g.data[1:], newVal)

		return g, anim.FPS(30)
	}
	return g, nil
}

func (g *BrailleGraph) View() string {
	// Build pixel buffer
	pixels := make([]byte, braillePixelW*braillePixelH)

	for x := 0; x < braillePixelW; x++ {
		if x >= len(g.data) {
			continue
		}

		// Map data value [0,1] to pixel Y coordinate [0, braillePixelH-1]
		// Invert Y: 0 is top
		y := int(g.data[x] * float64(braillePixelH-1))
		if y < 0 {
			y = 0
		}
		if y >= braillePixelH {
			y = braillePixelH - 1
		}
		// Invert so higher values are at the top
		y = (braillePixelH - 1) - y

		// Set pixel
		pixels[y*braillePixelW+x] = 1

		// Also fill a pixel above/below for thicker line
		if y+1 < braillePixelH {
			pixels[(y+1)*braillePixelW+x] = 1
		}
	}

	// Render using braille
	runes := g.eng.BrailleRender(pixels, braillePixelW, braillePixelH)

	style := lipgloss.NewStyle().Foreground(theme.Secondary)

	if runes == nil {
		return style.Render("Loading braille graph...")
	}

	var sb strings.Builder
	cols := braillePixelW / 2
	for row := 0; row < braillePixelH/4; row++ {
		if row > 0 {
			sb.WriteString("\n")
		}
		for col := 0; col < cols; col++ {
			idx := row*cols + col
			if idx < len(runes) {
				sb.WriteRune(runes[idx])
			}
		}
	}

	return style.Render(sb.String())
}

func (g *BrailleGraph) Name() string {
	return "BrailleGraph"
}

func (g *BrailleGraph) Description() string {
	return "Scrolling line chart rendered in braille using braille.wasm"
}

func (g *BrailleGraph) Category() Category {
	return CatData
}
