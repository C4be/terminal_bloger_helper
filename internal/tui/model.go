// Package tui contains the terminal user interface.
package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Model is the minimal Bubble Tea model reserved for the future interactive UI.
type Model struct {
	message string
}

// NewModel creates the placeholder terminal model.
func NewModel() Model {
	return Model{message: "Terminal UI is not implemented yet."}
}

// Init implements tea.Model.
func (Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	return lipgloss.NewStyle().Bold(true).Render(m.message) + "\n"
}
