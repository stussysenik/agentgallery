package components

import (
	"strings"

	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// brailleDotPatterns defines rotating dot patterns for the spinner.
// Each uint8 encodes which of the 8 braille dots are active.
var brailleDotPatterns = []uint8{
	0x01, // dot 1
	0x02, // dot 2
	0x04, // dot 3
	0x40, // dot 7
	0x80, // dot 8
	0x20, // dot 6
	0x10, // dot 5
	0x08, // dot 4
}

// ThinkingSpinner displays a braille spinner with growing/shrinking dots.
type ThinkingSpinner struct {
	eng     *engine.Engine
	frame   int
	dots    int
	growing bool
}

// NewThinkingSpinner creates a new ThinkingSpinner component.
func NewThinkingSpinner(eng *engine.Engine) *ThinkingSpinner {
	return &ThinkingSpinner{
		eng:     eng,
		dots:    1,
		growing: true,
	}
}

func (s *ThinkingSpinner) Init() tea.Cmd {
	return anim.FPS(30)
}

func (s *ThinkingSpinner) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		s.frame++

		// Update dot count every 8 ticks
		if s.frame%8 == 0 {
			if s.growing {
				s.dots++
				if s.dots >= 3 {
					s.growing = false
				}
			} else {
				s.dots--
				if s.dots <= 1 {
					s.growing = true
				}
			}
		}

		return s, anim.FPS(30)
	}
	return s, nil
}

func (s *ThinkingSpinner) View() string {
	// Build rotating dot pattern
	patternIdx := s.frame % len(brailleDotPatterns)
	dots := brailleDotPatterns[patternIdx]

	spinnerChar := s.eng.BrailleEncode(dots)

	spinnerStyle := lipgloss.NewStyle().Foreground(theme.Primary).Bold(true)
	textStyle := lipgloss.NewStyle().Foreground(theme.Text)

	dotStr := strings.Repeat(".", s.dots)

	return spinnerStyle.Render(string(spinnerChar)) + textStyle.Render(" Thinking"+dotStr)
}

func (s *ThinkingSpinner) Name() string {
	return "ThinkingSpinner"
}

func (s *ThinkingSpinner) Description() string {
	return "Braille spinner with growing/shrinking dots"
}

func (s *ThinkingSpinner) Category() Category {
	return CatStatus
}
