import SwiftUI

struct ContentView: View {
    @EnvironmentObject var appState: AppState
    @State private var selectedImage: NSImage?
    @State private var showFileDialog = false
    
    var body: some View {
        NavigationSplitView {
            VStack(spacing: 16) {
                VStack(spacing: 8) {
                    if let image = appState.currentImage {
                        Image(nsImage: image)
                            .resizable()
                            .scaledToFit()
                            .frame(maxHeight: 300)
                            .border(Color.gray.opacity(0.3))
                    } else {
                        RoundedRectangle(cornerRadius: 8)
                            .fill(Color.gray.opacity(0.1))
                            .overlay(
                                VStack {
                                    Image(systemName: "photo")
                                        .font(.system(size: 32))
                                    Text("No image selected")
                                        .foregroundColor(.secondary)
                                }
                            )
                            .frame(height: 300)
                    }
                }
                
                Button(action: { showFileDialog = true }) {
                    Label("Select Image", systemImage: "folder.badge.plus")
                        .frame(maxWidth: .infinity)
                }
                .buttonStyle(.bordered)
                
                if let url = appState.currentImageURL {
                    Text(url.lastPathComponent)
                        .font(.caption)
                        .foregroundColor(.secondary)
                        .lineLimit(1)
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
                            Slider(value: Double($appState.settings.jpegQuality), in: 10...100, step: 10)
                            Text("JPEG Quality: \(appState.settings.jpegQuality)%")
                                .font(.caption)
                                .foregroundColor(.secondary)
                        }
                        
                        Slider(value: Double($appState.settings.textboxWidthPercent), in: 1...100, step: 1)
                        Text("Textbox Width: \(appState.settings.textboxWidthPercent)%")
                            .font(.caption)
                            .foregroundColor(.secondary)
                    }
                    
                    Section("Appearance") {
                        HStack {
                            Text("Font Color")
                            Spacer()
                            ColorPicker("", selection: $appState.settings.fontColor)
                        }
                    }
                }
                
                if let error = appState.errorMessage {
                    HStack(spacing: 8) {
                        Image(systemName: "exclamationmark.circle.fill")
                            .foregroundColor(.red)
                        Text(error)
                            .foregroundColor(.red)
                    }
                    .padding()
                    .background(Color.red.opacity(0.1))
                    .cornerRadius(6)
                }
                
                HStack(spacing: 12) {
                    Button(action: { showFileDialog = true }) {
                        Label("Choose Output", systemImage: "arrow.down.doc")
                    }
                    .buttonStyle(.bordered)
                    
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
        .fileImporter(isPresented: $showFileDialog, allowedContentTypes: [.image, .data], onCompletion: handleFileSelection)
    }
    
    private func handleFileSelection(result: Result<URL, Error>) {
        if case .success(let url) = result {
            appState.loadImage(from: url)
        }
    }
    
    private func exportImage() {
        let savePanel = NSSavePanel()
        savePanel.allowedContentTypes = [.image]
        savePanel.defaultName = "annotated.\(appState.settings.outputFormat.fileExtension)"
        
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
