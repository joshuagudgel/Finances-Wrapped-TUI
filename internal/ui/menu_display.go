package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type menuItem struct {
	Key   string
	Label string
}

type menuLayout int

const (
	// menuLayoutLabelKey renders "Label ('k')".
	menuLayoutLabelKey menuLayout = iota
	// menuLayoutKeyLabel renders "k: Label".
	menuLayoutKeyLabel
)

// menuDisplay renders a titled list of items, each opened by pressing its key.
type menuDisplay struct {
	Title     string
	Items     []menuItem
	Layout    menuLayout
	ItemStyle lipgloss.Style
	Notice    notice
	Hints     []hint
}

func (d menuDisplay) render() string {
	var b strings.Builder
	for _, item := range d.Items {
		line := fmt.Sprintf("%s ('%s')", item.Label, item.Key)
		if d.Layout == menuLayoutKeyLabel {
			line = item.Key + ": " + item.Label
		}
		b.WriteString(d.ItemStyle.Render(line) + "\n")
	}

	return screen{
		Title:  d.Title,
		Body:   b.String(),
		Notice: d.Notice,
		Hints:  d.Hints,
	}.render()
}

var mainMenuItems = []menuItem{
	{Key: "b", Label: "Bank Statement Management"},
	{Key: "a", Label: "Analytics"},
	{Key: "r", Label: "Settings"},
	{Key: "q", Label: "Quit"},
}

var bankStatementMenuItems = []menuItem{
	{Key: "i", Label: "Import Bank Statement"},
	{Key: "b", Label: "Manage Bank Statements"},
	{Key: "c", Label: "Manage Categories"},
	{Key: "t", Label: "Manage All Transactions"},
}

var snapshotOptionItems = []menuItem{
	{Key: "s", Label: "Save Snapshot"},
	{Key: "l", Label: "Load Snapshot"},
}

func snapshotNotice(msg string) notice {
	switch {
	case msg == "":
		return notice{}
	case strings.Contains(msg, "successfully"):
		return notice{Text: msg, Kind: noticeSuccess}
	default:
		return notice{Text: msg, Kind: noticeWarning}
	}
}
