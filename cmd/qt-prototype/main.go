package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	qt "github.com/mappu/miqt/qt6"
)

func main() {
	qt.NewQApplication(os.Args)

	window := qt.NewQWidget2()
	window.SetWindowTitle("Image Signer - Qt Widgets prototype")
	window.SetFixedSize2(720, 660)
	root := qt.NewQVBoxLayout(window)
	root.SetContentsMargins(16, 16, 16, 16)
	root.SetSpacing(10)

	title := qt.NewQLabel3("Add a technical and authorial textbox to an image.")
	root.AddWidget(title.QWidget)
	root.AddWidget(qt.NewQLabel3("Qt Widgets proof of concept; image processing is not connected.").QWidget)

	input := qt.NewQLineEdit2()
	input.SetPlaceholderText("Select a FITS or TIFF image")
	output := qt.NewQLineEdit2()
	output.SetPlaceholderText("Annotated copy path")

	fileGroup := qt.NewQGroupBox4("Image files", window)
	fileForm := qt.NewQFormLayout(fileGroup.QWidget)
	inputRow := qt.NewQHBoxLayout2()
	browseInput := qt.NewQPushButton3("Browse...")
	inputRow.AddWidget(input.QWidget)
	inputRow.AddWidget(browseInput.QWidget)
	fileForm.AddRow4("Input image", inputRow.QLayout)

	outputRow := qt.NewQHBoxLayout2()
	browseOutput := qt.NewQPushButton3("Choose folder...")
	outputRow.AddWidget(output.QWidget)
	outputRow.AddWidget(browseOutput.QWidget)
	fileForm.AddRow4("Output copy", outputRow.QLayout)
	root.AddWidget(fileGroup.QWidget)

	dateTime := qt.NewQLineEdit3(time.Now().Format("2006-01-02 15:04:05"))
	location := qt.NewQLineEdit2()
	location.SetPlaceholderText("Observatory or location")
	instrument := qt.NewQLineEdit2()
	instrument.SetPlaceholderText("Telescope or camera")
	exposure := qt.NewQLineEdit2()
	exposure.SetPlaceholderText("Exposure")
	processing := qt.NewQPlainTextEdit2()
	processing.SetPlaceholderText("Describe processing, calibration, or workflow")
	processing.SetFixedHeight(72)
	author := qt.NewQLineEdit2()
	copyright := qt.NewQLineEdit2()

	corner := qt.NewQComboBox2()
	corner.AddItems([]string{"Bottom right", "Bottom left", "Top right", "Top left"})
	fontSize := qt.NewQComboBox2()
	fontSize.AddItems([]string{"Small (18)", "Medium (22)", "Large (26)", "Extra large (30)", "Huge (34)"})
	fontSize.SetCurrentText("Medium (22)")
	textboxWidth := qt.NewQComboBox2()
	textboxWidth.AddItems([]string{"Small (10%)", "Medium (20%)", "Wide (30%)", "Custom..."})
	textboxWidth.SetCurrentText("Medium (20%)")
	widthPercent := 20
	selectedWidthOption := "Medium (20%)"
	customWidthOption := ""
	customWidthPercent := 0
	textboxWidth.OnActivated(func(index int) {
		selected := textboxWidth.ItemText(index)
		switch selected {
		case "Small (10%)":
			widthPercent = 10
			selectedWidthOption = selected
		case "Medium (20%)":
			widthPercent = 20
			selectedWidthOption = selected
		case "Wide (30%)":
			widthPercent = 30
			selectedWidthOption = selected
		case "Custom...":
			var accepted bool
			value := qt.QInputDialog_GetInt6(
				window,
				"Custom textbox width",
				"Percent of image width:",
				widthPercent,
				1,
				100,
				1,
				&accepted,
			)
			if !accepted {
				textboxWidth.SetCurrentText(selectedWidthOption)
				return
			}
			widthPercent = value
			oldCustomOption := customWidthOption
			customWidthOption = fmt.Sprintf("Custom (%d%%)", value)
			if oldCustomOption == "" {
				textboxWidth.InsertItem(textboxWidth.Count()-1, customWidthOption)
			} else if oldIndex := textboxWidth.FindText(oldCustomOption); oldIndex >= 0 {
				textboxWidth.SetItemText(oldIndex, customWidthOption)
			}
			customWidthPercent = value
			selectedWidthOption = customWidthOption
		default:
			if selected == customWidthOption {
				widthPercent = customWidthPercent
				selectedWidthOption = selected
			}
		}
		textboxWidth.SetCurrentText(selectedWidthOption)
	})
	fontColor := qt.NewQLabel3("")
	fontColor.SetFixedSize2(32, 22)
	fontColor.SetStyleSheet("background-color: #ffffff; border: 1px solid palette(mid);")
	chooseColor := qt.NewQPushButton3("Choose...")

	annotationGroup := qt.NewQGroupBox4("Annotation", window)
	grid := qt.NewQGridLayout(annotationGroup.QWidget)
	grid.SetColumnStretch(1, 1)
	grid.SetColumnStretch(3, 1)
	addPair(grid, 0, "Date/time", dateTime.QWidget, "Location", location.QWidget)
	addPair(grid, 1, "Instrument", instrument.QWidget, "Exposure", exposure.QWidget)
	grid.AddWidget2(qt.NewQLabel3("Processing").QWidget, 2, 0)
	grid.AddWidget3(processing.QWidget, 2, 1, 1, 3)
	addPair(grid, 3, "Author", author.QWidget, "Copyright", copyright.QWidget)
	addPair(grid, 4, "Textbox corner", corner.QWidget, "Font size", fontSize.QWidget)
	grid.AddWidget2(qt.NewQLabel3("Textbox width").QWidget, 5, 0)
	grid.AddWidget2(textboxWidth.QWidget, 5, 1)
	grid.AddWidget2(qt.NewQLabel3("Font color").QWidget, 5, 2)
	colorRow := qt.NewQHBoxLayout2()
	colorRow.AddWidget(fontColor.QWidget)
	colorRow.AddWidget(chooseColor.QWidget)
	grid.AddLayout(colorRow.QLayout, 5, 3)
	root.AddWidget(annotationGroup.QWidget)

	status := qt.NewQLabel3("Original image files are never modified.")
	create := qt.NewQPushButton3("Create annotated copy")
	create.SetDefault(true)
	actions := qt.NewQHBoxLayout2()
	actions.AddWidget(status.QWidget)
	actions.AddWidget(create.QWidget)
	root.AddLayout(actions.QLayout)

	browseInput.OnClicked(func() {
		path := qt.QFileDialog_GetOpenFileName4(
			window,
			"Select a FITS or TIFF image",
			"",
			"FITS images (*.fits *.fit *.fts);;TIFF images (*.tif *.tiff);;All files (*)",
		)
		if path == "" {
			return
		}
		input.SetText(path)
		if output.Text() == "" {
			output.SetText(suggestedOutputPath(path))
		}
	})
	browseOutput.OnClicked(func() {
		folder := qt.QFileDialog_GetExistingDirectory3(window, "Choose output folder", "")
		if folder == "" {
			return
		}
		name := "annotated-image.fits"
		if input.Text() != "" {
			name = filepath.Base(suggestedOutputPath(input.Text()))
		}
		output.SetText(filepath.Join(folder, name))
	})
	chooseColor.OnClicked(func() {
		selected := qt.QColorDialog_GetColor3(qt.NewQColor3(255, 255, 255), window, "Choose font color")
		if selected.IsValid() {
			fontColor.SetStyleSheet(fmt.Sprintf(
				"background-color: %s; border: 1px solid palette(mid);",
				selected.Name(),
			))
		}
	})
	create.OnClicked(func() {
		status.SetText("Prototype only - connect this button to annotator.Annotate.")
	})

	window.Show()
	qt.QApplication_Exec()
}

func addPair(layout *qt.QGridLayout, row int, leftLabel string, leftField *qt.QWidget, rightLabel string, rightField *qt.QWidget) {
	layout.AddWidget2(qt.NewQLabel3(leftLabel).QWidget, row, 0)
	layout.AddWidget2(leftField, row, 1)
	layout.AddWidget2(qt.NewQLabel3(rightLabel).QWidget, row, 2)
	layout.AddWidget2(rightField, row, 3)
}

func suggestedOutputPath(input string) string {
	extension := filepath.Ext(input)
	base := strings.TrimSuffix(input, extension)
	return base + "_annotated" + extension
}
