package ui

import (
	"strings"
	"testing"
)

func TestScreenRenderSectionOrder(t *testing.T) {
	out := screen{
		Title:  "TITLE",
		Body:   "BODY",
		Notice: notice{Text: "NOTICE", Kind: noticeError},
		Hints:  []hint{{Key: "Esc", Label: "Back"}},
	}.render()

	sections := []string{"TITLE", "BODY", "NOTICE", "Esc: Back"}
	last := -1
	for _, s := range sections {
		idx := strings.Index(out, s)
		if idx < 0 {
			t.Fatalf("expected %q in output: %q", s, out)
		}
		if idx <= last {
			t.Fatalf("%q rendered out of order in output: %q", s, out)
		}
		last = idx
	}
}

func TestScreenRenderOmitsEmptyNotice(t *testing.T) {
	out := screen{Title: "TITLE", Body: "BODY"}.render()
	if strings.Contains(out, "\n\n\n") {
		t.Fatalf("empty notice should not add extra spacing: %q", out)
	}
}

func TestMenuDisplayLayouts(t *testing.T) {
	items := []menuItem{{Key: "t", Label: "Transactions"}}

	labelKey := menuDisplay{Items: items, Layout: menuLayoutLabelKey}.render()
	if !strings.Contains(labelKey, "Transactions ('t')") {
		t.Errorf("label-key layout: got %q", labelKey)
	}

	keyLabel := menuDisplay{Items: items, Layout: menuLayoutKeyLabel}.render()
	if !strings.Contains(keyLabel, "t: Transactions") {
		t.Errorf("key-label layout: got %q", keyLabel)
	}
}
