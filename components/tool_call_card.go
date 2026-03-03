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

// ToolCallCard displays spring-expand card reveal using springs.wasm.
type ToolCallCard struct {
	eng       *engine.Engine
	expanded  float32
	expandVel float32
	tick      int
	cardIdx   int
}

type toolCallExample struct {
	name string
	args string
}

var toolCallExamples = []toolCallExample{
	{"search_web", "query: 'rust wasm'"},
	{"read_file", "path: main.go"},
	{"run_tests", "suite: all"},
}

// NewToolCallCard creates a new ToolCallCard component.
func NewToolCallCard(eng *engine.Engine) *ToolCallCard {
	return &ToolCallCard{
		eng: eng,
	}
}

func (t *ToolCallCard) Init() tea.Cmd {
	return anim.FPS(30)
}

func (t *ToolCallCard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		t.tick++

		// Cycle cards every ~90 ticks
		newIdx := (t.tick / 90) % len(toolCallExamples)
		if newIdx != t.cardIdx {
			t.cardIdx = newIdx
			t.expanded = 0.0
			t.expandVel = 0.0
		}

		// Spring-animate expansion from 0 to 1
		t.expanded, t.expandVel = t.eng.SpringUpdate(
			t.expanded, t.expandVel, 1.0,
			0.033, 4.0, 0.7,
		)

		// Clamp expansion
		if t.expanded < 0 {
			t.expanded = 0
		}
		if t.expanded > 1 {
			t.expanded = 1
		}

		return t, anim.FPS(30)
	}
	return t, nil
}

func (t *ToolCallCard) View() string {
	card := toolCallExamples[t.cardIdx]

	headerStyle := lipgloss.NewStyle().
		Foreground(theme.Primary).
		Bold(true)
	nameStyle := lipgloss.NewStyle().
		Foreground(theme.Accent).
		Bold(true)
	argsStyle := lipgloss.NewStyle().
		Foreground(theme.Text)
	borderStyle := lipgloss.NewStyle().
		Foreground(theme.Dim)
	dimStyle := lipgloss.NewStyle().
		Foreground(theme.Muted)

	const cardWidth = 30

	var lines []string

	// Header always visible
	topBorder := borderStyle.Render("\u250C" + strings.Repeat("\u2500", cardWidth-2) + "\u2510")
	lines = append(lines, topBorder)

	headerLine := fmt.Sprintf("\u2502 %s %s",
		headerStyle.Render("tool_call:"),
		nameStyle.Render(card.name),
	)
	padLen := cardWidth - lipgloss.Width(headerLine) - 1
	if padLen < 0 {
		padLen = 0
	}
	headerLine += strings.Repeat(" ", padLen) + borderStyle.Render("\u2502")
	lines = append(lines, headerLine)

	// Separator
	sepLine := borderStyle.Render("\u251C" + strings.Repeat("\u2500", cardWidth-2) + "\u2524")
	lines = append(lines, sepLine)

	// Body content: revealed based on expansion
	bodyLines := []string{
		fmt.Sprintf("  %s", argsStyle.Render(card.args)),
		fmt.Sprintf("  %s", dimStyle.Render("status: running...")),
		fmt.Sprintf("  %s", dimStyle.Render(fmt.Sprintf("card %d/%d", t.cardIdx+1, len(toolCallExamples)))),
	}

	// Show lines based on expansion (0=collapsed, 1=full)
	visibleLines := int(t.expanded * float32(len(bodyLines)))
	if visibleLines > len(bodyLines) {
		visibleLines = len(bodyLines)
	}

	for i := 0; i < visibleLines; i++ {
		content := bodyLines[i]
		padLen := cardWidth - lipgloss.Width(content) - 2
		if padLen < 0 {
			padLen = 0
		}
		line := borderStyle.Render("\u2502") + content + strings.Repeat(" ", padLen) + borderStyle.Render("\u2502")
		lines = append(lines, line)
	}

	// Bottom border
	botBorder := borderStyle.Render("\u2514" + strings.Repeat("\u2500", cardWidth-2) + "\u2518")
	lines = append(lines, botBorder)

	title := lipgloss.NewStyle().Foreground(theme.BrightTxt).Bold(true).Render("ToolCallCard")
	subtitle := lipgloss.NewStyle().Foreground(theme.Muted).Render(
		fmt.Sprintf(" expand=%.1f", t.expanded),
	)

	return title + subtitle + "\n" + strings.Join(lines, "\n")
}

func (t *ToolCallCard) Name() string {
	return "ToolCallCard"
}

func (t *ToolCallCard) Description() string {
	return "Spring-expand card reveal using springs.wasm"
}

func (t *ToolCallCard) Category() Category {
	return CatLayout
}
