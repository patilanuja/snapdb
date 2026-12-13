package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestUpdate(t *testing.T) {
	tests := []struct {
		name         string
		msg          tea.Msg
		wantQuitting bool
		wantCmd      bool
	}{
		{name: "q quits", msg: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")}, wantQuitting: true, wantCmd: true},
		{name: "ctrl+c quits", msg: tea.KeyMsg{Type: tea.KeyCtrlC}, wantQuitting: true, wantCmd: true},
		{name: "other key ignored", msg: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")}},
		{name: "non key msg ignored", msg: tea.WindowSizeMsg{Width: 80, Height: 24}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next, cmd := New().Update(tt.msg)
			m := next.(Model)
			if m.quitting != tt.wantQuitting {
				t.Errorf("quitting = %v, want %v", m.quitting, tt.wantQuitting)
			}
			if (cmd != nil) != tt.wantCmd {
				t.Errorf("cmd != nil is %v, want %v", cmd != nil, tt.wantCmd)
			}
		})
	}
}

func TestView(t *testing.T) {
	tests := []struct {
		name     string
		model    Model
		contains string
		empty    bool
	}{
		{name: "running shows help", model: New(), contains: "[q] quit"},
		{name: "quitting is empty", model: Model{quitting: true}, empty: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.model.View()
			if tt.empty && got != "" {
				t.Fatalf("View() = %q, want empty", got)
			}
			if !strings.Contains(got, tt.contains) {
				t.Errorf("View() = %q, want contains %q", got, tt.contains)
			}
		})
	}
}
