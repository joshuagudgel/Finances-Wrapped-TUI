package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type menuItem struct {
	Key    string
	Label  string
	Action func(model) (tea.Model, tea.Cmd)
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
	{Key: "b", Label: "Bank Statement Management", Action: openBankStatementMenu},
	{Key: "a", Label: "Analytics", Action: openAnalytics},
	{Key: "r", Label: "Settings", Action: openBackupView},
	{Key: "q", Label: "Quit", Action: quitApp},
}

var bankStatementMenuItems = []menuItem{
	{Key: "i", Label: "Import Bank Statement", Action: openStatementImport},
	{Key: "b", Label: "Manage Bank Statements", Action: openStatementList},
	{Key: "c", Label: "Manage Categories", Action: openCategoryList},
	{Key: "t", Label: "Manage All Transactions", Action: openAllTransactions},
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
