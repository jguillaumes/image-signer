package gui

import (
	"image/color"
	"path/filepath"
	"runtime"
	"testing"

	qt "github.com/mappu/miqt/qt6"
	"image-signer/internal/annotator"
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

func TestTextboxCornerPreference(t *testing.T) {
	for _, value := range []string{"bottom-right", "bottom-left", "top-right", "top-left"} {
		if got := textboxCornerOption(value); got != value {
			t.Errorf("textboxCornerOption(%q) = %q, want %q", value, got, value)
		}
	}
	if got := textboxCornerOption("invalid"); got != "bottom-right" {
		t.Errorf("textboxCornerOption(invalid) = %q, want bottom-right", got)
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

func TestUpdateAutoValue(t *testing.T) {
	tests := []struct {
		name     string
		current  string
		previous string
		detected string
		want     string
	}{
		{name: "fill empty field", detected: "new value", want: "new value"},
		{name: "refresh previous detection", current: "old value", previous: "old value", detected: "new value", want: "new value"},
		{name: "preserve user edit", current: "manual value", previous: "old value", detected: "new value", want: "manual value"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := updateAutoValue(test.current, test.previous, test.detected); got != test.want {
				t.Errorf("updateAutoValue() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestConflictingFITSMetadata(t *testing.T) {
	detected := annotator.Metadata{
		DateTime:   "2026-12-05T13:10:57",
		Instrument: "ASI585MC",
		Exposure:   "300 s",
	}
	conflicts := conflictingFITSMetadata(
		"2026-12-04 20:00:00",
		"Manual Camera",
		"300 s",
		detected,
	)
	if len(conflicts) != 2 {
		t.Fatalf("conflicts = %#v, want date/time and instrument", conflicts)
	}
	if conflicts[0].Label != "Date/time" || conflicts[1].Label != "Instrument" {
		t.Errorf("conflict labels = %q, %q", conflicts[0].Label, conflicts[1].Label)
	}

	if got := conflictingFITSMetadata("", "", "", detected); len(got) != 0 {
		t.Errorf("blank GUI values should not create conflicts: %#v", got)
	}
	detected.DateTime = ""
	if got := conflictingFITSMetadata("2026-12-04 20:00:00", "", "", detected); len(got) != 0 {
		t.Errorf("blank FITS values should not create conflicts: %#v", got)
	}
}

func TestFITSExtension(t *testing.T) {
	for _, path := range []string{"image.fit", "image.fits", "image.fts"} {
		if !isFITSExtension(path) {
			t.Errorf("isFITSExtension(%q) = false, want true", path)
		}
	}
	if isFITSExtension("image.tif") {
		t.Error("isFITSExtension(\"image.tif\") = true, want false")
	}
}

func TestOutputPathForFormat(t *testing.T) {
	tests := []struct {
		path   string
		input  string
		format string
		want   string
	}{
		{path: "/tmp/annotated.tif", input: "/tmp/source.tif", format: "jpeg", want: "/tmp/annotated.jpg"},
		{path: "/tmp/annotated.jpg", input: "/tmp/source.tif", format: "tiff", want: "/tmp/annotated.tif"},
		{path: "/tmp/annotated.tif", input: "/tmp/source.tif", format: "png", want: "/tmp/annotated.png"},
		{path: "/tmp/annotated", input: "/tmp/source.tiff", format: "jpeg", want: "/tmp/annotated.jpg"},
	}
	for _, test := range tests {
		if got := outputPathForFormat(test.path, test.input, test.format); got != test.want {
			t.Errorf("outputPathForFormat(%q, %q, %q) = %q, want %q",
				test.path, test.input, test.format, got, test.want)
		}
	}
}

func TestOutputFolderPath(t *testing.T) {
	tests := []struct {
		name       string
		outputPath string
		fallback   string
		want       string
	}{
		{name: "uses output parent", outputPath: filepath.Join("results", "image.jpg"), fallback: "other", want: "results"},
		{name: "uses fallback for empty output", fallback: "recent-folder", want: "recent-folder"},
		{name: "uses current directory when no paths are set", want: "."},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := outputFolderPath(test.outputPath, test.fallback)
			if err != nil {
				t.Fatal(err)
			}
			if test.want == "." {
				currentDirectory, err := filepath.Abs(".")
				if err != nil {
					t.Fatal(err)
				}
				got, err = filepath.Abs(got)
				if err != nil {
					t.Fatal(err)
				}
				if got != currentDirectory {
					t.Errorf("outputFolderPath() = %q, want current directory %q", got, currentDirectory)
				}
				return
			}
			if got != test.want {
				t.Errorf("outputFolderPath() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestJPEGQualityOption(t *testing.T) {
	for _, quality := range []int{10, 40, 80, 100} {
		if got := jpegQualityOption(quality); got != quality {
			t.Errorf("jpegQualityOption(%d) = %d, want %d", quality, got, quality)
		}
	}
	for _, quality := range []int{0, 9, 41, 101} {
		if got := jpegQualityOption(quality); got != 80 {
			t.Errorf("jpegQualityOption(%d) = %d, want default 80", quality, got)
		}
	}
}

func TestInputFileFilterOption(t *testing.T) {
	for _, filter := range []string{fitsInputFilter, tiffInputFilter, jpegInputFilter, allInputFilter} {
		if got := inputFileFilterOption(filter); got != filter {
			t.Errorf("inputFileFilterOption(%q) = %q, want %q", filter, got, filter)
		}
	}
	if got := inputFileFilterOption("unknown"); got != fitsInputFilter {
		t.Errorf("inputFileFilterOption(unknown) = %q, want default %q", got, fitsInputFilter)
	}
}

func TestOutputFormatOptions(t *testing.T) {
	for _, format := range []string{"jpeg", "png", "tiff"} {
		if got := outputFormatOption(format); got != format {
			t.Errorf("outputFormatOption(%q) = %q, want %q", format, got, format)
		}
		label := outputFormatLabel(format)
		if got := outputFormatFromLabel(label); got != format {
			t.Errorf("outputFormatFromLabel(outputFormatLabel(%q)) = %q, want %q", format, got, format)
		}
	}
	if got := outputFormatOption("unknown"); got != "jpeg" {
		t.Errorf("outputFormatOption(unknown) = %q, want jpeg", got)
	}
	if got := outputFormatFromLabel("unknown"); got != "jpeg" {
		t.Errorf("outputFormatFromLabel(unknown) = %q, want jpeg", got)
	}
}

func TestQtSettingsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.ini")
	settings := qt.NewQSettings4(path, qt.QSettings__IniFormat)
	writeSettingString(settings, "author", "A. Observer")
	writeSettingString(settings, "textbox-corner", "top-left")
	writeSettingString(settings, "initial-directory", filepath.Dir(path))
	writeSettingInt(settings, "textbox-width-percent", 42)
	settings.Sync()
	if settings.Status() != qt.QSettings__NoError {
		t.Fatalf("sync settings status = %d, want no error", settings.Status())
	}
	settings.Delete()

	settings = qt.NewQSettings4(path, qt.QSettings__IniFormat)
	defer settings.Delete()
	if got := readSettingString(settings, "author", ""); got != "A. Observer" {
		t.Errorf("readSettingString(author) = %q, want A. Observer", got)
	}
	if got := readSettingInt(settings, "textbox-width-percent", 20); got != 42 {
		t.Errorf("readSettingInt(textbox-width-percent) = %d, want 42", got)
	}
	if got := readSettingString(settings, "textbox-corner", "bottom-right"); got != "top-left" {
		t.Errorf("readSettingString(textbox-corner) = %q, want top-left", got)
	}
	if got := readSettingString(settings, "initial-directory", ""); got != filepath.Dir(path) {
		t.Errorf("readSettingString(initial-directory) = %q, want %q", got, filepath.Dir(path))
	}

	for range 10 {
		readSettingString(settings, "author", "")
		readSettingInt(settings, "textbox-width-percent", 20)
		runtime.GC()
	}
}

func TestFormatDateTimeForDisplay(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "valid ISO 8601", input: "2026-12-04T23:56:52"},
		{name: "already formatted passthrough", input: "12/4/26, 11:56 PM"},
		{name: "empty string", input: ""},
		{name: "partial date only", input: "2026-12-04"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := formatDateTimeForDisplay(test.input)
			if got == "" && test.input != "" {
				t.Errorf("formatDateTimeForDisplay(%q) returned empty string", test.input)
			}
			// A valid ISO 8601 string must not come back unchanged (locale formats it differently).
			if test.name == "valid ISO 8601" && got == test.input {
				t.Errorf("formatDateTimeForDisplay(%q) = %q; expected locale-formatted result", test.input, got)
			}
			// Non-ISO inputs must come back unchanged.
			if test.name != "valid ISO 8601" && got != test.input {
				t.Errorf("formatDateTimeForDisplay(%q) = %q, want unchanged", test.input, got)
			}
		})
	}
}

func TestFormatDateTimeForDisplayWithGarbageCollection(t *testing.T) {
	for range 20 {
		formatDateTimeForDisplay("2026-12-04T23:56:52")
		runtime.GC()
		runtime.Gosched()
	}
}

func TestDeleteQUrlWithGarbageCollection(t *testing.T) {
	for range 20 {
		deleteQUrl(qt.QUrl_FromLocalFile("/tmp"))
		runtime.GC()
		runtime.Gosched()
	}
}

func TestParseFontColorPreferenceRejectsInvalidValue(t *testing.T) {
	for _, value := range []string{"", "#FFFFFF", "#GG000000"} {
		if _, err := parseFontColorPreference(value); err == nil {
			t.Errorf("parseFontColorPreference(%q) succeeded, want error", value)
		}
	}
}
