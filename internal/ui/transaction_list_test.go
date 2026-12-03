package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestVisibleWindow(t *testing.T) {
	tests := []struct {
		name                string
		total, cursor, size int
		wantStart, wantEnd  int
	}{
		{"everything fits", 5, 3, 10, 0, 5},
		{"cursor near top", 100, 0, 10, 0, 10},
		{"cursor centred", 100, 50, 10, 45, 55},
		{"cursor at bottom clamps", 100, 99, 10, 90, 100},
		{"non-positive height shows all", 5, 2, 0, 0, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end := visibleWindow(tt.total, tt.cursor, tt.size)
			if start != tt.wantStart || end != tt.wantEnd {
				t.Fatalf("visibleWindow(%d, %d, %d) = (%d, %d), want (%d, %d)",
					tt.total, tt.cursor, tt.size, start, end, tt.wantStart, tt.wantEnd)
			}
		})
	}
}

func TestTransactionListKeepsColumnsAligned(t *testing.T) {
	list := transactionList{
		Rows: []txRow{
			{Date: "01/02/2024", Description: "Café ünïcode merchant with a very long description", Amount: -12.5, Category: "Dining", Type: "Debit"},
			{Date: "01/03/2024", Description: "Short", Amount: 1234.5, Category: "Ünïcode category name", Type: "Credit card payment"},
		},
		Height: 10,
	}

	wantWidth := txGutterWidth + 12 + 40 + 12 + 20 + 15 + 4*len(" | ")
	for _, line := range strings.Split(strings.TrimSuffix(list.render(), "\n"), "\n") {
		if got := lipgloss.Width(line); got != wantWidth {
			t.Fatalf("line width %d, want %d: %q", got, wantWidth, line)
		}
	}
}

func TestTransactionListRowsFitWindow(t *testing.T) {
	const windowHeight = 20
	sc := screen{Title: "All Transactions", Hints: []hint{{Key: "Esc", Label: "Menu"}}}

	list := transactionList{
		Rows:   make([]txRow, 50),
		Height: transactionListRows(windowHeight, false, sc),
	}
	sc.Body = list.render()

	full := appNameStyle.Render("Finances Wrapped") + "\n\n" + sc.render()
	if lines := strings.Count(full, "\n") + 1; lines > windowHeight {
		t.Fatalf("rendered %d lines in a %d line window", lines, windowHeight)
	}
}
