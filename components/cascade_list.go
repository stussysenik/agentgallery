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

// CascadeList displays staggered spring item entrance using springs.wasm.
type CascadeList struct {
	eng        *engine.Engine
	items      []string
	offsets    []float32
	velocities []float32
	revealed   int
	tick       int
}

// NewCascadeList creates a new CascadeList component.
func NewCascadeList(eng *engine.Engine) *CascadeList {
	items := []string{"Analyzing", "Planning", "Implementing", "Testing", "Deploying", "Complete"}
	offsets := make([]float32, len(items))
	velocities := make([]float32, len(items))

	// All items start off-screen to the right
	for i := range offsets {
		offsets[i] = 20.0
	}

	return &CascadeList{
		eng:        eng,
		items:      items,
		offsets:    offsets,
		velocities: velocities,
		revealed:   0,
	}
}

func (c *CascadeList) Init() tea.Cmd {
	return anim.FPS(30)
}

func (c *CascadeList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		c.tick++

		// Reveal next item every ~20 ticks
		if c.tick%20 == 0 && c.revealed < len(c.items) {
			c.revealed++
		}

		// Animate revealed items toward 0 offset using spring physics
		for i := 0; i < c.revealed; i++ {
			c.offsets[i], c.velocities[i] = c.eng.SpringUpdate(
				c.offsets[i], c.velocities[i], 0.0,
				0.033, 5.0, 0.6,
			)
			// Clamp near zero
			if c.offsets[i] < 0.1 && c.offsets[i] > -0.1 {
				c.offsets[i] = 0
			}
		}

		// Reset when all items are revealed and settled
		if c.revealed >= len(c.items) {
			allSettled := true
			for i := 0; i < len(c.items); i++ {
				if c.offsets[i] > 0.5 || c.offsets[i] < -0.5 {
					allSettled = false
					break
				}
			}
			if allSettled && c.tick%120 == 0 {
				// Reset animation
				c.revealed = 0
				for i := range c.offsets {
					c.offsets[i] = 20.0
					c.velocities[i] = 0
				}
			}
		}

		return c, anim.FPS(30)
	}
	return c, nil
}

func (c *CascadeList) View() string {
	itemStyle := lipgloss.NewStyle().Foreground(theme.Text)
	bulletStyle := lipgloss.NewStyle().Foreground(theme.Success)
	dimStyle := lipgloss.NewStyle().Foreground(theme.Dim)

	var lines []string

	for i, item := range c.items {
		if i >= c.revealed {
			// Not yet revealed - show placeholder
			lines = append(lines, dimStyle.Render("  ..."))
			continue
		}

		// Calculate horizontal offset
		offset := int(c.offsets[i])
		if offset < 0 {
			offset = 0
		}
		if offset > 20 {
			offset = 20
		}

		padding := strings.Repeat(" ", offset)

		// Determine bullet style based on position in list
		bullet := "\u25CF" // filled circle
		if i == c.revealed-1 {
			bullet = "\u25B6" // arrow for current item
		}

		line := fmt.Sprintf("%s%s %s",
			padding,
			bulletStyle.Render(bullet),
			itemStyle.Render(item),
		)
		lines = append(lines, line)
	}

	title := lipgloss.NewStyle().Foreground(theme.BrightTxt).Bold(true).Render("CascadeList")
	subtitle := lipgloss.NewStyle().Foreground(theme.Muted).Render(
		fmt.Sprintf(" %d/%d revealed", c.revealed, len(c.items)),
	)

	return title + subtitle + "\n" + strings.Join(lines, "\n")
}

func (c *CascadeList) Name() string {
	return "CascadeList"
}

func (c *CascadeList) Description() string {
	return "Staggered spring item entrance using springs.wasm"
}

func (c *CascadeList) Category() Category {
	return CatLayout
}
