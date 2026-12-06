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
