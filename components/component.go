package components

import tea "github.com/charmbracelet/bubbletea"

// Component is the interface every gallery component implements.
type Component interface {
	tea.Model

	// Name returns the display name of this component.
	Name() string

	// Description returns a short description.
	Description() string

	// Category returns the component category.
	Category() Category
}

// Category groups components for filtering.
type Category int

const (
	CatStreaming Category = iota
	CatStatus
	CatData
	CatAgent
	CatLayout
)

func (c Category) String() string {
	switch c {
	case CatStreaming:
		return "Streaming"
	case CatStatus:
		return "Status"
	case CatData:
		return "Data"
	case CatAgent:
		return "Agent"
	case CatLayout:
		return "Layout"
	default:
		return "Unknown"
	}
}
