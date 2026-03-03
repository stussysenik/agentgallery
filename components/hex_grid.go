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

// HexGrid displays ripple-activated hex cells using gridmath.wasm.
type HexGrid struct {
	eng          *engine.Engine
	tick         int
	rippleCenter engine.HexCell
	rippleRadius int
}

// NewHexGrid creates a new HexGrid component.
func NewHexGrid(eng *engine.Engine) *HexGrid {
	return &HexGrid{
		eng:          eng,
		rippleCenter: engine.HexCell{Q: 0, R: 0},
	}
}

func (h *HexGrid) Init() tea.Cmd {
	return anim.FPS(30)
}

func (h *HexGrid) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		h.tick++

		// Start a new ripple every ~30 ticks
		if h.tick%30 == 0 {
			h.rippleRadius = 0
		} else {
			h.rippleRadius++
		}

		return h, anim.FPS(30)
	}
	return h, nil
}

func (h *HexGrid) View() string {
	primaryStyle := lipgloss.NewStyle().Foreground(theme.Primary)
	dimStyle := lipgloss.NewStyle().Foreground(theme.Dim)

	// Grid is 7x7 hex cells centered at (0,0), so q and r range from -3 to 3
	const gridMin = -3
	const gridMax = 3

	var rows []string

	for r := int32(gridMin); r <= gridMax; r++ {
		var row strings.Builder

		// Offset odd rows for hex layout
		if r%2 != 0 {
			row.WriteString(" ")
		}

		for q := int32(gridMin); q <= gridMax; q++ {
			dist := h.eng.HexDistance(q, r, h.rippleCenter.Q, h.rippleCenter.R)
			onFront := int(dist) == h.rippleRadius

			cell := "\u2B21" // ⬡
			if onFront {
				row.WriteString(primaryStyle.Render(cell))
			} else {
				row.WriteString(dimStyle.Render(cell))
			}
			row.WriteString(" ")
		}

		rows = append(rows, row.String())
	}

	title := lipgloss.NewStyle().Foreground(theme.BrightTxt).Bold(true).Render("HexGrid")
	subtitle := lipgloss.NewStyle().Foreground(theme.Muted).Render(
		fmt.Sprintf(" ripple r=%d", h.rippleRadius),
	)

	return title + subtitle + "\n" + strings.Join(rows, "\n")
}

func (h *HexGrid) Name() string {
	return "HexGrid"
}

func (h *HexGrid) Description() string {
	return "Ripple-activated hex cells using gridmath.wasm"
}

func (h *HexGrid) Category() Category {
	return CatData
}
