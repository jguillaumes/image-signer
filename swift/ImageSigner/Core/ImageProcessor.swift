import Foundation
import AppKit

/// Handles image loading, processing, and export operations.
/// Acts as the bridge between UI and image processing logic.
actor ImageProcessor {
    private let imageLoader = ImageLoader()
    private let imageWriter = ImageWriter()
    private let metadataExtractor = MetadataExtractor()
    private let annotationRenderer = AnnotationRenderer()
    
    /// Load an image and extract its metadata
    func loadImage(from url: URL) async throws -> (nsImage: NSImage, metadata: ImageMetadata) {
        let loaded = try await imageLoader.loadImage(from: url)
        
        guard let format = loaded.format else {
            return (loaded.nsImage, try FitsReader.readMetadata(at: url))
        }
        let metadata = try await extractMetadata(from: url, format: format, nsImage: loaded.nsImage)
        return (loaded.nsImage, metadata)
    }
    
    /// Render live preview of annotation (for UI display)
    func renderAnnotationPreview(
        on nsImage: NSImage,
        with metadata: ImageMetadata,
        config: AnnotationConfig
    ) async -> NSImage {
        return await annotationRenderer.renderAnnotation(
            on: nsImage,
            with: metadata,
            config: config
        )
    }
    
    /// Annotate image with metadata and export to specified format
    func annotate(config: AnnotationConfig) async throws {
        // Load input image
        let loaded = try await imageLoader.loadImage(from: URL(fileURLWithPath: config.inputPath))
        let baseImage = config.transform.apply(to: loaded.nsImage)
        
        // Phase 4 - Render annotation overlay
        let annotatedImage = await annotationRenderer.renderAnnotation(
            on: baseImage,
            with: config.metadata,
            config: config
        )
        
        // Export annotated image
        try await imageWriter.writeImage(
            annotatedImage,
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
        return try await metadataExtractor.extractMetadata(from: url, format: format, nsImage: nsImage)
    }
}
