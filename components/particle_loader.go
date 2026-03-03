package components

import (
	"math/rand"
	"strings"

	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	particleGridW = 30
	particleGridH = 10
)

// ParticleLoader displays particles swirling into position using particles.wasm.
type ParticleLoader struct {
	eng       *engine.Engine
	particles []engine.Particle
	tick      int
}

// NewParticleLoader creates a new ParticleLoader component.
func NewParticleLoader(eng *engine.Engine) *ParticleLoader {
	particles := make([]engine.Particle, 12)
	for i := range particles {
		particles[i] = engine.Particle{
			X:  rand.Float32() * particleGridW,
			Y:  rand.Float32() * particleGridH,
			VX: (rand.Float32() - 0.5) * 10.0,
			VY: (rand.Float32() - 0.5) * 10.0,
		}
	}

	return &ParticleLoader{
		eng:       eng,
		particles: particles,
	}
}

func (p *ParticleLoader) Init() tea.Cmd {
	return anim.FPS(30)
}

func (p *ParticleLoader) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		p.tick++
		p.eng.ParticlesUpdate(p.particles, 0.05, 2.0, particleGridW, particleGridH)
		return p, anim.FPS(30)
	}
	return p, nil
}

func (p *ParticleLoader) View() string {
	// Render particles on a character grid
	grid := make([][]rune, particleGridH)
	for y := range grid {
		grid[y] = make([]rune, particleGridW)
		for x := range grid[y] {
			grid[y][x] = ' '
		}
	}

	// Place particles
	for _, pt := range p.particles {
		x := int(pt.X)
		y := int(pt.Y)
		if x >= 0 && x < particleGridW && y >= 0 && y < particleGridH {
			grid[y][x] = '●'
		}
	}

	particleStyle := lipgloss.NewStyle().Foreground(theme.Accent)
	bgStyle := lipgloss.NewStyle().Foreground(theme.Dim)

	var sb strings.Builder
	for y := 0; y < particleGridH; y++ {
		if y > 0 {
			sb.WriteString("\n")
		}
		for x := 0; x < particleGridW; x++ {
			ch := grid[y][x]
			if ch == '●' {
				sb.WriteString(particleStyle.Render(string(ch)))
			} else {
				sb.WriteString(bgStyle.Render("·"))
			}
		}
	}

	return sb.String()
}

func (p *ParticleLoader) Name() string {
	return "ParticleLoader"
}

func (p *ParticleLoader) Description() string {
	return "Particles swirling into position using particles.wasm"
}

func (p *ParticleLoader) Category() Category {
	return CatStatus
}
