package anim

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// TickMsg carries the current time for animation frames.
type TickMsg time.Time

// Tick returns a command that sends a TickMsg at the given interval.
func Tick(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

// FPS returns a tick command at the given frames per second.
func FPS(fps int) tea.Cmd {
	return Tick(time.Second / time.Duration(fps))
}

// Lerp linearly interpolates between a and b by t (0..1).
func Lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

// Clamp restricts v to [lo, hi].
func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ClampInt restricts v to [lo, hi].
func ClampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
