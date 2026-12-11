import Foundation
import Combine
import AppKit

/// Central app state management for the image-signer macOS application.
/// Tracks the current image, metadata, settings, and processing state.
class AppState: ObservableObject {
    @Published var currentImageURL: URL?
    @Published var currentImage: NSImage?
    @Published var annotatedPreview: NSImage?
    @Published var metadata: ImageMetadata = ImageMetadata() {
        didSet {
            settings.savedMetadata = metadata
            updateAnnotationPreview()
        }
    }
    @Published var isProcessing = false
    @Published var errorMessage: String?
    @Published var settings: AppSettings = AppSettings() {
        didSet {
            saveSettings()
            updateAnnotationPreview()
        }
    }
    
    private let imageProcessor = ImageProcessor()
    
    init() {
        loadSettings()
        // Restore saved metadata when app starts
        self.metadata = settings.savedMetadata
    }
    
    // MARK: - Image Loading
    
    func loadImage(from url: URL) {
        Task {
            do {
                currentImageURL = url
                let result = try await imageProcessor.loadImage(from: url)
                await MainActor.run {
                    self.currentImage = result.nsImage
                    
                    // Check if extracted metadata has any values
                    let hasExtractedMetadata = !result.metadata.title.isEmpty ||
                        !result.metadata.dateTime.isEmpty ||
                        !result.metadata.location.isEmpty ||
                        !result.metadata.instrument.isEmpty ||
                        !result.metadata.exposure.isEmpty ||
                        !result.metadata.author.isEmpty ||
                        !result.metadata.copyright.isEmpty
                    
                    if hasExtractedMetadata {
                        // Ask user if they want to replace current metadata
                        self.showMetadataReplaceDialog(with: result.metadata)
                    }
                    
                    self.errorMessage = nil
                    self.updateAnnotationPreview()
                }
            } catch {
                await MainActor.run {
                    self.errorMessage = "Failed to load image: \(error.localizedDescription)"
                }
            }
        }
    }
    
    private func showMetadataReplaceDialog(with extractedMetadata: ImageMetadata) {
        let alert = NSAlert()
        alert.messageText = "Image Contains Metadata"
        alert.informativeText = "The image has embedded metadata. Do you want to replace your current field values with the extracted metadata?"
        alert.addButton(withTitle: "Replace")
        alert.addButton(withTitle: "Keep Current")
        alert.alertStyle = .informational
        
        let response = alert.runModal()
        if response == .alertFirstButtonReturn {
            self.metadata = extractedMetadata
        }
        // If "Keep Current" is clicked, do nothing (metadata stays as is)
    }
    
    // MARK: - Live Annotation Preview
    
    private func updateAnnotationPreview() {
        guard let image = currentImage else {
            annotatedPreview = nil
            return
        }
        
        Task {
            let config = AnnotationConfig(
                inputPath: currentImageURL?.path ?? "",
                outputPath: "",
                format: settings.outputFormat,
                metadata: metadata,
                jpegQuality: settings.jpegQuality,
                boxWidthPercent: settings.textboxWidthPercent,
                fontColor: settings.getFontColor(),
                fontName: settings.fontName,
                fontSize: settings.fontSize,
                corner: settings.annotationCorner
            )
            
            let previewed = await imageProcessor.renderAnnotationPreview(
                on: image,
                with: metadata,
                config: config
            )
            
            await MainActor.run {
                self.annotatedPreview = previewed
            }
        }
    }
    
    // MARK: - Image Annotation & Export
    
    func annotateAndExport(to outputURL: URL) {
        isProcessing = true
        
        Task {
            do {
                guard let inputURL = currentImageURL else {
                    throw ImageSignerError.noImageLoaded
                }
                
                let config = AnnotationConfig(
                    inputPath: inputURL.path,
                    outputPath: outputURL.path,
                    format: settings.outputFormat,
                    metadata: metadata,
                    jpegQuality: settings.jpegQuality,
                    boxWidthPercent: settings.textboxWidthPercent,
                    fontColor: settings.getFontColor(),
                    fontName: settings.fontName,
                    fontSize: settings.fontSize,
                    corner: settings.annotationCorner
                )
                
                try await imageProcessor.annotate(config: config)
                
                await MainActor.run {
                    self.isProcessing = false
                    self.errorMessage = nil
                }
            } catch {
                await MainActor.run {
                    self.isProcessing = false
                    self.errorMessage = "Annotation failed: \(error.localizedDescription)"
                }
            }
        }
    }
    
    // MARK: - Settings Persistence
    
    private func loadSettings() {
        if let data = UserDefaults.standard.data(forKey: "AppSettings"),
           let decoded = try? JSONDecoder().decode(AppSettings.self, from: data) {
            self.settings = decoded
        }
    }
    
    private func saveSettings() {
        if let encoded = try? JSONEncoder().encode(settings) {
            UserDefaults.standard.set(encoded, forKey: "AppSettings")
        }
    }
}
