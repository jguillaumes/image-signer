package gui

import (
	"fmt"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"image-signer/internal/annotator"
)

// Run starts the native Image Signer window and blocks until it closes.
func Run() error {
	application := app.NewWithID("dev.imagesigner.app")
	window := application.NewWindow("Image Signer")
	window.Resize(fyne.NewSize(640, 580))

	input := widget.NewEntry()
	input.SetPlaceHolder("Select a FITS or TIFF image")
	output := widget.NewEntry()
	output.SetPlaceHolder("Annotated copy path")

	dateTime := widget.NewEntry()
	dateTime.SetText(time.Now().Format("2006-01-02 15:04:05"))
	instrument := widget.NewEntry()
	exposure := widget.NewEntry()
	author := widget.NewEntry()
	copyright := widget.NewEntry()

	corner := widget.NewSelect([]string{"bottom-right", "bottom-left", "top-right", "top-left"}, nil)
	corner.SetSelected("bottom-right")
	fontSize := widget.NewSelect([]string{"Small (9)", "Medium (11)", "Large (14)"}, nil)
	fontSize.SetSelected("Medium (11)")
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
	create := widget.NewButton("Create annotated copy", func() {
		size, err := selectedFontSize(fontSize.Selected)
		if err != nil {
			dialog.ShowError(err, window)
			return
		}
		if output.Text == "" && input.Text != "" {
			autoOutput = annotator.DefaultOutputPath(input.Text)
			output.SetText(autoOutput)
		}
		err = annotator.Annotate(annotator.Config{
			Input:    input.Text,
			Output:   output.Text,
			Corner:   corner.Selected,
			FontSize: size,
			Metadata: annotator.Metadata{
				DateTime:   dateTime.Text,
				Instrument: instrument.Text,
				Exposure:   exposure.Text,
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
	})

	form := widget.NewForm(
		widget.NewFormItem("Date/time", dateTime),
		widget.NewFormItem("Instrument", instrument),
		widget.NewFormItem("Exposure", exposure),
		widget.NewFormItem("Author", author),
		widget.NewFormItem("Copyright", copyright),
		widget.NewFormItem("Textbox corner", corner),
		widget.NewFormItem("Font size", fontSize),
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

func selectedFontSize(value string) (int, error) {
	switch value {
	case "Small (9)":
		return 9, nil
	case "Medium (11)":
		return 11, nil
	case "Large (14)":
		return 14, nil
	default:
		return 0, fmt.Errorf("select a valid textbox font size: %q", value)
	}
}
