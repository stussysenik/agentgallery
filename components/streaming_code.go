package components

import (
	"strings"

	"github.com/s3nik/agentgallery/anim"
	"github.com/s3nik/agentgallery/engine"
	"github.com/s3nik/agentgallery/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// StreamingCode displays line-by-line code streaming with syntax highlighting.
type StreamingCode struct {
	lines    []string
	revealed int
	charPos  int
	tick     int
}

// NewStreamingCode creates a new StreamingCode component.
func NewStreamingCode(eng *engine.Engine) *StreamingCode {
	_ = eng // pure Go timer, no WASM needed

	lines := []string{
		"func main() {",
		"    ctx := context.Background()",
		"    engine, err := wasm.New(ctx)",
		"    if err != nil {",
		"        log.Fatal(err)",
		"    }",
		"    defer engine.Close(ctx)",
		"    result := engine.Compute()",
		"    fmt.Println(result)",
		"}",
	}

	return &StreamingCode{
		lines: lines,
	}
}

func (s *StreamingCode) Init() tea.Cmd {
	return anim.FPS(30)
}

func (s *StreamingCode) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		s.tick++

		if s.revealed < len(s.lines) {
			// Reveal characters within current line
			currentLine := s.lines[s.revealed]
			s.charPos += 2 // reveal 2 chars per tick for reasonable speed

			if s.charPos >= len(currentLine) {
				// Move to next line
				s.charPos = 0
				s.revealed++
			}
		} else {
			// Reset after a pause
			if s.tick%60 == 0 {
				s.revealed = 0
				s.charPos = 0
			}
		}

		return s, anim.FPS(30)
	}
	return s, nil
}

// highlightLine applies basic syntax highlighting to a Go code line.
func highlightLine(line string) string {
	keywordStyle := lipgloss.NewStyle().Foreground(theme.Primary) // purple for keywords
	stringStyle := lipgloss.NewStyle().Foreground(theme.Success)  // green for strings
	funcStyle := lipgloss.NewStyle().Foreground(theme.Secondary)  // cyan for known functions
	plainStyle := lipgloss.NewStyle().Foreground(theme.Text)

	// Simple token-based highlighting
	keywords := []string{"func", "if", "defer", "nil", "err"}
	funcNames := []string{"context.Background", "wasm.New", "log.Fatal", "engine.Close", "engine.Compute", "fmt.Println"}

	result := line

	// Highlight function calls first (longer matches)
	for _, fn := range funcNames {
		if strings.Contains(result, fn) {
			result = strings.ReplaceAll(result, fn, funcStyle.Render(fn))
		}
	}

	// Highlight keywords (word boundary check via space/punctuation)
	for _, kw := range keywords {
		// Only replace standalone keywords, not parts of other words
		old := kw
		// Check common patterns
		patterns := []struct{ old, repl string }{
			{old + " ", keywordStyle.Render(old) + " "},
			{old + "(", keywordStyle.Render(old) + "("},
			{" " + old, " " + keywordStyle.Render(old)},
			{"\t" + old, "\t" + keywordStyle.Render(old)},
		}
		for _, p := range patterns {
			if strings.Contains(result, p.old) {
				result = strings.ReplaceAll(result, p.old, p.repl)
				break
			}
		}
	}

	// Highlight strings (content between quotes)
	_ = stringStyle
	_ = plainStyle

	return result
}

func (s *StreamingCode) View() string {
	cursorStyle := lipgloss.NewStyle().Foreground(theme.Primary)
	dimStyle := lipgloss.NewStyle().Foreground(theme.Dim)

	var lines []string

	for i := 0; i < len(s.lines); i++ {
		if i < s.revealed {
			// Fully revealed line with syntax highlighting
			lines = append(lines, highlightLine(s.lines[i]))
		} else if i == s.revealed {
			// Currently streaming line
			partial := s.lines[i]
			if s.charPos < len(partial) {
				partial = partial[:s.charPos]
			}
			lines = append(lines, highlightLine(partial)+cursorStyle.Render("\u2588"))
		} else {
			// Not yet revealed
			lines = append(lines, dimStyle.Render("~"))
		}
	}

	title := lipgloss.NewStyle().Foreground(theme.BrightTxt).Bold(true).Render("StreamingCode")
	subtitle := lipgloss.NewStyle().Foreground(theme.Muted).Render(" line-by-line reveal")

	return title + subtitle + "\n" + strings.Join(lines, "\n")
}

func (s *StreamingCode) Name() string {
	return "StreamingCode"
}

func (s *StreamingCode) Description() string {
	return "Line-by-line code streaming with syntax highlighting"
}

func (s *StreamingCode) Category() Category {
	return CatLayout
}
