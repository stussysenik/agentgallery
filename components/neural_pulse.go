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

// NeuralPulse displays pulses along graph edges using springs.wasm.
type NeuralPulse struct {
	eng       *engine.Engine
	nodes     []string
	pulsePos  []float32
	pulseVel  []float32
	tick      int
	targetIdx int
}

// NewNeuralPulse creates a new NeuralPulse component.
func NewNeuralPulse(eng *engine.Engine) *NeuralPulse {
	nodes := []string{"Input", "Hidden1", "Hidden2", "Merge", "Output"}
	pulsePos := make([]float32, len(nodes))
	pulseVel := make([]float32, len(nodes))

	// Initial pulse positions: all at node 0 position
	for i := range pulsePos {
		pulsePos[i] = 0.0
	}

	return &NeuralPulse{
		eng:       eng,
		nodes:     nodes,
		pulsePos:  pulsePos,
		pulseVel:  pulseVel,
		targetIdx: 1,
	}
}

func (n *NeuralPulse) Init() tea.Cmd {
	return anim.FPS(30)
}

func (n *NeuralPulse) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case anim.TickMsg:
		n.tick++

		// Target cycles: 0 -> 1 -> 2 -> 3 -> 4 -> 0
		target := float32(n.targetIdx)

		// Animate pulse position toward target using spring physics
		n.pulsePos[0], n.pulseVel[0] = n.eng.SpringUpdate(
			n.pulsePos[0], n.pulseVel[0], target,
			0.033, 3.0, 0.6,
		)

		// Check if pulse reached target (close enough)
		diff := n.pulsePos[0] - target
		if diff < 0 {
			diff = -diff
		}
		if diff < 0.1 {
			n.targetIdx = (n.targetIdx + 1) % len(n.nodes)
		}

		return n, anim.FPS(30)
	}
	return n, nil
}

func (n *NeuralPulse) View() string {
	nodeStyle := lipgloss.NewStyle().Foreground(theme.Secondary).Bold(true)
	lineStyle := lipgloss.NewStyle().Foreground(theme.Dim)
	pulseStyle := lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	activeNodeStyle := lipgloss.NewStyle().Foreground(theme.Primary).Bold(true)

	// Calculate which segment the pulse is on
	pulseFloat := n.pulsePos[0]
	if pulseFloat < 0 {
		pulseFloat = 0
	}
	if pulseFloat > float32(len(n.nodes)-1) {
		pulseFloat = float32(len(n.nodes) - 1)
	}
	pulseSegment := int(pulseFloat)
	pulseFrac := pulseFloat - float32(pulseSegment)

	// Build output line by line
	var lines []string

	// Draw each node and connection on the same line
	const connWidth = 8 // width of connection between nodes

	// First row: node labels
	var labelRow strings.Builder
	for i, node := range n.nodes {
		label := fmt.Sprintf("[%s]", node)
		if i == pulseSegment || (i == pulseSegment+1 && pulseFrac > 0.5) {
			labelRow.WriteString(activeNodeStyle.Render(label))
		} else {
			labelRow.WriteString(nodeStyle.Render(label))
		}
		if i < len(n.nodes)-1 {
			// Add spacing for connection
			labelRow.WriteString(strings.Repeat(" ", connWidth))
		}
	}
	lines = append(lines, labelRow.String())

	// Second row: connections with pulse
	var connRow strings.Builder
	for i := 0; i < len(n.nodes); i++ {
		// Space for node bracket width
		nodeLabel := fmt.Sprintf("[%s]", n.nodes[i])
		connRow.WriteString(strings.Repeat(" ", len(nodeLabel)))

		if i < len(n.nodes)-1 {
			// Draw connection line
			for j := 0; j < connWidth; j++ {
				fracInConn := float32(j) / float32(connWidth)
				// Check if pulse is on this segment and at this position
				if i == pulseSegment && fracInConn >= pulseFrac-0.15 && fracInConn <= pulseFrac+0.15 {
					connRow.WriteString(pulseStyle.Render("\u25CF")) // filled circle
				} else {
					connRow.WriteString(lineStyle.Render("\u2500")) // horizontal line
				}
			}
		}
	}
	lines = append(lines, connRow.String())

	// Third row: direction arrows
	var arrowRow strings.Builder
	for i := 0; i < len(n.nodes); i++ {
		nodeLabel := fmt.Sprintf("[%s]", n.nodes[i])
		arrowRow.WriteString(strings.Repeat(" ", len(nodeLabel)))
		if i < len(n.nodes)-1 {
			arrow := strings.Repeat(" ", connWidth/2-1) + "\u25B6" + strings.Repeat(" ", connWidth/2)
			arrowRow.WriteString(lineStyle.Render(arrow))
		}
	}
	lines = append(lines, arrowRow.String())

	title := lipgloss.NewStyle().Foreground(theme.BrightTxt).Bold(true).Render("NeuralPulse")
	subtitle := lipgloss.NewStyle().Foreground(theme.Muted).Render(
		fmt.Sprintf(" target=%s", n.nodes[n.targetIdx]),
	)

	return title + subtitle + "\n" + strings.Join(lines, "\n")
}

func (n *NeuralPulse) Name() string {
	return "NeuralPulse"
}

func (n *NeuralPulse) Description() string {
	return "Pulses along graph edges using springs.wasm"
}

func (n *NeuralPulse) Category() Category {
	return CatAgent
}
