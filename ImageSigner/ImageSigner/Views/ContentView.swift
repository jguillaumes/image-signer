import SwiftUI

struct ContentView: View {
    @EnvironmentObject var appState: AppState
    @State private var showFileDialog = false
    @State private var showFontDialog = false
    
    var body: some View {
        VStack(spacing: 0) {
            // Top toolbar
            HStack(spacing: 12) {
                Button(action: { showFileDialog = true }) {
                    Label("Select Image", systemImage: "folder.badge.plus")
                }
                .buttonStyle(.bordered)
                
                if let url = appState.currentImageURL {
                    Text(url.lastPathComponent)
                        .font(.caption)
                        .foregroundColor(.secondary)
                        .lineLimit(1)
                }
                
                Spacer()
                
                Button(action: clearSelection) {
                    Label("Clear", systemImage: "xmark.circle")
                }
                .buttonStyle(.bordered)
            }
            .padding(12)
            .background(Color(.controlBackgroundColor))
            .border(Color.gray.opacity(0.2), width: 1)
            
            // Main content: split view
            HSplitView {
                // LEFT: Image preview with live annotation
                VStack(spacing: 12) {
                    if let preview = appState.annotatedPreview {
                        Image(nsImage: preview)
                            .resizable()
                            .scaledToFit()
                            .border(Color.gray.opacity(0.3))
                            .overlay(alignment: .topTrailing) {
                                Text("Live Preview")
                                    .font(.caption)
                                    .foregroundColor(.secondary)
                                    .padding(6)
                            }
                    } else if let image = appState.currentImage {
                        Image(nsImage: image)
                            .resizable()
                            .scaledToFit()
                            .border(Color.gray.opacity(0.3))
                    } else {
                        RoundedRectangle(cornerRadius: 8)
                            .fill(Color.gray.opacity(0.1))
                            .overlay(
                                VStack(spacing: 12) {
                                    Image(systemName: "photo")
                                        .font(.system(size: 48))
                                        .foregroundColor(.secondary)
                                    Text("No image loaded")
                                        .foregroundColor(.secondary)
                                        .font(.headline)
                                }
                            )
                    }
                    
                    HStack(spacing: 8) {
                        transformButton("Flip Horizontally", systemImage: "arrow.left.and.right.righttriangle.left.righttriangle.right", action: appState.flipHorizontally)
                        transformButton("Flip Vertically", systemImage: "arrow.up.and.down.righttriangle.up.righttriangle.down", action: appState.flipVertically)
                        transformButton("Rotate Left", systemImage: "rotate.left", action: appState.rotateLeft)
                        transformButton("Rotate Right", systemImage: "rotate.right", action: appState.rotateRight)
                    }
                    
                    Spacer()
                }
                .padding(12)
                .frame(minWidth: 300)
                .background(Color(.controlBackgroundColor))
                
                // RIGHT: Settings form
                ScrollView {
                    VStack(alignment: .leading, spacing: 20) {
                        // Metadata section
                        VStack(alignment: .leading, spacing: 8) {
                            Text("Metadata")
                                .font(.headline)
                            
                            VStack(alignment: .leading, spacing: 6) {
                                HStack {
                                    Text("Title:")
                                        .frame(width: 100, alignment: .leading)
                                    TextField("", text: $appState.metadata.title)
                                        .textFieldStyle(.roundedBorder)
                                }
                                HStack {
                                    Text("Date & Time:")
                                        .frame(width: 100, alignment: .leading)
                                    TextField("", text: $appState.metadata.dateTime)
                                        .textFieldStyle(.roundedBorder)
                                }
                                HStack {
                                    Text("Location:")
                                        .frame(width: 100, alignment: .leading)
                                    TextField("", text: $appState.metadata.location)
                                        .textFieldStyle(.roundedBorder)
                                }
                                HStack {
                                    Text("Instrument:")
                                        .frame(width: 100, alignment: .leading)
                                    TextField("", text: $appState.metadata.instrument)
                                        .textFieldStyle(.roundedBorder)
                                }
                                HStack {
                                    Text("Exposure:")
                                        .frame(width: 100, alignment: .leading)
                                    TextField("", text: $appState.metadata.exposure)
                                        .textFieldStyle(.roundedBorder)
                                }
                                HStack {
                                    Text("Author:")
                                        .frame(width: 100, alignment: .leading)
                                    TextField("", text: $appState.metadata.author)
                                        .textFieldStyle(.roundedBorder)
                                }
                                HStack {
                                    Text("Copyright:")
                                        .frame(width: 100, alignment: .leading)
                                    TextField("", text: Binding(
                                        get: { appState.metadata.copyright },
                                        set: { newValue in
                                            // Add © if not already present
                                            if !newValue.isEmpty && !newValue.starts(with: "©") {
                                                appState.metadata.copyright = "© \(newValue)"
                                            } else {
                                                appState.metadata.copyright = newValue
                                            }
                                        }
                                    ))
                                        .textFieldStyle(.roundedBorder)
                                }
                            }
                        }
                        
                        // Processing text (multi-line)
                        VStack(alignment: .leading, spacing: 8) {
                            Text("Processing")
                                .font(.headline)
                            
                            TextEditor(text: $appState.metadata.processing)
                                .border(Color.gray.opacity(0.3))
                                .cornerRadius(6)
                                .frame(minHeight: 100)
                                .font(.system(.body, design: .monospaced))
                        }
                        
                        // Export settings
                        VStack(alignment: .leading, spacing: 8) {
                            Text("Export Settings")
                                .font(.headline)
                            
                            VStack(alignment: .leading, spacing: 12) {
                                HStack {
                                    Text("Format:")
                                        .frame(width: 70, alignment: .leading)
                                    Picker("", selection: $appState.settings.outputFormat) {
                                        ForEach(ImageFormat.allCases, id: \.self) { format in
                                            Text(format.rawValue).tag(format)
                                        }
                                    }
                                    .frame(maxWidth: 150)
                                    Spacer()
                                }
                                
                                if appState.settings.outputFormat == .jpeg {
                                    HStack {
                                        Text("Quality:")
                                            .frame(width: 70, alignment: .leading)
                                        Slider(
                                            value: Binding(
                                                get: { Double(appState.settings.jpegQuality) },
                                                set: { appState.settings.jpegQuality = Int($0) }
                                            ),
                                            in: 10...100,
                                            step: 10
                                        )
                                        .frame(maxWidth: 150)
                                        Text("\(appState.settings.jpegQuality)%")
                                            .frame(width: 50, alignment: .trailing)
                                    }
                                }
                                
                                HStack {
                                    Text("Textbox:")
                                        .frame(width: 70, alignment: .leading)
                                    Slider(
                                        value: Binding(
                                            get: { Double(appState.settings.textboxWidthPercent) },
                                            set: { appState.settings.textboxWidthPercent = Int($0) }
                                        ),
                                        in: 1...100,
                                        step: 1
                                    )
                                    .frame(maxWidth: 150)
                                    Text("\(appState.settings.textboxWidthPercent)%")
                                        .frame(width: 50, alignment: .trailing)
                                }
                                
                                HStack {
                                    Text("Corner:")
                                        .frame(width: 70, alignment: .leading)
                                    Picker("", selection: $appState.settings.annotationCorner) {
                                        ForEach(AnnotationCorner.allCases, id: \.self) { corner in
                                            Text(corner.displayName).tag(corner)
                                        }
                                    }
                                    .frame(maxWidth: 150)
                                    Spacer()
                                }
                                
                                HStack {
                                    Text("Color:")
                                        .frame(width: 70, alignment: .leading)
                                    let fontColor = Binding(
                                        get: { appState.settings.getFontColor().swiftUIColor },
                                        set: { appState.settings.setFontColor($0.nsColor) }
                                    )
                                    ColorPicker("", selection: fontColor)
                                        .frame(maxWidth: 60)
                                    Spacer()
                                }
                                
                                HStack {
                                    Text("Font:")
                                        .frame(width: 70, alignment: .leading)
                                    Button(action: { showFontDialog = true }) {
                                        Text("\(appState.settings.fontName) (\(appState.settings.fontSize)pt)")
                                            .frame(maxWidth: 150, alignment: .leading)
                                    }
                                    .buttonStyle(.bordered)
                                    Spacer()
                                }
                            }
                        }
                        
                        // Processing/Status area
                        VStack(alignment: .leading, spacing: 8) {
                            Text("Processing")
                                .font(.headline)
                            
                            VStack(alignment: .leading, spacing: 4) {
                                if appState.isProcessing {
                                    HStack(spacing: 8) {
                                        ProgressView()
                                            .scaleEffect(0.8)
                                        Text("Processing image...")
                                            .font(.caption)
                                            .foregroundColor(.secondary)
                                    }
                                } else if appState.currentImage != nil {
                                    HStack(spacing: 8) {
                                        Image(systemName: "checkmark.circle.fill")
                                            .foregroundColor(.green)
                                        Text("Image loaded and ready")
                                            .font(.caption)
                                            .foregroundColor(.secondary)
                                    }
                                } else {
                                    Text("No image loaded")
                                        .font(.caption)
                                        .foregroundColor(.secondary)
                                }
                                
                                if let error = appState.errorMessage {
                                    HStack(spacing: 8) {
                                        Image(systemName: "exclamationmark.circle.fill")
                                            .foregroundColor(.red)
                                        Text(error)
                                            .foregroundColor(.red)
                                            .font(.caption)
                                    }
                                }
                            }
                            .padding(10)
                            .background(Color(.controlBackgroundColor))
                            .cornerRadius(6)
                            .frame(minHeight: 60)
                        }
                        
                        Spacer()
                    }
                    .padding(16)
                }
                .frame(minWidth: 400)
            }
            
            // Bottom toolbar with export button
            HStack(spacing: 12) {
                Spacer()
                Button(action: exportImage) {
                    if appState.isProcessing {
                        HStack(spacing: 8) {
                            ProgressView()
                                .scaleEffect(0.8)
                            Text("Exporting...")
                        }
                    } else {
                        Label("Export", systemImage: "arrow.up.doc.fill")
                    }
                }
                .buttonStyle(.borderedProminent)
                .disabled(appState.currentImage == nil || appState.isProcessing)
            }
            .padding(12)
            .background(Color(.controlBackgroundColor))
            .border(Color.gray.opacity(0.2), width: 1)
        }
        .fileImporter(
            isPresented: $showFileDialog,
            allowedContentTypes: [.image, .data],
            onCompletion: handleFileSelection
        )
        .sheet(isPresented: $showFontDialog) {
            VStack(spacing: 20) {
                Text("Choose Font")
                    .font(.headline)
                
                Picker("Font", selection: $appState.settings.fontName) {
                    Text("System").tag("System")
                    Text("Courier").tag("Courier")
                    Text("Helvetica").tag("Helvetica")
                    Text("Times New Roman").tag("Times New Roman")
                    Text("Verdana").tag("Verdana")
                    Text("Georgia").tag("Georgia")
                    Text("Arial").tag("Arial")
                }
                .pickerStyle(.menu)
                
                VStack(alignment: .leading, spacing: 10) {
                    Text("Font Size: \(appState.settings.fontSize)pt")
                    Slider(
                        value: Binding(
                            get: { Double(appState.settings.fontSize) },
                            set: { appState.settings.fontSize = Int($0) }
                        ),
                        in: 8...32,
                        step: 1
                    )
                }
                
                Button("Done") {
                    showFontDialog = false
                }
                .buttonStyle(.borderedProminent)
                
                Spacer()
            }
            .padding(20)
            .frame(minWidth: 300, minHeight: 200)
        }
    }
    
    private func handleFileSelection(result: Result<URL, Error>) {
        if case .success(let url) = result {
            // Save the directory for next time
            appState.settings.lastInputDirectory = url.deletingLastPathComponent().path
            appState.loadImage(from: url)
        }
    }
    
    private func transformButton(_ title: String, systemImage: String, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Image(systemName: systemImage)
        }
        .buttonStyle(.bordered)
        .help(title)
        .accessibilityLabel(title)
        .disabled(appState.currentImage == nil)
    }
    
    private func clearSelection() {
        appState.clearImage()
        appState.metadata = ImageMetadata()
        appState.errorMessage = nil
    }
    
    private func exportImage() {
        let savePanel = NSSavePanel()
        savePanel.allowedContentTypes = [.image]
        
        // Set initial directory to last output location
        if let lastOutputPath = appState.settings.lastOutputDirectory {
            savePanel.directoryURL = URL(fileURLWithPath: lastOutputPath)
        }
        
        // Generate default filename based on input
        let ext = appState.settings.outputFormat.fileExtension
        let defaultName: String
        if let inputURL = appState.currentImageURL {
            let inputName = inputURL.deletingPathExtension().lastPathComponent
            defaultName = "\(inputName)_annotated.\(ext)"
        } else {
            defaultName = "annotated.\(ext)"
        }
        
        savePanel.nameFieldStringValue = defaultName
        
        savePanel.begin { response in
            if response == .OK, let url = savePanel.url {
                // Check if file exists
                if FileManager.default.fileExists(atPath: url.path) {
                    self.showOverwriteWarning(for: url)
                } else {
                    self.performExport(to: url)
                }
            }
        }
    }
    
    private func showOverwriteWarning(for url: URL) {
        let alert = NSAlert()
        alert.messageText = "File Already Exists"
        alert.informativeText = "The file '\(url.lastPathComponent)' already exists. Do you want to overwrite it?"
        alert.addButton(withTitle: "Overwrite")
        alert.addButton(withTitle: "Cancel")
        alert.alertStyle = .warning
        
        let response = alert.runModal()
        if response == .alertFirstButtonReturn {
            performExport(to: url)
        }
    }
    
    private func performExport(to url: URL) {
        // Save the output directory for next time
        appState.settings.lastOutputDirectory = url.deletingLastPathComponent().path
        appState.annotateAndExport(to: url)
    }
}

#Preview {
    ContentView()
        .environmentObject(AppState())
}
