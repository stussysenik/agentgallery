package components

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	waveformBarCount  = 16
	waveformMaxHeight = 8
)

// barColors provides distinct colors for each bar.
var barColors = []lipgloss.Color{
	theme.Primary,
	theme.Secondary,
	theme.Accent,
	theme.Success,
	theme.Warning,
	theme.Error,
	theme.CatStreaming,
	theme.CatStatus,
	theme.CatData,
	theme.CatAgent,
	theme.CatLayout,
	theme.Primary,
	theme.Secondary,
	theme.Accent,
	theme.Success,
	theme.Warning,
}

// WaveformBar displays spring-animated equalizer bars using springs.wasm.
type WaveformBar struct {
	eng        *engine.Engine
	bars       int
	heights    []float32
	velocities []float32
	targets    []float32
	tick       int
}

// NewWaveformBar creates a new WaveformBar component.
func NewWaveformBar(eng *engine.Engine) *WaveformBar {
	heights := make([]float32, waveformBarCount)
	velocities := make([]float32, waveformBarCount)
	targets := make([]float32, waveformBarCount)

	for i := range targets {
		targets[i] = rand.Float32() * waveformMaxHeight
	}

	return &WaveformBar{
		eng:        eng,
		bars:       waveformBarCount,
		heights:    heights,
		velocities: velocities,
		targets:    targets,
	}
}

func (w *WaveformBar) Init() tea.Cmd {
	return anim.FPS(30)
}

func (w *WaveformBar) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		w.tick++

		// Set new random targets every ~10 ticks
		if w.tick%10 == 0 {
			for i := range w.targets {
				w.targets[i] = rand.Float32() * waveformMaxHeight
			}
		}

		// Update each bar using spring physics
		for i := 0; i < w.bars; i++ {
			newPos, newVel := w.eng.SpringUpdate(
				w.heights[i],
				w.velocities[i],
				w.targets[i],
				0.016, // dt
				6.0,   // frequency
				0.7,   // damping
			)
			w.heights[i] = newPos
			w.velocities[i] = newVel
		}

		return w, anim.FPS(30)
	}
	return w, nil
}

func (w *WaveformBar) View() string {
	// Render vertical bars from top to bottom
	var sb strings.Builder

	for row := waveformMaxHeight; row >= 1; row-- {
		if row < waveformMaxHeight {
			sb.WriteString("\n")
		}
		for i := 0; i < w.bars; i++ {
			h := int(w.heights[i])
			if h < 0 {
				h = 0
			}

			colorIdx := i % len(barColors)
			barStyle := lipgloss.NewStyle().Foreground(barColors[colorIdx])

			if h >= row {
				sb.WriteString(barStyle.Render("█"))
			} else {
				sb.WriteString(" ")
			}

			// Add spacing between bars
			if i < w.bars-1 {
				sb.WriteString(" ")
			}
		}
	}

	labelStyle := lipgloss.NewStyle().Foreground(theme.Muted)
	sb.WriteString("\n")
	sb.WriteString(labelStyle.Render(fmt.Sprintf("%d bars • spring-animated", w.bars)))

	return sb.String()
}

func (w *WaveformBar) Name() string {
	return "WaveformBar"
}

func (w *WaveformBar) Description() string {
	return "Spring-animated equalizer bars using springs.wasm"
}

func (w *WaveformBar) Category() Category {
	return CatData
}
