package gui

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"image-signer/internal/annotator"
)

// Run starts the native Image Signer window and blocks until it closes.
func Run() error {
	application := app.NewWithID("dev.imagesigner.app")
	preferences := application.Preferences()
	window := application.NewWindow("Image Signer")
	window.Resize(fyne.NewSize(640, 580))

	input := widget.NewEntry()
	input.SetPlaceHolder("Select a FITS or TIFF image")
	output := widget.NewEntry()
	output.SetPlaceHolder("Annotated copy path")

	dateTime := widget.NewEntry()
	dateTime.SetText(time.Now().Format("2006-01-02 15:04:05"))
	autoMetadata := annotator.Metadata{DateTime: dateTime.Text}
	updatingFromMetadata := false
	instrument := widget.NewEntry()
	instrument.SetText(preferences.String("instrument"))
	instrument.OnChanged = func(value string) {
		if !updatingFromMetadata {
			preferences.SetString("instrument", value)
		}
	}
	exposure := widget.NewEntry()
	location := widget.NewEntry()
	location.SetText(preferences.String("location"))
	location.OnChanged = func(value string) {
		if !updatingFromMetadata {
			preferences.SetString("location", value)
		}
	}
	processing := widget.NewEntry()
	processing.SetText(preferences.String("processing"))
	processing.OnChanged = func(value string) {
		if !updatingFromMetadata {
			preferences.SetString("processing", value)
		}
	}
	author := widget.NewEntry()
	author.SetText(preferences.String("author"))
	author.OnChanged = func(value string) {
		if !updatingFromMetadata {
			preferences.SetString("author", value)
		}
	}
	copyright := widget.NewEntry()
	copyright.SetText(preferences.String("copyright"))
	copyright.OnChanged = func(value string) {
		if !updatingFromMetadata {
			preferences.SetString("copyright", value)
		}
	}

	corner := widget.NewSelect([]string{"bottom-right", "bottom-left", "top-right", "top-left"}, nil)
	corner.SetSelected("bottom-right")
	fontSize := widget.NewSelect([]string{
		"Small (18)", "Medium (22)", "Large (26)", "Extra large (30)", "Huge (34)",
	}, nil)
	fontSize.SetSelected(fontSizeOption(preferences.IntWithFallback("font-size", 22)))
	selectedSize, err := selectedFontSize(fontSize.Selected)
	if err != nil {
		return fmt.Errorf("load preferred font size: %w", err)
	}
	preferences.SetInt("font-size", selectedSize)
	fontSize.OnChanged = func(value string) {
		size, err := selectedFontSize(value)
		if err != nil {
			dialog.ShowError(err, window)
			return
		}
		preferences.SetInt("font-size", size)
	}
	fontColor := color.Color(color.White)
	fontSwatch := canvas.NewRectangle(fontColor)
	fontSwatch.SetMinSize(fyne.NewSize(36, 24))
	fontSwatch.StrokeColor = color.Gray{Y: 128}
	fontSwatch.StrokeWidth = 1
	chooseFontColor := widget.NewButton("Choose...", func() {
		picker := dialog.NewColorPicker("Choose font color", "Select the textbox font color.", func(selected color.Color) {
			fontColor = selected
			fontSwatch.FillColor = selected
			fontSwatch.Refresh()
		}, window)
		picker.SetColor(fontColor)
		picker.Show()
	})
	autoOutput := ""

	browseInput := widget.NewButton("Browse...", func() {
		fileDialog := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, window)
				return
			}
			if reader == nil {
				return
			}
			path := reader.URI().Path()
			if err := reader.Close(); err != nil {
				dialog.ShowError(fmt.Errorf("close selected file: %w", err), window)
				return
			}
			input.SetText(path)
			detected, err := annotator.ReadMetadata(path)
			if err != nil {
				dialog.ShowError(err, window)
				detected = annotator.Metadata{}
			}
			if detected.DateTime == "" {
				detected.DateTime = time.Now().Format("2006-01-02 15:04:05")
			}
			updatingFromMetadata = true
			autoMetadata = annotator.Metadata{
				DateTime:   updateAutoValue(dateTime, autoMetadata.DateTime, detected.DateTime),
				Location:   updateAutoValue(location, autoMetadata.Location, detected.Location),
				Instrument: updateAutoValue(instrument, autoMetadata.Instrument, detected.Instrument),
				Exposure:   updateAutoValue(exposure, autoMetadata.Exposure, detected.Exposure),
				Processing: updateAutoValue(processing, autoMetadata.Processing, detected.Processing),
				Author:     updateAutoValue(author, autoMetadata.Author, detected.Author),
				Copyright:  updateAutoValue(copyright, autoMetadata.Copyright, detected.Copyright),
			}
			updatingFromMetadata = false
			if output.Text == "" || output.Text == autoOutput {
				autoOutput = annotator.DefaultOutputPath(path)
				output.SetText(autoOutput)
			}
		}, window)
		fileDialog.SetFilter(storage.NewExtensionFileFilter([]string{".fits", ".fit", ".fts", ".tif", ".tiff"}))
		fileDialog.Show()
	})
	browseOutput := widget.NewButton("Choose folder...", func() {
		fileDialog := dialog.NewFolderOpen(func(folder fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, window)
				return
			}
			if folder == nil {
				return
			}
			name := filepath.Base(annotator.DefaultOutputPath(input.Text))
			output.SetText(filepath.Join(folder.Path(), name))
			autoOutput = output.Text
		}, window)
		fileDialog.Show()
	})

	status := widget.NewLabel("Original image files are never modified.")
	createAnnotatedCopy := func(overwrite bool) {
		size, err := selectedFontSize(fontSize.Selected)
		if err != nil {
			dialog.ShowError(err, window)
			return
		}
		err = annotator.Annotate(annotator.Config{
			Input:     input.Text,
			Output:    output.Text,
			Corner:    corner.Selected,
			FontSize:  size,
			FontColor: fontColor,
			Overwrite: overwrite,
			Metadata: annotator.Metadata{
				DateTime:   dateTime.Text,
				Location:   location.Text,
				Instrument: instrument.Text,
				Exposure:   exposure.Text,
				Processing: processing.Text,
				Author:     author.Text,
				Copyright:  copyright.Text,
			},
		})
		if err != nil {
			status.SetText("Could not create annotated copy.")
			dialog.ShowError(err, window)
			return
		}
		status.SetText("Created " + output.Text)
	}
	create := widget.NewButton("Create annotated copy", func() {
		if output.Text == "" && input.Text != "" {
			autoOutput = annotator.DefaultOutputPath(input.Text)
			output.SetText(autoOutput)
		}
		info, err := os.Lstat(output.Text)
		if err == nil {
			if info.IsDir() {
				dialog.ShowError(fmt.Errorf("output path is a directory: %s", output.Text), window)
				return
			}
			dialog.ShowConfirm(
				"Overwrite existing file?",
				fmt.Sprintf("%s already exists. Replace it?", output.Text),
				func(confirmed bool) {
					if confirmed {
						createAnnotatedCopy(true)
					}
				},
				window,
			)
			return
		}
		if !os.IsNotExist(err) {
			dialog.ShowError(fmt.Errorf("check output path: %w", err), window)
			return
		}
		createAnnotatedCopy(false)
	})

	form := widget.NewForm(
		widget.NewFormItem("Date/time", dateTime),
		widget.NewFormItem("Location", location),
		widget.NewFormItem("Instrument", instrument),
		widget.NewFormItem("Exposure", exposure),
		widget.NewFormItem("Processing", processing),
		widget.NewFormItem("Author", author),
		widget.NewFormItem("Copyright", copyright),
		widget.NewFormItem("Textbox corner", corner),
		widget.NewFormItem("Font size", fontSize),
		widget.NewFormItem("Font color", container.NewHBox(fontSwatch, chooseFontColor)),
	)
	inputRow := container.NewBorder(nil, nil, nil, browseInput, input)
	outputRow := container.NewBorder(nil, nil, nil, browseOutput, output)
	window.SetContent(container.NewVBox(
		widget.NewLabelWithStyle("Create an annotated copy of a FITS or TIFF image.", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewForm(
			widget.NewFormItem("Input image", inputRow),
			widget.NewFormItem("Output copy", outputRow),
		),
		form,
		create,
		status,
	))
	window.ShowAndRun()
	return nil
}

func updateAutoValue(entry *widget.Entry, previous, detected string) string {
	if entry.Text == "" || entry.Text == previous {
		entry.SetText(detected)
	}
	return detected
}

func selectedFontSize(value string) (int, error) {
	switch value {
	case "Small (18)":
		return 18, nil
	case "Medium (22)":
		return 22, nil
	case "Large (26)":
		return 26, nil
	case "Extra large (30)":
		return 30, nil
	case "Huge (34)":
		return 34, nil
	default:
		return 0, fmt.Errorf("select a valid textbox font size: %q", value)
	}
}

func fontSizeOption(size int) string {
	switch size {
	case 18:
		return "Small (18)"
	case 26:
		return "Large (26)"
	case 30:
		return "Extra large (30)"
	case 34:
		return "Huge (34)"
	default:
		return "Medium (22)"
	}
}
