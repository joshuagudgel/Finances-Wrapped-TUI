package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// noticeKind selects how a screen notice is styled. The zero value is noticeWarning.
type noticeKind int

const (
	noticeWarning noticeKind = iota
	noticeSuccess
	noticeError
)

type notice struct {
	Text string
	Kind noticeKind
}

func (n notice) style() lipgloss.Style {
	switch n.Kind {
	case noticeSuccess:
		return successStyle
	case noticeError:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	default:
		return warningStyle
	}
}

type hint struct {
	Key   string
	Label string
}

// screen is the shared page layout: title, optional banner, body, notice, then key hints.
// The app-wide banner is still rendered by View(); Banner is for per-screen callouts.
type screen struct {
	Title  string
	Banner string
	Body   string
	Notice notice
	Hints  []hint
}

func (s screen) render() string {
	var b strings.Builder

	if s.Title != "" {
		b.WriteString(headerStyle.Render(s.Title) + "\n\n")
	}
	if s.Banner != "" {
		b.WriteString(s.Banner + "\n\n")
	}

	b.WriteString(s.Body)

	if s.Notice.Text != "" || len(s.Hints) > 0 {
		b.WriteString("\n")
	}
	if s.Notice.Text != "" {
		b.WriteString(s.Notice.style().Render(s.Notice.Text) + "\n\n")
	}
	if len(s.Hints) > 0 {
		b.WriteString(renderHints(s.Hints) + "\n\n")
	}

	return b.String()
}

func renderHints(hints []hint) string {
	parts := make([]string, 0, len(hints))
	for _, h := range hints {
		parts = append(parts, h.Key+": "+h.Label)
	}
	return faintStyle.Render(strings.Join(parts, " | "))
}
