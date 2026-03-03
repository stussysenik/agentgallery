package components

import (
	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var glitchSymbols = []rune("░▒▓█╔╗╚╝║═")

// GlitchText applies random unicode glitch bursts to text using waves.wasm noise.
type GlitchText struct {
	eng  *engine.Engine
	text string
	time float32
}

// NewGlitchText creates a new GlitchText component.
func NewGlitchText(eng *engine.Engine) *GlitchText {
	return &GlitchText{
		eng:  eng,
		text: "NEURAL NETWORK INITIALIZED",
	}
}

func (g *GlitchText) Init() tea.Cmd {
	return anim.FPS(30)
}

func (g *GlitchText) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		g.time += 0.05
		return g, anim.FPS(30)
	}
	return g, nil
}

func (g *GlitchText) View() string {
	runes := []rune(g.text)
	noise := g.eng.NoiseWave(len(runes), g.time, 1.0)

	result := make([]rune, len(runes))
	for i, ch := range runes {
		if i < len(noise) && noise[i] > 0.6 {
			// Glitch this character
			idx := int(noise[i]*100) % len(glitchSymbols)
			result[i] = glitchSymbols[idx]
		} else {
			result[i] = ch
		}
	}

	style := lipgloss.NewStyle().Foreground(theme.Secondary).Bold(true)
	return style.Render(string(result))
}

func (g *GlitchText) Name() string {
	return "GlitchText"
}

func (g *GlitchText) Description() string {
	return "Random unicode glitch bursts using waves.wasm noise"
}

func (g *GlitchText) Category() Category {
	return CatStreaming
}
