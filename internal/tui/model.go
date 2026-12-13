package tui

import tea "github.com/charmbracelet/bubbletea"

// Model is the root Bubble Tea model.
type Model struct {
	quitting bool
}

// New returns an initial Model.
func New() Model { return Model{} }

// Init implements tea.Model.
func (m Model) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	if m.quitting {
		return ""
	}
	return titleStyle.Render("snapdb") + "\n" + helpStyle.Render("[q] quit") + "\n"
}
