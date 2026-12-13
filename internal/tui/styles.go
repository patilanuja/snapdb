// Package tui is the Bubble Tea state machine and Lip Gloss view for snapdb.
// It never shells out. It reaches the engine only through tea.Cmd messages.
package tui

import "github.com/charmbracelet/lipgloss"

// Styles shared by the view.
var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	helpStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)
