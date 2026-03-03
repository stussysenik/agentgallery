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

// AgentSwarm displays agent dots with random walk using particles.wasm.
type AgentSwarm struct {
	eng    *engine.Engine
	agents []engine.Particle
	names  []string
}

// NewAgentSwarm creates a new AgentSwarm component.
func NewAgentSwarm(eng *engine.Engine) *AgentSwarm {
	names := []string{"Scout", "Planner", "Coder", "Tester", "Builder", "Reviewer", "Deployer", "Monitor"}
	agents := make([]engine.Particle, len(names))

	// Deterministic initial positions spread across the grid
	for i := range agents {
		// Spread agents across a 35x12 grid
		agents[i] = engine.Particle{
			X:  float32(4 + (i*4)%28),
			Y:  float32(2 + (i*3)%8),
			VX: float32((i%3 - 1)) * 0.5,
			VY: float32(((i+1)%3 - 1)) * 0.3,
		}
	}

	return &AgentSwarm{
		eng:    eng,
		agents: agents,
		names:  names,
	}
}

func (a *AgentSwarm) Init() tea.Cmd {
	return anim.FPS(30)
}

func (a *AgentSwarm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		a.eng.ParticlesUpdate(a.agents, 0.1, 0.5, 35, 12)
		return a, anim.FPS(30)
	}
	return a, nil
}

func (a *AgentSwarm) View() string {
	const gridW = 35
	const gridH = 12

	// Agent colors cycling through theme colors
	colors := []lipgloss.Color{
		theme.Primary, theme.Secondary, theme.Accent, theme.Success,
		theme.Warning, theme.Error, theme.CatStreaming, theme.CatData,
	}

	// Build grid
	grid := make([][]string, gridH)
	for y := 0; y < gridH; y++ {
		grid[y] = make([]string, gridW)
		for x := 0; x < gridW; x++ {
			grid[y][x] = " "
		}
	}

	// Place agents
	for i, agent := range a.agents {
		x := int(agent.X)
		y := int(agent.Y)
		if x < 0 {
			x = 0
		}
		if x >= gridW {
			x = gridW - 1
		}
		if y < 0 {
			y = 0
		}
		if y >= gridH {
			y = gridH - 1
		}

		colorIdx := i % len(colors)
		dotStyle := lipgloss.NewStyle().Foreground(colors[colorIdx])
		grid[y][x] = dotStyle.Render("\u2022") // bullet dot

		// Place name label near the dot (to the right if space)
		label := a.names[i]
		labelStyle := lipgloss.NewStyle().Foreground(colors[colorIdx])
		startX := x + 1
		for ci, ch := range label {
			lx := startX + ci
			if lx < gridW {
				grid[y][lx] = labelStyle.Render(string(ch))
			}
		}
	}

	// Render grid
	var lines []string
	for y := 0; y < gridH; y++ {
		lines = append(lines, strings.Join(grid[y], ""))
	}

	title := lipgloss.NewStyle().Foreground(theme.BrightTxt).Bold(true).Render("AgentSwarm")
	subtitle := lipgloss.NewStyle().Foreground(theme.Muted).Render(
		fmt.Sprintf(" %d agents", len(a.agents)),
	)

	return title + subtitle + "\n" + strings.Join(lines, "\n")
}

func (a *AgentSwarm) Name() string {
	return "AgentSwarm"
}

func (a *AgentSwarm) Description() string {
	return "Agent dots with random walk using particles.wasm"
}

func (a *AgentSwarm) Category() Category {
	return CatAgent
}
