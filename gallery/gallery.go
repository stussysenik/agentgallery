package gallery

import (
	"fmt"
	"strings"

	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/components"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	gridCols   = 4
	gridRows   = 5
	cardWidth  = 30
	cardHeight = 8
	filterAll  = components.Category(-1)
)

// categoryOrder defines the tab-cycle order for filters.
var categoryOrder = []components.Category{
	filterAll,
	components.CatStreaming,
	components.CatStatus,
	components.CatData,
	components.CatAgent,
	components.CatLayout,
}

// categoryColor returns the theme color for a category badge.
func categoryColor(cat components.Category) lipgloss.Color {
	switch cat {
	case components.CatStreaming:
		return theme.CatStreaming
	case components.CatStatus:
		return theme.CatStatus
	case components.CatData:
		return theme.CatData
	case components.CatAgent:
		return theme.CatAgent
	case components.CatLayout:
		return theme.CatLayout
	default:
		return theme.Muted
	}
}

// Gallery is the top-level Bubble Tea model for the agent gallery browser.
type Gallery struct {
	engine     *engine.Engine
	components []components.Component
	cursor     int              // currently selected card index (within filtered list)
	focused    bool             // true = focus mode, false = grid mode
	filter     components.Category // -1 for all
	width      int              // terminal width
	height     int              // terminal height
}

// New creates a Gallery populated with all 20 animated components.
func New(eng *engine.Engine) Gallery {
	g := Gallery{
		engine: eng,
		filter: filterAll, // show all
	}
	g.components = []components.Component{
		components.NewTokenStream(eng),
		components.NewTypewriter(eng),
		components.NewMorphText(eng),
		components.NewGlitchText(eng),
		components.NewThinkingSpinner(eng),
		components.NewStatusOrb(eng),
		components.NewProgressWave(eng),
		components.NewParticleLoader(eng),
		components.NewBrailleGraph(eng),
		components.NewWaveformBar(eng),
		components.NewHexGrid(eng),
		components.NewRadarScan(eng),
		components.NewAgentSwarm(eng),
		components.NewFlowPipeline(eng),
		components.NewNeuralPulse(eng),
		components.NewConstellation(eng),
		components.NewToolCallCard(eng),
		components.NewCascadeList(eng),
		components.NewStreamingCode(eng),
		components.NewMatrixRain(eng),
	}
	return g
}

// Init starts the 30 FPS animation tick.
func (g Gallery) Init() tea.Cmd {
	return anim.FPS(30)
}

// Update handles messages for navigation, filtering, focus, and animation.
func (g Gallery) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		g.width = msg.Width
		g.height = msg.Height
		return g, nil

	case tea.KeyMsg:
		return g.handleKey(msg)

	case anim.TickMsg:
		return g.handleTick(msg)
	}

	return g, nil
}

// handleKey processes keyboard input.
func (g Gallery) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch key {
	case "q", "ctrl+c":
		return g, tea.Quit

	case "esc":
		if g.focused {
			g.focused = false
		}
		return g, nil

	case "enter":
		if !g.focused && len(g.filtered()) > 0 {
			g.focused = true
		}
		return g, nil

	case "tab":
		g.cycleFilter()
		return g, nil
	}

	// Arrow-key navigation only in grid mode.
	if !g.focused {
		visible := g.filtered()
		count := len(visible)
		if count == 0 {
			return g, nil
		}

		switch key {
		case "up":
			g.cursor -= gridCols
			if g.cursor < 0 {
				// Wrap to last row, same column offset.
				g.cursor += ((count-1)/gridCols + 1) * gridCols
				if g.cursor >= count {
					g.cursor -= gridCols
				}
			}
		case "down":
			g.cursor += gridCols
			if g.cursor >= count {
				g.cursor = g.cursor % gridCols
				if g.cursor >= count {
					g.cursor = count - 1
				}
			}
		case "left":
			g.cursor--
			if g.cursor < 0 {
				g.cursor = count - 1
			}
		case "right":
			g.cursor++
			if g.cursor >= count {
				g.cursor = 0
			}
		}

		// Safety clamp.
		g.cursor = anim.ClampInt(g.cursor, 0, count-1)
	}

	return g, nil
}

// handleTick forwards the animation tick to every component and schedules the
// next frame.
func (g Gallery) handleTick(msg anim.TickMsg) (tea.Model, tea.Cmd) {
	for i, c := range g.components {
		updated, _ := c.Update(msg)
		if comp, ok := updated.(components.Component); ok {
			g.components[i] = comp
		}
	}
	return g, anim.FPS(30)
}

// cycleFilter advances the category filter to the next value in the cycle.
func (g *Gallery) cycleFilter() {
	idx := 0
	for i, cat := range categoryOrder {
		if cat == g.filter {
			idx = i
			break
		}
	}
	idx = (idx + 1) % len(categoryOrder)
	g.filter = categoryOrder[idx]

	// Reset cursor so it stays in range.
	g.cursor = 0
}

// filtered returns only the components matching the current filter, or all
// components when the filter is set to -1 (all).
func (g Gallery) filtered() []components.Component {
	if g.filter == filterAll {
		return g.components
	}
	var out []components.Component
	for _, c := range g.components {
		if c.Category() == g.filter {
			out = append(out, c)
		}
	}
	return out
}

// View renders the gallery UI.
func (g Gallery) View() string {
	if g.width == 0 || g.height == 0 {
		return "Initializing..."
	}

	if g.focused {
		return g.viewFocus()
	}
	return g.viewGrid()
}

// ---------------------------------------------------------------------------
// Grid Mode
// ---------------------------------------------------------------------------

func (g Gallery) viewGrid() string {
	header := g.renderGridHeader()
	footer := g.renderGridFooter()

	headerH := lipgloss.Height(header)
	footerH := lipgloss.Height(footer)
	bodyH := g.height - headerH - footerH - 1 // 1 for breathing room

	visible := g.filtered()
	if len(visible) == 0 {
		empty := lipgloss.NewStyle().
			Foreground(theme.Muted).
			Padding(2, 0).
			Render("No components in this category.")
		return lipgloss.JoinVertical(lipgloss.Left, header, empty, footer)
	}

	// Build rows of cards.
	var rows []string
	for i := 0; i < len(visible); i += gridCols {
		end := i + gridCols
		if end > len(visible) {
			end = len(visible)
		}
		var cards []string
		for j := i; j < end; j++ {
			cards = append(cards, g.renderCard(visible[j], j == g.cursor))
		}
		row := lipgloss.JoinHorizontal(lipgloss.Top, cards...)
		rows = append(rows, row)
	}

	body := lipgloss.JoinVertical(lipgloss.Left, rows...)

	// Constrain body height.
	bodyLines := strings.Split(body, "\n")
	if len(bodyLines) > bodyH && bodyH > 0 {
		bodyLines = bodyLines[:bodyH]
		body = strings.Join(bodyLines, "\n")
	}

	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func (g Gallery) renderGridHeader() string {
	title := lipgloss.NewStyle().
		Foreground(theme.Primary).
		Bold(true).
		Padding(0, 1).
		Render("AgentGallery")

	filterLabel := "All"
	filterColor := theme.Muted
	if g.filter != filterAll {
		filterLabel = g.filter.String()
		filterColor = categoryColor(g.filter)
	}
	badge := theme.Badge(filterLabel, lipgloss.Color(filterColor))

	row := lipgloss.JoinHorizontal(lipgloss.Center, title, "  ", badge)
	return lipgloss.NewStyle().
		Width(g.width).
		Padding(1, 0, 0, 0).
		Render(row)
}

func (g Gallery) renderGridFooter() string {
	help := lipgloss.NewStyle().
		Foreground(theme.Muted).
		Padding(0, 1).
		Render("arrows: navigate | enter: focus | tab: filter | q: quit")
	return lipgloss.NewStyle().
		Width(g.width).
		Padding(0, 0, 1, 0).
		Render(help)
}

func (g Gallery) renderCard(comp components.Component, selected bool) string {
	w := cardWidth
	h := cardHeight

	// Choose card style.
	style := theme.CardStyle.Copy().Width(w).Height(h)
	if selected {
		style = theme.CardFocusedStyle.Copy().Width(w).Height(h)
	}

	// Name.
	name := theme.TitleStyle.Copy().
		Width(w - 2).
		Render(comp.Name())

	// Category badge.
	badge := theme.Badge(comp.Category().String(), categoryColor(comp.Category()))

	// Mini-preview: take the first few lines of the component's View output.
	previewLines := h - 3 // leave room for name, badge, padding
	if previewLines < 1 {
		previewLines = 1
	}
	raw := comp.View()
	lines := strings.Split(raw, "\n")
	if len(lines) > previewLines {
		lines = lines[:previewLines]
	}
	// Truncate each line to fit card width.
	for i, l := range lines {
		if lipgloss.Width(l) > w-2 {
			lines[i] = truncate(l, w-2)
		}
	}
	preview := lipgloss.NewStyle().
		Foreground(theme.Text).
		Width(w - 2).
		Render(strings.Join(lines, "\n"))

	inner := lipgloss.JoinVertical(lipgloss.Left, name, badge, preview)
	return style.Render(inner)
}

// truncate cuts a string to fit within maxWidth visible columns.
func truncate(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	// Walk runes, accumulating width.
	out := []rune(s)
	w := 0
	for i, r := range out {
		w++
		if w > maxWidth {
			return string(out[:i])
		}
		_ = r
	}
	return s
}

// ---------------------------------------------------------------------------
// Focus Mode
// ---------------------------------------------------------------------------

func (g Gallery) viewFocus() string {
	visible := g.filtered()
	if g.cursor >= len(visible) {
		g.cursor = 0
	}
	comp := visible[g.cursor]

	header := g.renderFocusHeader(comp)
	footer := g.renderFocusFooter()

	headerH := lipgloss.Height(header)
	footerH := lipgloss.Height(footer)
	bodyH := g.height - headerH - footerH - 1

	body := comp.View()

	// Constrain body height.
	bodyLines := strings.Split(body, "\n")
	if len(bodyLines) > bodyH && bodyH > 0 {
		bodyLines = bodyLines[:bodyH]
		body = strings.Join(bodyLines, "\n")
	}

	// Center the body within available width.
	body = lipgloss.NewStyle().
		Width(g.width).
		Render(body)

	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func (g Gallery) renderFocusHeader(comp components.Component) string {
	name := lipgloss.NewStyle().
		Foreground(theme.BrightTxt).
		Bold(true).
		Padding(0, 1).
		Render(comp.Name())

	desc := lipgloss.NewStyle().
		Foreground(theme.Muted).
		Render(fmt.Sprintf("- %s", comp.Description()))

	badge := theme.Badge(comp.Category().String(), categoryColor(comp.Category()))

	row := lipgloss.JoinHorizontal(lipgloss.Center, name, desc, "  ", badge)
	return lipgloss.NewStyle().
		Width(g.width).
		Padding(1, 0, 0, 0).
		Render(row)
}

func (g Gallery) renderFocusFooter() string {
	help := lipgloss.NewStyle().
		Foreground(theme.Muted).
		Padding(0, 1).
		Render("esc: back | q: quit")
	return lipgloss.NewStyle().
		Width(g.width).
		Padding(0, 0, 1, 0).
		Render(help)
}
