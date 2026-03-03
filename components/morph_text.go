package components

import (
	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// MorphText morphs characters between two strings using morph.wasm.
type MorphText struct {
	eng     *engine.Engine
	src     string
	dst     string
	step    float32
	forward bool
}

// NewMorphText creates a new MorphText component.
func NewMorphText(eng *engine.Engine) *MorphText {
	return &MorphText{
		eng:     eng,
		src:     "Hello, World!",
		dst:     "Agent Gallery",
		step:    0.0,
		forward: true,
	}
}

func (m *MorphText) Init() tea.Cmd {
	return anim.FPS(30)
}

func (m *MorphText) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		if m.forward {
			m.step += 0.02
			if m.step >= 1.0 {
				m.step = 1.0
				m.forward = false
			}
		} else {
			m.step -= 0.02
			if m.step <= 0.0 {
				m.step = 0.0
				m.forward = true
			}
		}

		return m, anim.FPS(30)
	}
	return m, nil
}

func (m *MorphText) View() string {
	runes := m.eng.MorphCompute(m.src, m.dst, m.step)
	if runes == nil {
		return m.src
	}

	style := lipgloss.NewStyle().Foreground(theme.Primary)
	return style.Render(string(runes))
}

func (m *MorphText) Name() string {
	return "MorphText"
}

func (m *MorphText) Description() string {
	return "Characters morph between two strings using morph.wasm"
}

func (m *MorphText) Category() Category {
	return CatStreaming
}
