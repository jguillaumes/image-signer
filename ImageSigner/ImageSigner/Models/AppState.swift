import Foundation
import Combine

/// Central app state management for the image-signer macOS application.
/// Tracks the current image, metadata, settings, and processing state.
class AppState: ObservableObject {
    @Published var currentImageURL: URL?
    @Published var currentImage: NSImage?
    @Published var metadata: ImageMetadata = ImageMetadata()
    @Published var isProcessing = false
    @Published var errorMessage: String?
    @Published var settings: AppSettings = AppSettings()
    
    private let imageProcessor = ImageProcessor()
    
    // MARK: - Image Loading
    
    func loadImage(from url: URL) {
        Task {
            do {
                currentImageURL = url
                let result = try await imageProcessor.loadImage(from: url)
                await MainActor.run {
                    self.currentImage = result.nsImage
                    self.metadata = result.metadata
                    self.errorMessage = nil
                }
            } catch {
                await MainActor.run {
                    self.errorMessage = "Failed to load image: \(error.localizedDescription)"
                }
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
                    fontColor: settings.fontColor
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
}
