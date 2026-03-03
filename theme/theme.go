package theme

import "github.com/charmbracelet/lipgloss"

// Core palette
var (
	Primary   = lipgloss.Color("#7C3AED") // purple
	Secondary = lipgloss.Color("#06B6D4") // cyan
	Accent    = lipgloss.Color("#F59E0B") // amber
	Success   = lipgloss.Color("#10B981") // emerald
	Warning   = lipgloss.Color("#F97316") // orange
	Error     = lipgloss.Color("#EF4444") // red
	Muted     = lipgloss.Color("#6B7280") // gray
	Dim       = lipgloss.Color("#374151") // dark gray
	Text      = lipgloss.Color("#E5E7EB") // light gray
	BrightTxt = lipgloss.Color("#F9FAFB") // near white
	BG        = lipgloss.Color("#111827") // dark bg
	CardBG    = lipgloss.Color("#1F2937") // card bg
)

// Category colors
var (
	CatStreaming = lipgloss.Color("#818CF8") // indigo
	CatStatus   = lipgloss.Color("#34D399") // green
	CatData     = lipgloss.Color("#38BDF8") // sky
	CatAgent    = lipgloss.Color("#FB923C") // orange
	CatLayout   = lipgloss.Color("#A78BFA") // violet
)

// Common styles
var (
	CardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Dim).
			Padding(0, 1)

	CardFocusedStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(Primary).
				Padding(0, 1)

	TitleStyle = lipgloss.NewStyle().
			Foreground(BrightTxt).
			Bold(true)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(Muted)

	BadgeStyle = lipgloss.NewStyle().
			Foreground(BG).
			Padding(0, 1)

	HeaderStyle = lipgloss.NewStyle().
			Foreground(Primary).
			Bold(true).
			Padding(0, 1)
)

func Badge(label string, color lipgloss.Color) string {
	return BadgeStyle.Background(color).Render(label)
}
