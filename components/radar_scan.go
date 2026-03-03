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

// RadarScan displays a rotating radar sweep using waves.wasm + braille.wasm.
type RadarScan struct {
	eng   *engine.Engine
	angle float32
	time  float32
}

// NewRadarScan creates a new RadarScan component.
func NewRadarScan(eng *engine.Engine) *RadarScan {
	return &RadarScan{
		eng: eng,
	}
}

func (r *RadarScan) Init() tea.Cmd {
	return anim.FPS(30)
}

func (r *RadarScan) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		r.angle += 0.05
		r.time += 0.033
		if r.angle > 2*math.Pi {
			r.angle -= 2 * math.Pi
		}
		return r, anim.FPS(30)
	}
	return r, nil
}

func (r *RadarScan) View() string {
	// 20x20 pixel area -> 10 cols x 5 rows of braille chars
	const pixW = 20
	const pixH = 20
	const centerX = pixW / 2
	const centerY = pixH / 2

	pixels := make([]byte, pixW*pixH)

	// Draw sweep line from center at current angle
	lineLen := 9.0
	for i := 0.0; i < lineLen; i += 0.5 {
		px := float64(centerX) + i*math.Cos(float64(r.angle))
		py := float64(centerY) + i*math.Sin(float64(r.angle))
		ix, iy := int(px), int(py)
		if ix >= 0 && ix < pixW && iy >= 0 && iy < pixH {
			pixels[iy*pixW+ix] = 1
		}
	}

	// Draw some static blips at fixed positions based on noise
	noise := r.eng.NoiseWave(8, r.time, 2.0)
	blips := [][2]int{
		{14, 5}, {6, 14}, {16, 16}, {3, 8},
		{12, 12}, {8, 3}, {17, 10}, {4, 17},
	}
	for i, b := range blips {
		if i < len(noise) && noise[i] > 0.3 {
			if b[0] >= 0 && b[0] < pixW && b[1] >= 0 && b[1] < pixH {
				pixels[b[1]*pixW+b[0]] = 1
			}
		}
	}

	// Draw center dot
	pixels[centerY*pixW+centerX] = 1

	runes := r.eng.BrailleRender(pixels, pixW, pixH)

	// Render braille characters into rows
	cols := pixW / 2
	rows := pixH / 4

	radarStyle := lipgloss.NewStyle().Foreground(theme.Success)
	var lines []string
	for row := 0; row < rows; row++ {
		var line strings.Builder
		for col := 0; col < cols; col++ {
			idx := row*cols + col
			if idx < len(runes) {
				line.WriteString(radarStyle.Render(string(runes[idx])))
			} else {
				line.WriteString(" ")
			}
		}
		lines = append(lines, line.String())
	}

	title := lipgloss.NewStyle().Foreground(theme.BrightTxt).Bold(true).Render("RadarScan")
	subtitle := lipgloss.NewStyle().Foreground(theme.Muted).Render(" sweep")

	return title + subtitle + "\n" + strings.Join(lines, "\n")
}

func (r *RadarScan) Name() string {
	return "RadarScan"
}

func (r *RadarScan) Description() string {
	return "Rotating radar sweep using waves.wasm + braille.wasm"
}

func (r *RadarScan) Category() Category {
	return CatData
}
