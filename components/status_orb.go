package components

import (
	"fmt"

	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var orbStatuses = []string{"Connected", "Processing", "Syncing", "Idle"}

// StatusOrb displays a pulsating colored circle using waves.wasm sine.
type StatusOrb struct {
	eng    *engine.Engine
	time   float32
	status string
	tick   int
}

// NewStatusOrb creates a new StatusOrb component.
func NewStatusOrb(eng *engine.Engine) *StatusOrb {
	return &StatusOrb{
		eng:    eng,
		status: orbStatuses[0],
	}
}

func (o *StatusOrb) Init() tea.Cmd {
	return anim.FPS(30)
}

func (o *StatusOrb) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		o.tick++
		o.time += 0.1

		// Cycle through statuses every ~120 ticks
		if o.tick%120 == 0 {
			idx := (o.tick / 120) % len(orbStatuses)
			o.status = orbStatuses[idx]
		}

		return o, anim.FPS(30)
	}
	return o, nil
}

func (o *StatusOrb) View() string {
	// Get sine value for pulse intensity
	samples := o.eng.SineWave(1, o.time, 2.0, 1.0)

	pulse := float32(0.5)
	if len(samples) > 0 {
		// Normalize sine from [-1,1] to [0,1]
		pulse = (samples[0] + 1.0) / 2.0
	}

	// Map pulse to brightness: interpolate between dim and bright color
	// Use a hex color with varying brightness
	r := int(100 + pulse*155)
	g := int(180 + pulse*75)
	b := int(100 + pulse*50)

	orbColor := lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b))
	orbStyle := lipgloss.NewStyle().Foreground(orbColor).Bold(true)
	textStyle := lipgloss.NewStyle().Foreground(theme.Text)

	return orbStyle.Render("●") + textStyle.Render(" "+o.status)
}

func (o *StatusOrb) Name() string {
	return "StatusOrb"
}

func (o *StatusOrb) Description() string {
	return "Pulsating colored circle using waves.wasm sine"
}

func (o *StatusOrb) Category() Category {
	return CatStatus
}
