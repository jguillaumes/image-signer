// Package gui builds the Qt desktop window and connects it to annotator.
package gui

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	qt "github.com/mappu/miqt/qt6"

	"image-signer/internal/annotator"
)

const (
	fitsInputFilter = "FITS images (*.fits *.fit *.fts)"
	tiffInputFilter = "TIFF images (*.tif *.tiff)"
	jpegInputFilter = "JPEG images (*.jpg *.jpeg)"
	allInputFilter  = "All files (*)"
)

// Run builds the Image Signer window and runs Qt's event loop until it closes.
func Run() error {
	qt.NewQApplication([]string{os.Args[0]})
	settings := qt.NewQSettings7("ImageSigner", "ImageSigner")
	defer settings.Delete()

	window := qt.NewQWidget2()
	window.SetWindowTitle("Image Signer")
	window.SetFixedSize2(700, 680)
	if iconPath := findAppIcon(); iconPath != "" {
		appIcon := qt.NewQIcon4(iconPath)
		window.SetWindowIcon(appIcon)
		qt.QGuiApplication_SetWindowIcon(appIcon)
		defer appIcon.Delete()
	}
	root := qt.NewQVBoxLayout(window)
	root.SetContentsMargins(12, 12, 12, 12)
	root.SetSpacing(6)

	titleLabel := qt.NewQLabel3("Add a technical and authorial textbox to a FITS, TIFF, or JPEG image.")
	root.AddWidget(titleLabel.QWidget)

	input := qt.NewQLineEdit2()
	input.SetPlaceholderText("Select a FITS, TIFF, or JPEG image")
	output := qt.NewQLineEdit2()
	output.SetPlaceholderText("Annotated copy path")
	initialDirectory := readSettingString(settings, "initial-directory", "")
	selectedInputFilter := inputFileFilterOption(readSettingString(settings, "input-file-filter", fitsInputFilter))
	rememberInitialDirectory := func(directory string) {
		initialDirectory = directory
		writeSettingString(settings, "initial-directory", directory)
	}

	fileGroup := qt.NewQGroupBox4("Image files", window)
	fileForm := qt.NewQFormLayout(fileGroup.QWidget)
	inputRow := qt.NewQHBoxLayout2()
	browseInput := qt.NewQPushButton3("Browse...")
	inputRow.AddWidget(input.QWidget)
	inputRow.AddWidget(browseInput.QWidget)
	fileForm.AddRow4("Input image", inputRow.QLayout)
	outputRow := qt.NewQHBoxLayout2()
	browseOutput := qt.NewQPushButton3("Choose folder...")
	openOutputFolder := qt.NewQPushButton3("Open folder")
	outputRow.AddWidget(output.QWidget)
	outputRow.AddWidget(browseOutput.QWidget)
	outputRow.AddWidget(openOutputFolder.QWidget)
	fileForm.AddRow4("Output copy", outputRow.QLayout)
	outputFormat := outputFormatOption(readSettingString(settings, "output-format", "jpeg"))
	outputFormatCombo := qt.NewQComboBox2()
	outputFormatCombo.AddItems([]string{"JPEG", "PNG", "TIFF"})
	outputFormatCombo.SetCurrentText(outputFormatLabel(outputFormat))
	jpegQuality := jpegQualityOption(readSettingInt(settings, "jpeg-quality", 80))
	jpegQualityLabel := qt.NewQLabel3(fmt.Sprintf("JPEG quality: %d%%", jpegQuality))
	jpegQualitySlider := qt.NewQSlider3(qt.Horizontal)
	jpegQualitySlider.SetRange(1, 10)
	jpegQualitySlider.SetSingleStep(1)
	jpegQualitySlider.SetPageStep(1)
	jpegQualitySlider.SetTickInterval(1)
	jpegQualitySlider.SetTickPosition(qt.QSlider__TicksBelow)
	jpegQualitySlider.SetValue(jpegQuality / 10)
	jpegQualitySlider.SetEnabled(outputFormat == "jpeg")
	formatRow := qt.NewQHBoxLayout2()
	formatRow.AddWidget(qt.NewQLabel3("Output format").QWidget)
	formatRow.AddWidget(outputFormatCombo.QWidget)
	formatRow.AddWidget(jpegQualitySlider.QWidget)
	formatRow.AddWidget(jpegQualityLabel.QWidget)
	fileForm.AddRowWithLayout(formatRow.QLayout)
	root.AddWidget(fileGroup.QWidget)

	titleField := qt.NewQLineEdit3(readSettingString(settings, "title", ""))
	dateTime := qt.NewQLineEdit3(time.Now().Format("2006-01-02 15:04:05"))
	location := qt.NewQLineEdit3(readSettingString(settings, "location", ""))
	instrument := qt.NewQLineEdit3(readSettingString(settings, "instrument", ""))
	exposure := qt.NewQLineEdit2()
	processing := qt.NewQPlainTextEdit3(readSettingString(settings, "processing", ""))
	processing.SetPlaceholderText("Describe processing, calibration, or workflow")
	processing.SetFixedHeight(58)
	author := qt.NewQLineEdit3(readSettingString(settings, "author", ""))
	copyright := qt.NewQLineEdit3(readSettingString(settings, "copyright", ""))

	corner := qt.NewQComboBox2()
	corner.AddItems([]string{"bottom-right", "bottom-left", "top-right", "top-left"})
	corner.SetCurrentText(textboxCornerOption(readSettingString(settings, "textbox-corner", "bottom-right")))
	fontSize := qt.NewQComboBox2()
	fontSize.AddItems([]string{
		"Small (18)", "Medium (22)", "Large (26)", "Extra large (30)", "Huge (34)",
	})
	fontSize.SetCurrentText(fontSizeOption(readSettingInt(settings, "font-size", 22)))
	widthPercent := readSettingInt(settings, "textbox-width-percent", 20)
	if widthPercent < 1 || widthPercent > 100 {
		widthPercent = 20
	}
	textboxWidth := qt.NewQComboBox2()
	setWidthOptions := func() {
		textboxWidth.Clear()
		textboxWidth.AddItems(textboxWidthOptions(widthPercent))
		textboxWidth.SetCurrentText(textboxWidthOption(widthPercent))
	}
	setWidthOptions()

	fontColorValue := readSettingString(settings, "font-color", "#FFFFFFFF")
	fontColor, err := parseFontColorPreference(fontColorValue)
	if err != nil {
		return fmt.Errorf("load preferred font color: %w", err)
	}
	fontSwatch := qt.NewQLabel3("")
	fontSwatch.SetFixedSize2(32, 22)
	setFontColorSwatch(fontSwatch, fontColor)
	chooseFontColor := qt.NewQPushButton3("Choose...")

	annotationGroup := qt.NewQGroupBox4("Annotation", window)
	grid := qt.NewQGridLayout(annotationGroup.QWidget)
	grid.SetColumnStretch(1, 1)
	grid.SetColumnStretch(3, 1)
	addPair(grid, 0, "Title", titleField.QWidget, "Date/time", dateTime.QWidget)
	addPair(grid, 1, "Location", location.QWidget, "Instrument", instrument.QWidget)
	grid.AddWidget2(qt.NewQLabel3("Exposure").QWidget, 2, 0)
	grid.AddWidget2(exposure.QWidget, 2, 1)
	grid.AddWidget3(qt.NewQLabel3("Processing").QWidget, 3, 0, 1, 1)
	grid.AddWidget3(processing.QWidget, 3, 1, 1, 3)
	addPair(grid, 4, "Author", author.QWidget, "Copyright", copyright.QWidget)
	addPair(grid, 5, "Textbox corner", corner.QWidget, "Font size", fontSize.QWidget)
	grid.AddWidget2(qt.NewQLabel3("Textbox width").QWidget, 6, 0)
	grid.AddWidget2(textboxWidth.QWidget, 6, 1)
	grid.AddWidget2(qt.NewQLabel3("Font color").QWidget, 6, 2)
	colorRow := qt.NewQHBoxLayout2()
	colorRow.AddWidget(fontSwatch.QWidget)
	colorRow.AddWidget(chooseFontColor.QWidget)
	grid.AddLayout(colorRow.QLayout, 6, 3)
	root.AddWidget(annotationGroup.QWidget)

	status := qt.NewQLabel3("Original image files are never modified.")
	create := qt.NewQPushButton3("Create annotated copy")
	create.SetDefault(true)
	actions := qt.NewQHBoxLayout2()
	actions.AddWidget(status.QWidget)
	actions.AddWidget(create.QWidget)
	root.AddLayout(actions.QLayout)

	autoMetadata := annotator.Metadata{DateTime: dateTime.Text()}
	autoOutput := ""
	defaultOutputPath := func(path string) string {
		return annotator.DefaultOutputPath(path, outputFormat)
	}
	updatingFromMetadata := false
	persistField := func(key string, value string) {
		if !updatingFromMetadata {
			writeSettingString(settings, key, value)
		}
	}
	titleField.OnTextChanged(func(value string) { persistField("title", value) })
	instrument.OnTextChanged(func(value string) { persistField("instrument", value) })
	location.OnTextChanged(func(value string) { persistField("location", value) })
	processing.OnTextChanged(func() { persistField("processing", processing.ToPlainText()) })
	author.OnTextChanged(func(value string) { persistField("author", value) })
	copyright.OnTextChanged(func(value string) { persistField("copyright", value) })
	outputFormatCombo.OnActivated(func(index int) {
		selected := outputFormatFromLabel(outputFormatCombo.ItemText(index))
		outputFormat = selected
		writeSettingString(settings, "output-format", selected)
		jpegQualitySlider.SetEnabled(selected == "jpeg")
		if input.Text() == "" {
			return
		}
		currentOutput := output.Text()
		if currentOutput == "" || currentOutput == autoOutput {
			autoOutput = defaultOutputPath(input.Text())
			output.SetText(autoOutput)
			return
		}
		output.SetText(outputPathForFormat(currentOutput, input.Text(), selected))
	})
	jpegQualitySlider.OnValueChanged(func(step int) {
		jpegQuality = step * 10
		jpegQualityLabel.SetText(fmt.Sprintf("JPEG quality: %d%%", jpegQuality))
		writeSettingInt(settings, "jpeg-quality", jpegQuality)
	})
	fontSize.OnActivated(func(index int) {
		size, err := selectedFontSize(fontSize.ItemText(index))
		if err != nil {
			showError(window, "Invalid font size", err)
			return
		}
		writeSettingInt(settings, "font-size", size)
	})
	corner.OnActivated(func(index int) {
		writeSettingString(settings, "textbox-corner", corner.ItemText(index))
	})
	textboxWidth.OnActivated(func(index int) {
		selected := textboxWidth.ItemText(index)
		if selected == "Custom..." {
			var accepted bool
			percent := qt.QInputDialog_GetInt6(
				window,
				"Custom textbox width",
				"Percent of image width:",
				widthPercent,
				1,
				100,
				1,
				&accepted,
			)
			if accepted {
				widthPercent = percent
				writeSettingInt(settings, "textbox-width-percent", widthPercent)
			}
			setWidthOptions()
			return
		}
		percent, err := selectedTextboxWidthPercent(selected)
		if err != nil {
			showError(window, "Invalid textbox width", err)
			setWidthOptions()
			return
		}
		widthPercent = percent
		writeSettingInt(settings, "textbox-width-percent", widthPercent)
		setWidthOptions()
	})
	chooseFontColor.OnClicked(func() {
		initial := qt.NewQColor11(
			int(fontColor.R), int(fontColor.G), int(fontColor.B), int(fontColor.A),
		)
		selected := qt.QColorDialog_GetColor4(
			initial, window, "Choose font color", qt.QColorDialog__ShowAlphaChannel,
		)
		initial.Delete()
		// MIQT attaches a finalizer to returned colors, so do not delete selected manually.
		if !selected.IsValid() {
			return
		}
		fontColor = color.NRGBA{
			R: uint8(selected.Red()),
			G: uint8(selected.Green()),
			B: uint8(selected.Blue()),
			A: uint8(selected.Alpha()),
		}
		setFontColorSwatch(fontSwatch, fontColor)
		writeSettingString(settings, "font-color", formatFontColorPreference(fontColor))
	})

	showMetadata := func(path string) {
		detected, err := annotator.ReadMetadata(path)
		if err != nil {
			showError(window, "Could not read image metadata", err)
			detected = annotator.Metadata{}
		}
		isFITS := isFITSExtension(path)
		detectedDateFormatted := formatDateTimeForDisplay(detected.DateTime)
		conflicts := []metadataConflict{}
		if isFITS {
			detectedForConflict := detected
			detectedForConflict.DateTime = detectedDateFormatted
			conflicts = conflictingFITSMetadata(
				dateTime.Text(),
				instrument.Text(),
				exposure.Text(),
				detectedForConflict,
			)
		}
		replaceConflicts := false
		if len(conflicts) > 0 {
			var message strings.Builder
			message.WriteString("The FITS image contains different values for:")
			for _, conflict := range conflicts {
				fmt.Fprintf(&message, "\n%s: %q -> %q", conflict.Label, conflict.Current, conflict.Detected)
			}
			message.WriteString("\n\nReplace the current GUI values?")
			answer := qt.QMessageBox_Question5(
				window,
				"FITS metadata differs",
				message.String(),
				qt.QMessageBox__Yes|qt.QMessageBox__No,
			)
			replaceConflicts = answer == qt.QMessageBox__Yes
		}

		dateDetected := detectedDateFormatted
		if dateDetected == "" {
			dateDetected = time.Now().Format("2006-01-02 15:04:05")
		}
		updatingFromMetadata = true
		dateConflict := metadataConflictPresent(conflicts, "Date/time")
		if dateConflict && replaceConflicts {
			dateTime.SetText(detectedDateFormatted)
		} else if !dateConflict {
			dateTime.SetText(updateAutoValue(dateTime.Text(), autoMetadata.DateTime, dateDetected))
		}
		location.SetText(updateAutoValue(location.Text(), autoMetadata.Location, detected.Location))
		instrumentConflict := metadataConflictPresent(conflicts, "Instrument")
		if instrumentConflict && replaceConflicts {
			instrument.SetText(detected.Instrument)
		} else if !instrumentConflict {
			instrument.SetText(updateAutoValue(instrument.Text(), autoMetadata.Instrument, detected.Instrument))
		}
		exposureConflict := metadataConflictPresent(conflicts, "Exposure")
		if exposureConflict && replaceConflicts {
			exposure.SetText(detected.Exposure)
		} else if !exposureConflict {
			exposure.SetText(updateAutoValue(exposure.Text(), autoMetadata.Exposure, detected.Exposure))
		}
		processing.SetPlainText(updateAutoValue(processing.ToPlainText(), autoMetadata.Processing, detected.Processing))
		author.SetText(updateAutoValue(author.Text(), autoMetadata.Author, detected.Author))
		copyright.SetText(updateAutoValue(copyright.Text(), autoMetadata.Copyright, detected.Copyright))
		updatingFromMetadata = false
		autoMetadata = detected
		autoMetadata.DateTime = detectedDateFormatted
	}
	browseInput.OnClicked(func() {
		dialog := qt.NewQFileDialog5(window, "Select a FITS, TIFF, or JPEG image", initialDirectory)
		defer dialog.Delete()
		dialog.SetNameFilters([]string{fitsInputFilter, tiffInputFilter, jpegInputFilter, allInputFilter})
		dialog.SelectNameFilter(selectedInputFilter)
		dialog.SetFileMode(qt.QFileDialog__ExistingFile)
		dialog.SetAcceptMode(qt.QFileDialog__AcceptOpen)
		result := dialog.Exec()
		if selectedFilter := dialog.SelectedNameFilter(); selectedFilter != "" {
			selectedInputFilter = inputFileFilterOption(selectedFilter)
			writeSettingString(settings, "input-file-filter", selectedInputFilter)
		}
		selectedFiles := dialog.SelectedFiles()
		if result != int(qt.QDialog__Accepted) || len(selectedFiles) == 0 {
			return
		}
		path := selectedFiles[0]
		rememberInitialDirectory(filepath.Dir(path))
		input.SetText(path)
		showMetadata(path)
		if output.Text() == "" || output.Text() == autoOutput {
			autoOutput = defaultOutputPath(path)
			output.SetText(autoOutput)
		}
	})
	browseOutput.OnClicked(func() {
		folder := qt.QFileDialog_GetExistingDirectory3(window, "Choose output folder", initialDirectory)
		if folder == "" {
			return
		}
		rememberInitialDirectory(folder)
		name := "annotated-image.jpg"
		if input.Text() != "" {
			name = filepath.Base(defaultOutputPath(input.Text()))
		}
		output.SetText(filepath.Join(folder, name))
		autoOutput = output.Text()
	})
	openOutputFolder.OnClicked(func() {
		folder, err := outputFolderPath(output.Text(), initialDirectory)
		if err != nil {
			showError(window, "Could not locate output folder", err)
			return
		}
		info, err := os.Stat(folder)
		if err != nil {
			showError(window, "Could not access output folder", fmt.Errorf("access output folder %q: %w", folder, err))
			return
		}
		if !info.IsDir() {
			showError(window, "Could not access output folder", fmt.Errorf("output folder path is not a directory: %s", folder))
			return
		}
		url := qt.QUrl_FromLocalFile(folder)
		defer deleteQUrl(url)
		if !qt.QDesktopServices_OpenUrl(url) {
			showError(window, "Could not open output folder", fmt.Errorf("the system file navigator could not open %s", folder))
		}
	})

	create.OnClicked(func() {
		if output.Text() == "" && input.Text() != "" {
			autoOutput = defaultOutputPath(input.Text())
			output.SetText(autoOutput)
		}
		overwrite := false
		info, err := os.Lstat(output.Text())
		if err == nil {
			if info.IsDir() {
				showError(window, "Invalid output path", fmt.Errorf("output path is a directory: %s", output.Text()))
				return
			}
			response := qt.QMessageBox_Question6(
				window,
				"Overwrite existing file?",
				fmt.Sprintf("%s already exists. Replace it?", output.Text()),
				qt.QMessageBox__Yes|qt.QMessageBox__No,
				qt.QMessageBox__No,
			)
			if response != qt.QMessageBox__Yes {
				return
			}
			overwrite = true
		} else if !os.IsNotExist(err) {
			showError(window, "Could not check output path", fmt.Errorf("check output path: %w", err))
			return
		}

		size, err := selectedFontSize(fontSize.CurrentText())
		if err != nil {
			showError(window, "Invalid font size", err)
			return
		}
		cfg := annotator.Config{
			Input:           input.Text(),
			Output:          output.Text(),
			Corner:          corner.CurrentText(),
			OutputFormat:    outputFormat,
			JPEGQuality:     jpegQuality,
			FontSize:        size,
			FontColor:       fontColor,
			BoxWidthPercent: widthPercent,
			Overwrite:       overwrite,
			Metadata: annotator.Metadata{
				Title:      titleField.Text(),
				DateTime:   dateTime.Text(),
				Location:   location.Text(),
				Instrument: instrument.Text(),
				Exposure:   exposure.Text(),
				Processing: processing.ToPlainText(),
				Author:     author.Text(),
				Copyright:  copyright.Text(),
			},
		}
		create.SetEnabled(false)
		status.SetText("Creating annotated copy...")
		result := make(chan error, 1)
		go func() {
			result <- annotator.Annotate(cfg)
		}()
		// Poll the worker result on Qt's event loop so all widget updates stay on its UI thread.
		timer := qt.NewQTimer2(window.QObject)
		timer.OnTimeout(func() {
			select {
			case err := <-result:
				timer.Stop()
				create.SetEnabled(true)
				if err != nil {
					status.SetText("Could not create annotated copy.")
					showError(window, "Could not create annotated copy", err)
					return
				}
				status.SetText("Created " + cfg.Output)
			default:
			}
		})
		timer.Start(50)
	})

	window.Show()
	qt.QApplication_Exec()
	settings.Sync()
	if settings.Status() != qt.QSettings__NoError {
		return fmt.Errorf("save GUI preferences (Qt settings status %d)", settings.Status())
	}
	return nil
}

func outputPathForFormat(path, input, format string) string {
	extension := filepath.Ext(path)
	switch format {
	case "jpeg":
		return strings.TrimSuffix(path, extension) + ".jpg"
	case "png":
		return strings.TrimSuffix(path, extension) + ".png"
	default: // "tiff" — keep input extension
		return strings.TrimSuffix(path, extension) + filepath.Ext(input)
	}
}

func outputFolderPath(outputPath, fallback string) (string, error) {
	if outputPath = strings.TrimSpace(outputPath); outputPath != "" {
		return filepath.Dir(outputPath), nil
	}
	if fallback != "" {
		return fallback, nil
	}
	workingDirectory, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get current directory: %w", err)
	}
	return workingDirectory, nil
}

func jpegQualityOption(value int) int {
	if value < 10 || value > 100 || value%10 != 0 {
		return 80
	}
	return value
}

func inputFileFilterOption(value string) string {
	switch value {
	case fitsInputFilter, tiffInputFilter, jpegInputFilter, allInputFilter:
		return value
	default:
		return fitsInputFilter
	}
}

// outputFormatOption validates a persisted format string, defaulting to "jpeg".
func outputFormatOption(value string) string {
	switch value {
	case "jpeg", "png", "tiff":
		return value
	default:
		return "jpeg"
	}
}

// outputFormatLabel converts an internal format string to the combo-box label.
func outputFormatLabel(format string) string {
	switch format {
	case "png":
		return "PNG"
	case "tiff":
		return "TIFF"
	default:
		return "JPEG"
	}
}

// outputFormatFromLabel converts a combo-box label to the internal format string.
func outputFormatFromLabel(label string) string {
	switch label {
	case "PNG":
		return "png"
	case "TIFF":
		return "tiff"
	default:
		return "jpeg"
	}
}

func findAppIcon() string {
	executable, err := os.Executable()
	if err == nil {
		executable = filepath.Clean(executable)
		candidates := []string{
			filepath.Join(filepath.Dir(executable), "..", "Resources", "AppIcon.png"),
			filepath.Join(filepath.Dir(executable), "AppIcon.png"),
			filepath.Join(filepath.Dir(executable), "..", "..", "assets", "AppIcon.png"),
		}
		for _, candidate := range candidates {
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
	}
	if workingDirectory, err := os.Getwd(); err == nil {
		candidate := filepath.Join(workingDirectory, "assets", "AppIcon.png")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

func addPair(layout *qt.QGridLayout, row int, leftLabel string, leftField *qt.QWidget, rightLabel string, rightField *qt.QWidget) {
	layout.AddWidget2(qt.NewQLabel3(leftLabel).QWidget, row, 0)
	layout.AddWidget2(leftField, row, 1)
	layout.AddWidget2(qt.NewQLabel3(rightLabel).QWidget, row, 2)
	layout.AddWidget2(rightField, row, 3)
}

func showError(parent *qt.QWidget, title string, err error) {
	qt.QMessageBox_Critical(parent, title, err.Error())
}

func readSettingString(settings *qt.QSettings, name, fallback string) string {
	return qSettingsValueString(settings, name, fallback)
}

func readSettingInt(settings *qt.QSettings, name string, fallback int) int {
	return qSettingsValueInt(settings, name, fallback)
}

func writeSettingString(settings *qt.QSettings, name, value string) {
	qSettingsSetValueString(settings, name, value)
}

func writeSettingInt(settings *qt.QSettings, name string, value int) {
	qSettingsSetValueInt(settings, name, value)
}

func setFontColorSwatch(swatch *qt.QLabel, value color.NRGBA) {
	swatch.SetStyleSheet(fmt.Sprintf(
		"background-color: rgba(%d, %d, %d, %d); border: 1px solid palette(mid);",
		value.R, value.G, value.B, value.A,
	))
}

// updateAutoValue refreshes an empty or previously detected value but preserves edits.
func updateAutoValue(current, previous, detected string) string {
	if current == "" || current == previous {
		return detected
	}
	return current
}

type metadataConflict struct {
	Label    string
	Current  string
	Detected string
}

func isFITSExtension(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".fits", ".fit", ".fts":
		return true
	default:
		return false
	}
}

func conflictingFITSMetadata(currentDateTime, currentInstrument, currentExposure string, detected annotator.Metadata) []metadataConflict {
	var conflicts []metadataConflict
	pairs := []struct {
		label    string
		current  string
		detected string
	}{
		{label: "Date/time", current: currentDateTime, detected: detected.DateTime},
		{label: "Instrument", current: currentInstrument, detected: detected.Instrument},
		{label: "Exposure", current: currentExposure, detected: detected.Exposure},
	}
	for _, pair := range pairs {
		current := strings.TrimSpace(pair.current)
		detectedValue := strings.TrimSpace(pair.detected)
		if current != "" && detectedValue != "" && current != detectedValue {
			conflicts = append(conflicts, metadataConflict{
				Label: pair.label, Current: current, Detected: detectedValue,
			})
		}
	}
	return conflicts
}

func metadataConflictPresent(conflicts []metadataConflict, label string) bool {
	for _, conflict := range conflicts {
		if conflict.Label == label {
			return true
		}
	}
	return false
}

// selectedFontSize translates the label shown in the GUI to renderer points.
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

func textboxCornerOption(value string) string {
	switch value {
	case "bottom-right", "bottom-left", "top-right", "top-left":
		return value
	default:
		return "bottom-right"
	}
}

// fontSizeOption translates a stored point size back to a GUI label.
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

// selectedTextboxWidthPercent reads either a preset label or a saved custom label.
func selectedTextboxWidthPercent(value string) (int, error) {
	switch value {
	case "Small (10%)":
		return 10, nil
	case "Medium (20%)":
		return 20, nil
	case "Wide (30%)":
		return 30, nil
	default:
		if strings.HasPrefix(value, "Custom (") && strings.HasSuffix(value, "%)") {
			percent := strings.TrimSuffix(strings.TrimPrefix(value, "Custom ("), "%)")
			return parseCustomTextboxWidthPercent(percent)
		}
		return 0, fmt.Errorf("select a valid textbox width: %q", value)
	}
}

// textboxWidthOption displays a preset name, or the exact value for a custom width.
func textboxWidthOption(percent int) string {
	switch percent {
	case 10:
		return "Small (10%)"
	case 20:
		return "Medium (20%)"
	case 30:
		return "Wide (30%)"
	default:
		if percent >= 1 && percent <= 100 {
			return fmt.Sprintf("Custom (%d%%)", percent)
		}
		return "Medium (20%)"
	}
}

// textboxWidthOptions includes the current custom value as well as the presets.
func textboxWidthOptions(percent int) []string {
	options := []string{"Small (10%)", "Medium (20%)", "Wide (30%)"}
	selected := textboxWidthOption(percent)
	if strings.HasPrefix(selected, "Custom (") {
		options = append(options, selected)
	}
	return append(options, "Custom...")
}

// parseCustomTextboxWidthPercent validates the percentage entered by the user.
func parseCustomTextboxWidthPercent(value string) (int, error) {
	percent, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, fmt.Errorf("invalid custom textbox width %q: enter a whole number from 1 to 100", value)
	}
	if percent < 1 || percent > 100 {
		return 0, fmt.Errorf("custom textbox width must be between 1 and 100 percent, got %d", percent)
	}
	return percent, nil
}

// parseFontColorPreference restores a color stored as #RRGGBBAA.
func parseFontColorPreference(value string) (color.NRGBA, error) {
	if len(value) != 9 || value[0] != '#' {
		return color.NRGBA{}, fmt.Errorf("invalid font color %q: expected #RRGGBBAA", value)
	}
	rgba, err := strconv.ParseUint(value[1:], 16, 32)
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("invalid font color %q: expected #RRGGBBAA", value)
	}
	return color.NRGBA{
		R: uint8(rgba >> 24),
		G: uint8(rgba >> 16),
		B: uint8(rgba >> 8),
		A: uint8(rgba),
	}, nil
}

// formatFontColorPreference stores a color in a readable, round-trippable form.
func formatFontColorPreference(value color.Color) string {
	rgba := color.NRGBAModel.Convert(value).(color.NRGBA)
	return fmt.Sprintf("#%02X%02X%02X%02X", rgba.R, rgba.G, rgba.B, rgba.A)
}

// formatDateTimeForDisplay converts an ISO 8601 datetime string
// ("yyyy-MM-ddTHH:mm:ss") to the system-locale short format.
// Non-ISO strings (already human-readable) are returned unchanged.
func formatDateTimeForDisplay(iso string) string {
	dt := qt.QDateTime_FromString4(iso, "yyyy-MM-ddTHH:mm:ss")
	// MIQT's Delete does not clear the finalizer installed by FromString4.
	runtime.SetFinalizer(dt, nil)
	defer dt.Delete()
	if !dt.IsValid() {
		return iso
	}
	locale := qt.NewQLocale()
	defer locale.Delete()
	return locale.ToString18(dt, qt.QLocale__ShortFormat)
}

func deleteQUrl(url *qt.QUrl) {
	// MIQT's Delete does not clear the finalizer installed by QUrl_FromLocalFile.
	runtime.SetFinalizer(url, nil)
	url.Delete()
}
