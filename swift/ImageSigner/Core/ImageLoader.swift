import Foundation
import AppKit

/// Handles image loading and format-specific operations.
actor ImageLoader {
    
    /// Loaded image data with metadata
    struct LoadedImage {
        let nsImage: NSImage
        /// Raster format of the input; nil for FITS, which is input-only.
        let format: ImageFormat?
        let size: CGSize
        let colorSpace: NSColorSpace
        let hasAlpha: Bool
    }
    
    /// Load image from URL with format detection and validation
    func loadImage(from url: URL) async throws -> LoadedImage {
        if FitsReader.isFITS(at: url) {
            let nsImage = try FitsReader.readImage(at: url)
            return LoadedImage(
                nsImage: nsImage,
                format: nil,
                size: nsImage.size,
                colorSpace: NSColorSpace.genericRGB,
                hasAlpha: false
            )
        }
        
        let data = try Data(contentsOf: url)
        
        // Detect format from magic bytes
        guard let detectedFormat = ImageFormatDetector.verifyFormatByMagicBytes(data: data) else {
            throw ImageSignerError.unsupportedFormat
        }
        
        // Create NSImage from data
        guard let nsImage = NSImage(data: data) else {
            throw ImageSignerError.annotationFailed("Failed to decode image data")
        }
        
        guard let size = nsImage.size as CGSize? else {
            throw ImageSignerError.annotationFailed("Invalid image size")
        }
        
        // Determine color space and alpha
        let (colorSpace, hasAlpha) = try determineColorProperties(nsImage)
        
        return LoadedImage(
            nsImage: nsImage,
            format: detectedFormat,
            size: size,
            colorSpace: colorSpace,
            hasAlpha: hasAlpha
        )
    }
    
    /// Convert NSImage to CGImage for pixel manipulation
    func toCGImage(_ nsImage: NSImage) -> CGImage? {
        guard let cgImage = nsImage.cgImage(forProposedRect: nil, context: nil, hints: nil) else {
            return nil
        }
        return cgImage
    }
    
    /// Convert NSImage to bitmap for pixel access
    func toBitmapData(_ nsImage: NSImage) -> (data: NSBitmapImageRep, cgImage: CGImage)? {
        guard let cgImage = toCGImage(nsImage) else { return nil }
        
        let bitmapRep = NSBitmapImageRep(cgImage: cgImage)
        return (bitmapRep, cgImage)
    }
    
    // MARK: - Private Helpers
    
    private func determineColorProperties(_ nsImage: NSImage) throws -> (colorSpace: NSColorSpace, hasAlpha: Bool) {
        // Try to get CGImage to inspect color properties
        if let cgImage = toCGImage(nsImage) {
            let colorSpace = cgImage.colorSpace.flatMap { NSColorSpace(cgColorSpace: $0) }
                ?? NSColorSpace.genericRGB
            let hasAlpha = cgImage.alphaInfo != .none
            return (colorSpace, hasAlpha)
        }
        
        // Fallback to generic RGB
        return (NSColorSpace.genericRGB, false)
    }
}
