package components

import (
	"math/rand/v2"
	"strings"

	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// MatrixRain displays falling character columns using waves.wasm noise.
type MatrixRain struct {
	eng     *engine.Engine
	columns [][]rune
	drops   []int
	time    float32
	width   int
	height  int
}

// matrixChars contains the character set for the rain effect.
var matrixChars = []rune("ｱｲｳｴｵ0123456789ABCDEF")

// NewMatrixRain creates a new MatrixRain component.
func NewMatrixRain(eng *engine.Engine) *MatrixRain {
	const w = 35
	const h = 12

	columns := make([][]rune, w)
	for x := 0; x < w; x++ {
		columns[x] = make([]rune, h)
		for y := 0; y < h; y++ {
			// Initialize with random characters based on position
			idx := (x*7 + y*13 + 3) % len(matrixChars)
			columns[x][y] = matrixChars[idx]
		}
	}

	drops := make([]int, w)
	for x := 0; x < w; x++ {
		// Stagger initial drop positions
		drops[x] = (x * 3) % h
	}

	return &MatrixRain{
		eng:     eng,
		columns: columns,
		drops:   drops,
		width:   w,
		height:  h,
	}
}

func (m *MatrixRain) Init() tea.Cmd {
	return anim.FPS(30)
}

func (m *MatrixRain) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		m.time += 0.05

		// Get noise values for per-column speed variation
		noise := m.eng.NoiseWave(m.width, m.time, 1.5)

		for x := 0; x < m.width; x++ {
			// Determine speed from noise (some columns advance faster)
			speed := 1
			if x < len(noise) {
				nv := noise[x]
				if nv > 0.5 {
					speed = 2
				}
				if nv < -0.3 {
					speed = 0 // pause this column briefly
				}
			}

			// Advance drop position
			m.drops[x] += speed
			if m.drops[x] >= m.height {
				m.drops[x] = 0
			}

			// Replace character at drop position with a new random one
			dropY := m.drops[x]
			if dropY >= 0 && dropY < m.height {
				m.columns[x][dropY] = matrixChars[rand.IntN(len(matrixChars))]
			}
		}

		return m, anim.FPS(30)
	}
	return m, nil
}

func (m *MatrixRain) View() string {
	brightStyle := lipgloss.NewStyle().Foreground(theme.BrightTxt).Bold(true)
	headStyle := lipgloss.NewStyle().Foreground(theme.Success).Bold(true)
	bodyStyle := lipgloss.NewStyle().Foreground(theme.Success)
	dimStyle := lipgloss.NewStyle().Foreground(theme.Dim)

	var rows []string

	for y := 0; y < m.height; y++ {
		var row strings.Builder
		for x := 0; x < m.width; x++ {
			ch := string(m.columns[x][y])
			dropY := m.drops[x]

			// Distance from the leading drop character
			dist := dropY - y
			if dist < 0 {
				dist += m.height
			}

			if dist == 0 {
				// Leading character: brightest
				row.WriteString(brightStyle.Render(ch))
			} else if dist <= 2 {
				// Just behind the head: bright green
				row.WriteString(headStyle.Render(ch))
			} else if dist <= 5 {
				// Trail: normal green
				row.WriteString(bodyStyle.Render(ch))
			} else {
				// Far from drop: dim
				row.WriteString(dimStyle.Render(ch))
			}
		}
		rows = append(rows, row.String())
	}

	title := lipgloss.NewStyle().Foreground(theme.BrightTxt).Bold(true).Render("MatrixRain")
	subtitle := lipgloss.NewStyle().Foreground(theme.Muted).Render(" digital rain")

	return title + subtitle + "\n" + strings.Join(rows, "\n")
}

func (m *MatrixRain) Name() string {
	return "MatrixRain"
}

func (m *MatrixRain) Description() string {
	return "Falling character columns using waves.wasm noise"
}

func (m *MatrixRain) Category() Category {
	return CatLayout
}
