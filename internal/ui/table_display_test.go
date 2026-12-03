package ui

import (
	"strings"
	"testing"

	"budget-tracker-tui/internal/types"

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

func TestCategoryListShowsParentAndFollowsCursor(t *testing.T) {
	food := int64(1)
	m := model{
		windowHeight: 40,
		categories: []types.Category{
			{Id: 1, DisplayName: "Food"},
			{Id: 2, DisplayName: "Groceries", ParentId: &food},
			{Id: 3, DisplayName: "Income"},
		},
		selectedCategoryIdx: 1,
	}

	out := m.renderCategoryListView()

	if !strings.Contains(out, "Parent") {
		t.Fatalf("expected a Parent column header, got:\n%s", out)
	}
	if !strings.Contains(out, "> Groceries") {
		t.Fatalf("expected the cursor on Groceries, got:\n%s", out)
	}
	if !strings.Contains(out, "Food") || !strings.Contains(out, "Income") {
		t.Fatalf("expected category rows, got:\n%s", out)
	}
	if strings.Contains(out, "📁") || strings.Contains(out, "├─") {
		t.Fatalf("expected no hierarchy icons, got:\n%s", out)
	}
}

func TestTableKeepsColumnsAlignedWithStyledCells(t *testing.T) {
	tbl := tableDisplay{
		Columns: []tableColumn{
			{Title: "Name", Width: 10},
			{Title: "Amount", Width: 8, AlignRight: true},
			{Title: "Status", Width: 12},
		},
		Rows: []tableRow{
			{Cells: []tableCell{{Text: "Café ünïcode merchant"}, {Text: "-12.50"}, {Text: "✓ done", Style: lipgloss.NewStyle().Bold(true)}}},
			{Cells: []tableCell{{Text: "Short"}, {Text: "1234.50"}, {Text: "✗ failed"}}},
		},
		Height: 10,
	}

	wantWidth := tableGutterWidth + 10 + 8 + 12 + 2*len(" | ")
	for _, line := range strings.Split(strings.TrimSuffix(tbl.render(), "\n"), "\n") {
		if got := lipgloss.Width(line); got != wantWidth {
			t.Fatalf("line width %d, want %d: %q", got, wantWidth, line)
		}
	}
}

func TestTransactionTableRowsFitWindow(t *testing.T) {
	const windowHeight = 20
	sc := screen{Title: "All Transactions", Hints: []hint{{Key: "Esc", Label: "Menu"}}}

	tbl := tableDisplay{
		Columns: transactionColumns,
		Rows:    make([]tableRow, 50),
		Height:  tableHeight(windowHeight, false, sc),
	}
	sc.Body = tbl.render()

	full := appNameStyle.Render("Finances Wrapped") + "\n\n" + sc.render()
	if lines := strings.Count(full, "\n") + 1; lines > windowHeight {
		t.Fatalf("rendered %d lines in a %d line window", lines, windowHeight)
	}
}
