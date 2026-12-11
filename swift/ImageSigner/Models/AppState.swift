import Foundation
import Combine
import AppKit

/// Central app state management for the image-signer macOS application.
/// Tracks the current image, metadata, settings, and processing state.
@MainActor
class AppState: ObservableObject {
    @Published var currentImageURL: URL?
    /// The loaded image with `transform` applied; this is what the preview is drawn on.
    @Published var currentImage: NSImage?
    /// Flips and rotations chosen for the current image; reset whenever a new image is loaded.
    @Published private(set) var transform = ImageTransform()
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
    private var sourceImage: NSImage?
    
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
                    self.sourceImage = result.nsImage
                    self.transform = ImageTransform()
                    self.currentImage = result.nsImage
                    
                    // Only fields the image actually provides can replace current values
                    let merged = self.metadata.merging(extracted: result.metadata)
                    if merged != self.metadata {
                        self.showMetadataReplaceDialog(with: merged)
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
    
    // MARK: - Image Transform
    
    func flipHorizontally() { applyTransform { $0.flippedHorizontally() } }
    func flipVertically() { applyTransform { $0.flippedVertically() } }
    func rotateLeft() { applyTransform { $0.rotatedLeft() } }
    func rotateRight() { applyTransform { $0.rotatedRight() } }
    
    /// Forgets the loaded image, e.g. when the selection is cleared.
    func clearImage() {
        currentImageURL = nil
        currentImage = nil
        sourceImage = nil
        transform = ImageTransform()
    }
    
    private func applyTransform(_ change: (ImageTransform) -> ImageTransform) {
        guard let source = sourceImage else { return }
        let newTransform = change(transform)
        transform = newTransform
        
        Task {
            let image = newTransform.apply(to: source)
            await MainActor.run {
                // Ignore results that were overtaken by a later click or a newly loaded image.
                guard self.transform == newTransform, self.sourceImage === source else { return }
                self.currentImage = image
                self.updateAnnotationPreview()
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
                    corner: settings.annotationCorner,
                    transform: transform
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
