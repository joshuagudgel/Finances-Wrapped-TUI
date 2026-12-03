package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
)

const (
	tableGutterWidth  = 2
	tableFallbackRows = 10
	// tableAppChromeLines is the app title and its trailing blank line, written by View() before any screen.
	tableAppChromeLines = 2
	// tableHeaderChromeLines is the column header line and the scroll position line.
	tableHeaderChromeLines = 2
)

// tableColumn describes one column of a table.
type tableColumn struct {
	Title      string
	Width      int
	AlignRight bool
}

// tableCell is one value in a row. A zero Style leaves the text unstyled.
type tableCell struct {
	Text  string
	Style lipgloss.Style
}

// tableRow is one line of a table. Cells are matched to columns by index.
type tableRow struct {
	Cells    []tableCell
	Selected bool
}

// tableDisplay renders a scrollable, column-aligned list as the body of a screen.
type tableDisplay struct {
	Columns     []tableColumn
	Rows        []tableRow
	Cursor      int
	Height      int // data rows that fit; see tableHeight
	MultiSelect bool
	Empty       string
}

func (t tableDisplay) render() string {
	var b strings.Builder

	titles := make([]string, len(t.Columns))
	for i, col := range t.Columns {
		titles[i] = headerStyle.Render(fitCell(col.Title, col.Width, col.AlignRight))
	}
	b.WriteString(strings.Repeat(" ", tableGutterWidth) + strings.Join(titles, " | ") + "\n")

	if len(t.Rows) == 0 {
		b.WriteString(faintStyle.Render(t.Empty) + "\n")
		return b.String()
	}

	start, end := visibleWindow(len(t.Rows), t.Cursor, t.Height)
	for i := start; i < end; i++ {
		b.WriteString(enumeratorStyle.MarginRight(0).Render(t.gutter(i)) + t.rowText(t.Rows[i]) + "\n")
	}

	if end-start < len(t.Rows) {
		b.WriteString(faintStyle.Render(fmt.Sprintf("(%d/%d)", t.Cursor+1, len(t.Rows))) + "\n")
	}

	return b.String()
}

// gutter returns the two-character selection marker for a row: multi-select mark, then cursor.
func (t tableDisplay) gutter(i int) string {
	cursor := " "
	if i == t.Cursor {
		cursor = ">"
	}
	if !t.MultiSelect {
		return cursor + " "
	}
	mark := " "
	if t.Rows[i].Selected {
		mark = "✓"
	}
	return mark + cursor
}

// rowText pads and styles each cell to its column width. Missing cells render blank.
func (t tableDisplay) rowText(r tableRow) string {
	cells := make([]string, len(t.Columns))
	for i, col := range t.Columns {
		var cell tableCell
		if i < len(r.Cells) {
			cell = r.Cells[i]
		}
		cells[i] = cell.Style.Render(fitCell(cell.Text, col.Width, col.AlignRight))
	}
	return strings.Join(cells, " | ")
}

// visibleWindow returns the [start, end) row range to draw, keeping the cursor near the middle.
// A non-positive height shows every row.
func visibleWindow(total, cursor, height int) (start, end int) {
	if height <= 0 || total <= height {
		return 0, total
	}
	start = cursor - height/2
	if start < 0 {
		start = 0
	}
	if start > total-height {
		start = total - height
	}
	return start, start + height
}

// tableHeight returns how many data rows fit in windowHeight after the app title,
// the multi-select line, the screen chrome (sc without its body), and the table chrome.
func tableHeight(windowHeight int, multiSelect bool, sc screen) int {
	// The screen ends with a blank line, so one extra row is reserved beyond the newlines counted.
	reserved := tableAppChromeLines + tableHeaderChromeLines + strings.Count(sc.render(), "\n") + 1
	if multiSelect {
		reserved++
	}
	rows := windowHeight - reserved
	if rows <= 0 {
		return tableFallbackRows
	}
	return rows
}

// fitCell truncates text to width runes (ending in "...") and pads it to exactly width.
// Padding is applied to plain text so that styling can be added afterwards without breaking alignment.
func fitCell(text string, width int, alignRight bool) string {
	text = truncateText(text, width)
	pad := strings.Repeat(" ", width-utf8.RuneCountInString(text))
	if alignRight {
		return pad + text
	}
	return text + pad
}

// truncateText shortens text to at most max runes, using "..." as the ellipsis when it is cut.
func truncateText(text string, max int) string {
	if utf8.RuneCountInString(text) <= max {
		return text
	}
	return string([]rune(text)[:max-3]) + "..."
}
