package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func keyMsg(key string) tea.KeyMsg {
	if key == "esc" {
		return tea.KeyMsg{Type: tea.KeyEsc}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
}

func TestMenuRouting(t *testing.T) {
	tests := []struct {
		name      string
		start     uint
		key       string
		wantState uint
	}{
		{"main menu opens bank statement submenu", menuView, "b", bankStatementMenuView},
		{"main menu opens settings", menuView, "r", backupView},
		{"submenu imports bank statement", bankStatementMenuView, "i", bankStatementView},
		{"submenu manages bank statements", bankStatementMenuView, "b", bankStatementListView},
		{"submenu manages all transactions", bankStatementMenuView, "t", listView},
		{"submenu esc returns to main menu", bankStatementMenuView, "esc", menuView},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := model{state: tt.start}
			next, _ := m.Update(keyMsg(tt.key))
			got := next.(model).state
			if got != tt.wantState {
				t.Fatalf("key %q from state %d: got state %d, want %d", tt.key, tt.start, got, tt.wantState)
			}
		})
	}
}
