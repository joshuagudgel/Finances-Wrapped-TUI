package ui

import (
	"fmt"
	"strings"
	"testing"
)

func TestFormFieldShowsErrorLine(t *testing.T) {
	f := formField{Label: "Amount:", Value: "abc", Error: "must be a number"}

	if out := f.render(); !strings.Contains(out, "⚠ must be a number") {
		t.Errorf("expected error line in render output, got:\n%s", out)
	}
	if out := (formField{Label: "Amount:", Value: "12"}).render(); strings.Contains(out, "⚠") {
		t.Errorf("did not expect error line without Error, got:\n%s", out)
	}
}

func TestFormFieldShowsSwatchDot(t *testing.T) {
	if out := (formField{Label: "Color Code:", Value: "#FF5733", Swatch: "#FF5733"}).render(); !strings.Contains(out, "●") {
		t.Errorf("expected swatch dot when Swatch is set, got:\n%s", out)
	}
	if out := (formField{Label: "Color Code:", Value: "#FF5733"}).render(); strings.Contains(out, "●") {
		t.Errorf("did not expect swatch dot without Swatch, got:\n%s", out)
	}
}

func TestFormFieldDropdownWindowFollowsSelection(t *testing.T) {
	var options []string
	for i := 0; i < 12; i++ {
		options = append(options, fmt.Sprintf("Option%02d", i))
	}
	f := formField{Label: "Category:", Editing: true, Dropdown: true, Options: options, Selected: 9}

	out := f.renderOptions()
	if !strings.Contains(out, "Option09") {
		t.Errorf("selected option should be visible, got:\n%s", out)
	}
	if strings.Contains(out, "Option00") {
		t.Errorf("options far from selection should be scrolled out, got:\n%s", out)
	}
	if !strings.Contains(out, "(10/12)") {
		t.Errorf("expected position indicator (10/12), got:\n%s", out)
	}
}
