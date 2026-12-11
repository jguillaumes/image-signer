import Foundation
import AppKit

/// Handles image loading, processing, and export operations.
/// Acts as the bridge between UI and image processing logic.
actor ImageProcessor {
    private let imageLoader = ImageLoader()
    private let imageWriter = ImageWriter()
    
    /// Load an image and extract its metadata
    func loadImage(from url: URL) async throws -> (nsImage: NSImage, metadata: ImageMetadata) {
        let loaded = try await imageLoader.loadImage(from: url)
        
        let metadata = try await extractMetadata(from: url, format: loaded.format, nsImage: loaded.nsImage)
        return (loaded.nsImage, metadata)
    }
    
    /// Annotate image with metadata and export to specified format
    func annotate(config: AnnotationConfig) async throws {
        // Load input image
        let loaded = try await imageLoader.loadImage(from: URL(fileURLWithPath: config.inputPath))
        
        // TODO: Phase 4 - Render annotation overlay
        // For now, just re-export without annotation
        try await imageWriter.writeImage(
            loaded.nsImage,
            to: URL(fileURLWithPath: config.outputPath),
            format: config.format,
            jpegQuality: config.jpegQuality
        )
    }
    
    // MARK: - Private Helpers
    
    private func extractMetadata(
        from url: URL,
        format: ImageFormat,
        nsImage: NSImage
    ) async throws -> ImageMetadata {
        // TODO: Phase 3 - Extract format-specific metadata
        // - EXIF from JPEG/PNG
        // - FITS headers
        // For now, return empty metadata
        return ImageMetadata()
    }
}
