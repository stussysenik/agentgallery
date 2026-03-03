package components

import (
	"strings"

	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// TypewriterBlock types out multiple lines of text one character at a time.
type TypewriterBlock struct {
	eng         *engine.Engine
	lines       []string
	currentLine int
	currentChar int
	tick        int
}

// NewTypewriter creates a new TypewriterBlock component.
func NewTypewriter(eng *engine.Engine) *TypewriterBlock {
	return &TypewriterBlock{
		eng: eng,
		lines: []string{
			"$ cargo build --release",
			"   Compiling agentgallery v0.1.0",
			"   Compiling wasm-runtime v2.1.3",
			"    Finished release [optimized] 1.2s",
		},
	}
}

func (t *TypewriterBlock) Init() tea.Cmd {
	return anim.FPS(30)
}

func (t *TypewriterBlock) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		t.tick++

		if t.currentLine < len(t.lines) {
			line := t.lines[t.currentLine]
			if t.currentChar < len(line) {
				t.currentChar++
			} else {
				// Move to next line
				t.currentLine++
				t.currentChar = 0
			}
		}

		return t, anim.FPS(30)
	}
	return t, nil
}

func (t *TypewriterBlock) View() string {
	style := lipgloss.NewStyle().Foreground(theme.Text)
	cursorStyle := lipgloss.NewStyle().Foreground(theme.Success)

	var sb strings.Builder

	for i := 0; i < len(t.lines); i++ {
		if i > 0 {
			sb.WriteString("\n")
		}

		if i < t.currentLine {
			// Completed line
			sb.WriteString(style.Render(t.lines[i]))
		} else if i == t.currentLine {
			// Currently being typed
			partial := t.lines[i][:t.currentChar]
			sb.WriteString(style.Render(partial))
			sb.WriteString(cursorStyle.Render("█"))
		}
		// Lines after currentLine are not shown yet
	}

	return sb.String()
}

func (t *TypewriterBlock) Name() string {
	return "TypewriterBlock"
}

func (t *TypewriterBlock) Description() string {
	return "Multi-line typewriter with variable speed"
}

func (t *TypewriterBlock) Category() Category {
	return CatStreaming
}
