package main

import (
	"image/color"
	"testing"
)

func TestParseFontColor(t *testing.T) {
	got, err := parseFontColor("#12aBcF")
	if err != nil {
		t.Fatal(err)
	}
	want := color.NRGBA{R: 0x12, G: 0xab, B: 0xcf, A: 255}
	if got != want {
		t.Fatalf("parseFontColor() = %#v, want %#v", got, want)
	}

	if _, err := parseFontColor("not-a-color"); err == nil {
		t.Fatal("expected invalid font color to be rejected")
	}
}
