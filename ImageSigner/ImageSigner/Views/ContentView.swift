import SwiftUI

struct ContentView: View {
    @EnvironmentObject var appState: AppState
    @State private var showFileDialog = false
    
    var body: some View {
        NavigationSplitView {
            VStack(spacing: 16) {
                // Image preview
                ZStack {
                    if let image = appState.currentImage {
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
                                        .font(.system(size: 32))
                                        .foregroundColor(.secondary)
                                    Text("No image selected")
                                        .foregroundColor(.secondary)
                                }
                            )
                    }
                }
                .frame(minHeight: 300)
                
                // File selection button
                Button(action: { showFileDialog = true }) {
                    Label("Select Image", systemImage: "folder.badge.plus")
                        .frame(maxWidth: .infinity)
                }
                .buttonStyle(.bordered)
                
                // Current file indicator
                if let url = appState.currentImageURL {
                    VStack(alignment: .leading, spacing: 4) {
                        Text("File: \(url.lastPathComponent)")
                            .font(.caption)
                            .foregroundColor(.secondary)
                            .lineLimit(1)
                        
                        Text("Size: \(url.path)")
                            .font(.caption2)
                            .foregroundColor(.secondary)
                            .lineLimit(1)
                    }
                }
                
                Spacer()
            }
            .padding()
            .navigationTitle("Image")
            .navigationSplitViewColumnWidth(min: 300, ideal: 350)
        } detail: {
            VStack(spacing: 16) {
                Form {
                    Section("Metadata") {
                        TextField("Date & Time (ISO 8601)", text: $appState.metadata.dateTime)
                        TextField("Exposure", text: $appState.metadata.exposure)
                        TextField("Temperature", text: $appState.metadata.temperature)
                        TextField("Instrument", text: $appState.metadata.instrument)
                        TextField("Observer", text: $appState.metadata.observer)
                        TextField("Notes", text: $appState.metadata.notes)
                    }
                    
                    Section("Export Settings") {
                        Picker("Output Format", selection: $appState.settings.outputFormat) {
                            ForEach(ImageFormat.allCases, id: \.self) { format in
                                Text(format.rawValue).tag(format)
                            }
                        }
                        
                        if appState.settings.outputFormat == .jpeg {
                            HStack {
                                Text("JPEG Quality")
                                Spacer()
                                Slider(value: Binding(
                                    get: { Double(appState.settings.jpegQuality) },
                                    set: { appState.settings.jpegQuality = Int($0) }
                                ), in: 10...100, step: 10)
                                    .frame(maxWidth: 150)
                                Text("\(appState.settings.jpegQuality)%")
                                    .frame(width: 40)
                            }
                        }
                        
                        HStack {
                            Text("Textbox Width")
                            Spacer()
                            Slider(value: Binding(
                                get: { Double(appState.settings.textboxWidthPercent) },
                                set: { appState.settings.textboxWidthPercent = Int($0) }
                            ), in: 1...100, step: 1)
                                .frame(maxWidth: 150)
                            Text("\(appState.settings.textboxWidthPercent)%")
                                .frame(width: 40)
                        }
                    }
                    
                    Section("Appearance") {
                        HStack {
                            Text("Font Color")
                            Spacer()
                            let fontColor = Binding(
                                get: { appState.settings.getFontColor().swiftUIColor },
                                set: { appState.settings.setFontColor($0.nsColor) }
                            )
                            ColorPicker("", selection: fontColor)
                        }
                    }
                }
                
                // Error banner
                if let error = appState.errorMessage {
                    HStack(spacing: 8) {
                        Image(systemName: "exclamationmark.circle.fill")
                            .foregroundColor(.red)
                        Text(error)
                            .foregroundColor(.red)
                        Spacer()
                    }
                    .padding()
                    .background(Color.red.opacity(0.1))
                    .cornerRadius(6)
                }
                
                // Export controls
                HStack(spacing: 12) {
                    Button(action: clearSelection) {
                        Label("Clear", systemImage: "xmark.circle")
                    }
                    .buttonStyle(.bordered)
                    
                    Spacer()
                    
                    Button(action: exportImage) {
                        if appState.isProcessing {
                            ProgressView()
                                .scaleEffect(0.8)
                        } else {
                            Label("Export", systemImage: "arrow.up.doc")
                        }
                    }
                    .buttonStyle(.borderedProminent)
                    .disabled(appState.currentImage == nil || appState.isProcessing)
                }
                .padding()
            }
            .navigationTitle("Settings & Export")
        }
        .fileImporter(
            isPresented: $showFileDialog,
            allowedContentTypes: [.image, .data],
            onCompletion: handleFileSelection
        )
    }
    
    private func handleFileSelection(result: Result<URL, Error>) {
        if case .success(let url) = result {
            appState.loadImage(from: url)
        }
    }
    
    private func clearSelection() {
        appState.currentImageURL = nil
        appState.currentImage = nil
        appState.metadata = ImageMetadata()
        appState.errorMessage = nil
    }
    
    private func exportImage() {
        let savePanel = NSSavePanel()
        savePanel.allowedContentTypes = [.image]
        savePanel.nameFieldStringValue = "annotated.\(appState.settings.outputFormat.fileExtension)"
        
        savePanel.begin { response in
            if response == .OK, let url = savePanel.url {
                appState.annotateAndExport(to: url)
            }
        }
    }
}

#Preview {
    ContentView()
        .environmentObject(AppState())
}
