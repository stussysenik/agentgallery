package components

import (
	"strings"

	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ConstellationMap displays stars with spring-physics positions using springs.wasm + particles.wasm.
type ConstellationMap struct {
	eng         *engine.Engine
	stars       []engine.Particle
	connections [][2]int
	springPos   []float32
	springVel   []float32
}

// NewConstellation creates a new ConstellationMap component.
func NewConstellation(eng *engine.Engine) *ConstellationMap {
	// 8 stars with deterministic positions
	stars := []engine.Particle{
		{X: 5, Y: 2, VX: 0, VY: 0},
		{X: 12, Y: 1, VX: 0, VY: 0},
		{X: 20, Y: 3, VX: 0, VY: 0},
		{X: 28, Y: 2, VX: 0, VY: 0},
		{X: 8, Y: 7, VX: 0, VY: 0},
		{X: 16, Y: 9, VX: 0, VY: 0},
		{X: 24, Y: 8, VX: 0, VY: 0},
		{X: 30, Y: 10, VX: 0, VY: 0},
	}

	// Connections between nearby stars
	connections := [][2]int{
		{0, 1}, {1, 2}, {2, 3},
		{0, 4}, {4, 5}, {5, 6}, {6, 3},
		{1, 5}, {2, 6}, {6, 7},
	}

	// Spring positions for wobble (x-offset for each star)
	springPos := make([]float32, len(stars))
	springVel := make([]float32, len(stars))
	// Give initial offsets to create wobble
	for i := range springPos {
		springPos[i] = float32((i*7+3)%5) - 2.0
		springVel[i] = float32((i*11+5)%7-3) * 0.1
	}

	return &ConstellationMap{
		eng:         eng,
		stars:       stars,
		connections: connections,
		springPos:   springPos,
		springVel:   springVel,
	}
}

func (c *ConstellationMap) Init() tea.Cmd {
	return anim.FPS(30)
}

func (c *ConstellationMap) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		// Update spring wobble for each star
		for i := range c.springPos {
			c.springPos[i], c.springVel[i] = c.eng.SpringUpdate(
				c.springPos[i], c.springVel[i], 0.0,
				0.033, 2.0, 0.3,
			)
		}

		// Update particle positions with gentle movement
		c.eng.ParticlesUpdate(c.stars, 0.01, 0.0, 35, 12)

		// Keep stars in bounds
		for i := range c.stars {
			if c.stars[i].X < 1 {
				c.stars[i].X = 1
				c.stars[i].VX = -c.stars[i].VX * 0.5
			}
			if c.stars[i].X > 33 {
				c.stars[i].X = 33
				c.stars[i].VX = -c.stars[i].VX * 0.5
			}
			if c.stars[i].Y < 0 {
				c.stars[i].Y = 0
				c.stars[i].VY = -c.stars[i].VY * 0.5
			}
			if c.stars[i].Y > 11 {
				c.stars[i].Y = 11
				c.stars[i].VY = -c.stars[i].VY * 0.5
			}
		}

		return c, anim.FPS(30)
	}
	return c, nil
}

func (c *ConstellationMap) View() string {
	const gridW = 35
	const gridH = 12

	starStyle := lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	lineStyle := lipgloss.NewStyle().Foreground(theme.Dim)

	// Build grid
	grid := make([][]string, gridH)
	for y := 0; y < gridH; y++ {
		grid[y] = make([]string, gridW)
		for x := 0; x < gridW; x++ {
			grid[y][x] = " "
		}
	}

	// Calculate actual star positions with spring wobble
	starX := make([]int, len(c.stars))
	starY := make([]int, len(c.stars))
	for i, s := range c.stars {
		sx := int(s.X + c.springPos[i])
		sy := int(s.Y)
		if sx < 0 {
			sx = 0
		}
		if sx >= gridW {
			sx = gridW - 1
		}
		if sy < 0 {
			sy = 0
		}
		if sy >= gridH {
			sy = gridH - 1
		}
		starX[i] = sx
		starY[i] = sy
	}

	// Draw connections between stars
	for _, conn := range c.connections {
		a, b := conn[0], conn[1]
		x1, y1 := starX[a], starY[a]
		x2, y2 := starX[b], starY[b]

		// Simple line drawing using Bresenham-like approach
		dx := x2 - x1
		dy := y2 - y1
		steps := dx
		if steps < 0 {
			steps = -steps
		}
		dys := dy
		if dys < 0 {
			dys = -dys
		}
		if dys > steps {
			steps = dys
		}
		if steps == 0 {
			continue
		}

		for s := 1; s < steps; s++ {
			px := x1 + (dx*s)/steps
			py := y1 + (dy*s)/steps
			if px >= 0 && px < gridW && py >= 0 && py < gridH {
				// Choose line character based on direction
				var ch string
				adx := dx
				ady := dy
				if adx < 0 {
					adx = -adx
				}
				if ady < 0 {
					ady = -ady
				}
				if ady < adx/2 {
					ch = "\u2500" // horizontal
				} else if adx < ady/2 {
					ch = "\u2502" // vertical
				} else if (dx > 0 && dy > 0) || (dx < 0 && dy < 0) {
					ch = "\u2572" // backslash
				} else {
					ch = "\u2571" // forward slash
				}
				grid[py][px] = lineStyle.Render(ch)
			}
		}
	}

	// Draw stars on top of lines
	for i := range c.stars {
		grid[starY[i]][starX[i]] = starStyle.Render("\u2605") // filled star
	}

	// Render grid
	var lines []string
	for y := 0; y < gridH; y++ {
		lines = append(lines, strings.Join(grid[y], ""))
	}

	title := lipgloss.NewStyle().Foreground(theme.BrightTxt).Bold(true).Render("ConstellationMap")
	subtitle := lipgloss.NewStyle().Foreground(theme.Muted).Render(" spring-physics stars")

	return title + subtitle + "\n" + strings.Join(lines, "\n")
}

func (c *ConstellationMap) Name() string {
	return "ConstellationMap"
}

func (c *ConstellationMap) Description() string {
	return "Stars with spring-physics positions using springs.wasm + particles.wasm"
}

func (c *ConstellationMap) Category() Category {
	return CatAgent
}
