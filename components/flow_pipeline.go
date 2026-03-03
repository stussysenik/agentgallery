package components

import (
	"fmt"
	"strings"

	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// FlowPipeline displays arrows flowing through a pipeline using particles.wasm.
type FlowPipeline struct {
	eng       *engine.Engine
	particles []engine.Particle
	stages    []string
	tick      int
}

// NewFlowPipeline creates a new FlowPipeline component.
func NewFlowPipeline(eng *engine.Engine) *FlowPipeline {
	stages := []string{"Input", "Process", "Output"}

	// Create particles that flow left to right
	particles := make([]engine.Particle, 6)
	for i := range particles {
		particles[i] = engine.Particle{
			X:  float32(i * 5),
			Y:  float32(3 + (i%3 - 1)),
			VX: float32(1.0 + float32(i%3)*0.3),
			VY: 0,
		}
	}

	return &FlowPipeline{
		eng:       eng,
		particles: particles,
		stages:    stages,
	}
}

func (f *FlowPipeline) Init() tea.Cmd {
	return anim.FPS(30)
}

func (f *FlowPipeline) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		f.tick++

		// Update particles: no gravity, constrained to pipeline height
		f.eng.ParticlesUpdate(f.particles, 0.1, 0.0, 35, 7)

		// When particle exits right, respawn at left
		for i := range f.particles {
			if f.particles[i].X >= 34 {
				f.particles[i].X = 0
				f.particles[i].VX = float32(1.0 + float32(i%3)*0.3)
			}
			// Keep particles in the middle band
			if f.particles[i].Y < 1 {
				f.particles[i].Y = 1
				f.particles[i].VY = 0
			}
			if f.particles[i].Y > 5 {
				f.particles[i].Y = 5
				f.particles[i].VY = 0
			}
		}

		return f, anim.FPS(30)
	}
	return f, nil
}

func (f *FlowPipeline) View() string {
	const width = 35
	const height = 7

	stageStyle := lipgloss.NewStyle().Foreground(theme.Secondary).Bold(true)
	arrowStyle := lipgloss.NewStyle().Foreground(theme.Muted)
	particleStyle := lipgloss.NewStyle().Foreground(theme.Accent)

	// Stage positions: divide width into 3 sections
	// Each stage box is about 9 chars wide, with gaps between
	stagePositions := []int{1, 13, 25} // x positions for stage labels
	stageWidth := 9

	// Build the grid
	grid := make([][]string, height)
	for y := 0; y < height; y++ {
		grid[y] = make([]string, width)
		for x := 0; x < width; x++ {
			grid[y][x] = " "
		}
	}

	// Draw stage boxes at row 0 and row 2
	for si, sx := range stagePositions {
		label := f.stages[si]
		// Top border
		topBorder := "\u250C" + strings.Repeat("\u2500", stageWidth-2) + "\u2510"
		for ci, ch := range topBorder {
			if sx+ci < width {
				grid[0][sx+ci] = stageStyle.Render(string(ch))
			}
		}
		// Label row
		padded := fmt.Sprintf("\u2502%-*s\u2502", stageWidth-2, label)
		for ci, ch := range padded {
			if sx+ci < width {
				grid[1][sx+ci] = stageStyle.Render(string(ch))
			}
		}
		// Bottom border
		botBorder := "\u2514" + strings.Repeat("\u2500", stageWidth-2) + "\u2518"
		for ci, ch := range botBorder {
			if sx+ci < width {
				grid[2][sx+ci] = stageStyle.Render(string(ch))
			}
		}
	}

	// Draw arrows between stages
	arrowPositions := []int{10, 22}
	for _, ax := range arrowPositions {
		if ax+2 < width {
			grid[1][ax] = arrowStyle.Render("\u2500")
			grid[1][ax+1] = arrowStyle.Render("\u25B6")
			grid[1][ax+2] = arrowStyle.Render("\u2500")
		}
	}

	// Draw particles below the stage boxes
	for _, p := range f.particles {
		x := int(p.X)
		y := int(p.Y) + 3 // offset below boxes
		if x >= 0 && x < width && y >= 0 && y < height {
			grid[y][x] = particleStyle.Render("\u25CF") // filled circle
		}
	}

	// Render grid
	var lines []string
	for y := 0; y < height; y++ {
		lines = append(lines, strings.Join(grid[y], ""))
	}

	title := lipgloss.NewStyle().Foreground(theme.BrightTxt).Bold(true).Render("FlowPipeline")
	subtitle := lipgloss.NewStyle().Foreground(theme.Muted).Render(
		fmt.Sprintf(" tick=%d", f.tick),
	)

	return title + subtitle + "\n" + strings.Join(lines, "\n")
}

func (f *FlowPipeline) Name() string {
	return "FlowPipeline"
}

func (f *FlowPipeline) Description() string {
	return "Arrows flowing through a pipeline using particles.wasm"
}

func (f *FlowPipeline) Category() Category {
	return CatAgent
}
