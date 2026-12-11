import Foundation
import AppKit

/// Handles image loading, processing, and export operations.
/// Acts as the bridge between UI and image processing logic.
actor ImageProcessor {
    
    /// Load an image and extract its metadata
    func loadImage(from url: URL) async throws -> (nsImage: NSImage, metadata: ImageMetadata) {
        let imageData = try Data(contentsOf: url)
        guard let nsImage = NSImage(data: imageData) else {
            throw ImageSignerError.unsupportedFormat
        }
        
        let metadata = try extractMetadata(from: url, imageData: imageData)
        return (nsImage, metadata)
    }
    
    /// Annotate image with metadata and export to specified format
    func annotate(config: AnnotationConfig) async throws {
        // TODO: Implement annotation logic
        // This will involve:
        // 1. Reading the input image
        // 2. Decoding format-specific data (FITS, TIFF, JPEG, PNG)
        // 3. Extracting or synthesizing EXIF/metadata
        // 4. Rendering text overlay
        // 5. Writing output in requested format
        
        throw ImageSignerError.annotationFailed("Annotation not yet implemented")
    }
    
    // MARK: - Private Helpers
    
    private func extractMetadata(from url: URL, imageData: Data) throws -> ImageMetadata {
        // TODO: Extract EXIF, FITS headers, etc.
        // For now, return empty metadata
        return ImageMetadata()
    }
}
