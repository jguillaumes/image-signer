package gui

import (
	"image/color"
	"testing"
)

func TestFontSizeOptions(t *testing.T) {
	tests := []struct {
		size  int
		label string
	}{
		{size: 18, label: "Small (18)"},
		{size: 22, label: "Medium (22)"},
		{size: 26, label: "Large (26)"},
		{size: 30, label: "Extra large (30)"},
		{size: 34, label: "Huge (34)"},
	}
	for _, test := range tests {
		if got := fontSizeOption(test.size); got != test.label {
			t.Errorf("fontSizeOption(%d) = %q, want %q", test.size, got, test.label)
		}
		got, err := selectedFontSize(test.label)
		if err != nil {
			t.Fatalf("selectedFontSize(%q): %v", test.label, err)
		}
		if got != test.size {
			t.Errorf("selectedFontSize(%q) = %d, want %d", test.label, got, test.size)
		}
	}
}

func TestTextboxWidthOptions(t *testing.T) {
	tests := []struct {
		percent int
		label   string
	}{
		{percent: 10, label: "Small (10%)"},
		{percent: 20, label: "Medium (20%)"},
		{percent: 30, label: "Wide (30%)"},
	}
	for _, test := range tests {
		if got := textboxWidthOption(test.percent); got != test.label {
			t.Errorf("textboxWidthOption(%d) = %q, want %q", test.percent, got, test.label)
		}
		got, err := selectedTextboxWidthPercent(test.label)
		if err != nil {
			t.Fatalf("selectedTextboxWidthPercent(%q): %v", test.label, err)
		}
		if got != test.percent {
			t.Errorf("selectedTextboxWidthPercent(%q) = %d, want %d", test.label, got, test.percent)
		}
	}
	if got := textboxWidthOption(0); got != "Medium (20%)" {
		t.Errorf("default textbox width option = %q, want Medium (20%%)", got)
	}
	if got := textboxWidthOption(42); got != "Custom (42%)" {
		t.Errorf("custom textbox width option = %q, want Custom (42%%)", got)
	}
	if got, err := selectedTextboxWidthPercent("Custom (42%)"); err != nil || got != 42 {
		t.Errorf("selectedTextboxWidthPercent(Custom (42%%)) = %d, %v; want 42, nil", got, err)
	}
	if got := textboxWidthOptions(42); len(got) != 5 || got[3] != "Custom (42%)" || got[4] != "Custom..." {
		t.Errorf("textboxWidthOptions(42) = %v, want custom value and option", got)
	}
	for _, invalid := range []string{"Custom (0%)", "Custom (101%)", "Custom (abc%)", "Custom..."} {
		if _, err := selectedTextboxWidthPercent(invalid); err == nil {
			t.Errorf("selectedTextboxWidthPercent(%q) succeeded, want error", invalid)
		}
	}
}

func TestFontColorPreferenceRoundTrip(t *testing.T) {
	want := color.NRGBA{R: 0x12, G: 0xAB, B: 0xCD, A: 0xEF}
	encoded := formatFontColorPreference(want)
	if encoded != "#12ABCDEF" {
		t.Fatalf("formatFontColorPreference() = %q, want #12ABCDEF", encoded)
	}
	got, err := parseFontColorPreference(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("parseFontColorPreference() = %#v, want %#v", got, want)
	}
}

func TestParseFontColorPreferenceRejectsInvalidValue(t *testing.T) {
	for _, value := range []string{"", "#FFFFFF", "#GG000000"} {
		if _, err := parseFontColorPreference(value); err == nil {
			t.Errorf("parseFontColorPreference(%q) succeeded, want error", value)
		}
	}
}
