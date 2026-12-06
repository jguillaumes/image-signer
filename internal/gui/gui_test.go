package gui

import "testing"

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
