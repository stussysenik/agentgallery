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

const progressBarWidth = 40

// ProgressWave displays a sine-wave modulated progress bar using waves.wasm.
type ProgressWave struct {
	eng      *engine.Engine
	progress float32
	time     float32
}

// NewProgressWave creates a new ProgressWave component.
func NewProgressWave(eng *engine.Engine) *ProgressWave {
	return &ProgressWave{
		eng: eng,
	}
}

func (p *ProgressWave) Init() tea.Cmd {
	return anim.FPS(30)
}

func (p *ProgressWave) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		p.progress += 0.005
		if p.progress >= 1.0 {
			p.progress = 0.0
		}
		p.time += 0.1

		return p, anim.FPS(30)
	}
	return p, nil
}

func (p *ProgressWave) View() string {
	// Get sine samples for wavy fill boundary
	samples := p.eng.SineWave(progressBarWidth, p.time, 3.0, 1.0)

	fillStyle := lipgloss.NewStyle().Foreground(theme.Primary)
	emptyStyle := lipgloss.NewStyle().Foreground(theme.Dim)
	labelStyle := lipgloss.NewStyle().Foreground(theme.Text)

	var sb strings.Builder

	for i := 0; i < progressBarWidth; i++ {
		// Base fill position
		fillPos := p.progress * float32(progressBarWidth)

		// Modulate the fill boundary with sine wave
		wave := float32(0.0)
		if i < len(samples) {
			wave = samples[i] * 1.5 // amplitude of wave effect
		}

		threshold := fillPos + wave

		if float32(i) < threshold {
			sb.WriteString(fillStyle.Render("█"))
		} else {
			sb.WriteString(emptyStyle.Render("░"))
		}
	}

	pct := int(p.progress * 100)
	label := fmt.Sprintf(" %3d%%", pct)

	return sb.String() + labelStyle.Render(label)
}

func (p *ProgressWave) Name() string {
	return "ProgressWave"
}

func (p *ProgressWave) Description() string {
	return "Sine-wave progress bar fill using waves.wasm"
}

func (p *ProgressWave) Category() Category {
	return CatStatus
}
