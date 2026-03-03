package components

import (
	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// TokenStream reveals text character by character with a blinking cursor.
type TokenStream struct {
	eng      *engine.Engine
	text     string
	revealed int
	cursor   bool
	tick     int
}

// NewTokenStream creates a new TokenStream component.
func NewTokenStream(eng *engine.Engine) *TokenStream {
	return &TokenStream{
		eng:    eng,
		text:   "Analyzing the codebase structure and identifying key patterns for optimization...",
		cursor: true,
	}
}

func (t *TokenStream) Init() tea.Cmd {
	return anim.FPS(30)
}

func (t *TokenStream) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		t.tick++

		// Reveal next character
		if t.revealed < len(t.text) {
			t.revealed++
		}

		// Blink cursor every 15 ticks
		if t.tick%15 == 0 {
			t.cursor = !t.cursor
		}

		return t, anim.FPS(30)
	}
	return t, nil
}

func (t *TokenStream) View() string {
	style := lipgloss.NewStyle().Foreground(theme.Text)

	revealed := t.text[:t.revealed]

	cursorChar := " "
	if t.cursor {
		cursorChar = "█"
	}

	cursorStyle := lipgloss.NewStyle().Foreground(theme.Primary)

	return style.Render(revealed) + cursorStyle.Render(cursorChar)
}

func (t *TokenStream) Name() string {
	return "TokenStream"
}

func (t *TokenStream) Description() string {
	return "Char-by-char streaming text reveal with blinking cursor"
}

func (t *TokenStream) Category() Category {
	return CatStreaming
}
