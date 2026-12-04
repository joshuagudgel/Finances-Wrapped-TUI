package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// formOptionRows is how many dropdown options are shown at once.
const formOptionRows = 5

// formField describes one labelled input. The caller computes Value and the state flags.
type formField struct {
	Label        string
	Value        string
	Placeholder  bool     // Value is hint text rather than user data
	Active       bool     // cursor is on this field
	Editing      bool     // field is being edited or its dropdown is open
	Dropdown     bool     // show a ▼ marker when closed
	Options      []string // dropdown choices, shown while Editing
	OptionsLabel string
	Selected     int // index into Options that is highlighted
	Error        string // shown below the field, and draws the error border
	Help         string
	Swatch       string // hex colour shown as a dot after the value
}

// saveHint is the Ctrl+S hint shared by all forms. It warns when validation is blocking the save.
func saveHint(blocked bool) hint {
	if blocked {
		return hint{Key: "Ctrl+S", Label: "Save (fix errors first)"}
	}
	return hint{Key: "Ctrl+S", Label: "Save"}
}

// formSection groups related fields under an optional title.
type formSection struct {
	Title  string
	Fields []formField
}

// formDisplay renders labelled sections of fields, with an optional summary line below them.
type formDisplay struct {
	Sections []formSection
	Footer   string
}

func (f formField) style() lipgloss.Style {
	if f.Error != "" {
		if f.Editing {
			return editingErrorFieldStyle
		}
		if f.Active {
			return activeErrorFieldStyle
		}
		return errorFieldStyle
	}

	switch {
	case f.Editing:
		return selectingFieldStyle
	case f.Active:
		return activeFieldStyle
	default:
		return formFieldStyle
	}
}

func (f formField) displayValue() string {
	if f.Dropdown && !f.Editing && !f.Placeholder {
		return f.Value + " ▼"
	}
	return f.Value
}

func (f formField) render() string {
	style := f.style()
	if f.Placeholder {
		style = style.Faint(true)
	}

	var s string
	s += formLabelStyle.Render(f.Label) + "\n"
	s += style.Render(f.displayValue())
	if f.Swatch != "" {
		s += " " + lipgloss.NewStyle().Background(lipgloss.Color(f.Swatch)).Foreground(lipgloss.Color("15")).Render("●")
	}
	s += "\n"
	if f.Error != "" {
		s += faintStyle.Render("  ⚠ "+f.Error) + "\n"
	}
	if f.Help != "" {
		s += faintStyle.Render("  "+f.Help) + "\n"
	}
	if f.Editing && len(f.Options) > 0 {
		s += f.renderOptions()
	}
	return s
}

func (f formField) renderOptions() string {
	var s string
	if f.OptionsLabel != "" {
		s += faintStyle.Render(f.OptionsLabel+":") + "\n"
	}
	start, end := visibleWindow(len(f.Options), f.Selected, formOptionRows)
	for i := start; i < end; i++ {
		if i == f.Selected {
			s += enumeratorStyle.Render("> ") + headerStyle.Render(f.Options[i]) + "\n"
		} else {
			s += faintStyle.Render("  "+f.Options[i]) + "\n"
		}
	}
	if len(f.Options) > formOptionRows {
		s += faintStyle.Render(fmt.Sprintf("   (%d/%d)", f.Selected+1, len(f.Options))) + "\n"
	}
	return s
}

func (d formDisplay) render() string {
	var sections []string
	for _, sec := range d.Sections {
		var s string
		if sec.Title != "" {
			s += headerStyle.Render(sec.Title) + "\n\n"
		}
		var fields []string
		for _, f := range sec.Fields {
			fields = append(fields, f.render())
		}
		s += strings.Join(fields, "\n")
		sections = append(sections, s)
	}
	out := strings.Join(sections, "\n")
	if d.Footer != "" {
		out += "\n" + d.Footer + "\n"
	}
	return out
}
