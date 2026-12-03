package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	txGutterWidth  = 2
	txFallbackRows = 10
	// txAppChromeLines is the app title and its trailing blank line, written by View() before any screen.
	txAppChromeLines = 2
	// txTableChromeLines is the column header line and the scroll position line.
	txTableChromeLines = 2
)

var txColumnWidths = [5]int{12, 40, 12, 20, 15}

var txColumnTitles = [5]string{"Date", "Description", "Amount", "Category", "Type"}

// txRow is the display data for one transaction line.
type txRow struct {
	Date        string
	Description string
	Amount      float64
	Category    string
	Type        string
	Selected    bool
}

// transactionList renders a scrollable, column-aligned transaction table as the body of a screen.
type transactionList struct {
	Rows        []txRow
	Cursor      int
	Height      int // data rows that fit; see transactionListRows
	MultiSelect bool
	Empty       string
}

func (l transactionList) render() string {
	var b strings.Builder

	var titles [5]string
	for i, title := range txColumnTitles {
		titles[i] = headerStyle.Render(fitCell(title, txColumnWidths[i], i == 2))
	}
	b.WriteString(strings.Repeat(" ", txGutterWidth) + strings.Join(titles[:], " | ") + "\n")

	if len(l.Rows) == 0 {
		b.WriteString(faintStyle.Render(l.Empty) + "\n")
		return b.String()
	}

	start, end := visibleWindow(len(l.Rows), l.Cursor, l.Height)
	for i := start; i < end; i++ {
		b.WriteString(enumeratorStyle.MarginRight(0).Render(l.gutter(i)) + txRowText(l.Rows[i]) + "\n")
	}

	if end-start < len(l.Rows) {
		b.WriteString(faintStyle.Render(fmt.Sprintf("(%d/%d)", l.Cursor+1, len(l.Rows))) + "\n")
	}

	return b.String()
}

// gutter returns the two-character selection marker for a row: multi-select mark, then cursor.
func (l transactionList) gutter(i int) string {
	cursor := " "
	if i == l.Cursor {
		cursor = ">"
	}
	if !l.MultiSelect {
		return cursor + " "
	}
	mark := " "
	if l.Rows[i].Selected {
		mark = "✓"
	}
	return mark + cursor
}

func txRowText(r txRow) string {
	cells := [5]string{
		fitCell(r.Date, txColumnWidths[0], false),
		fitCell(r.Description, txColumnWidths[1], false),
		fitCell(fmt.Sprintf("%.2f", r.Amount), txColumnWidths[2], true),
		fitCell(r.Category, txColumnWidths[3], false),
		fitCell(r.Type, txColumnWidths[4], false),
	}
	return strings.Join(cells[:], " | ")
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

// transactionListRows returns how many data rows fit in windowHeight after the app title,
// the multi-select line, the screen chrome (sc without its body), and the table chrome.
func transactionListRows(windowHeight int, multiSelect bool, sc screen) int {
	// The screen ends with a blank line, so one extra row is reserved beyond the newlines counted.
	reserved := txAppChromeLines + txTableChromeLines + strings.Count(sc.render(), "\n") + 1
	if multiSelect {
		reserved++
	}
	rows := windowHeight - reserved
	if rows <= 0 {
		return txFallbackRows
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
