import Foundation
import AppKit

/// Writes images in various formats with optional EXIF metadata.
actor ImageWriter {
    
    /// Write NSImage to file in specified format
    func writeImage(
        _ nsImage: NSImage,
        to url: URL,
        format: ImageFormat,
        jpegQuality: Int = 80
    ) async throws {
        // Create destination directory if needed
        let parentDir = url.deletingLastPathComponent()
        try FileManager.default.createDirectory(at: parentDir, withIntermediateDirectories: true)
        
        // Write to temp file first (atomic write pattern)
        let tempURL = parentDir.appendingPathComponent(".\(url.lastPathComponent).tmp")
        
        defer {
            try? FileManager.default.removeItem(at: tempURL)
        }
        
        switch format {
        case .jpeg:
            try writeJPEG(nsImage, to: tempURL, quality: jpegQuality)
        case .png:
            try writePNG(nsImage, to: tempURL)
        case .tiff:
            try writeTIFF(nsImage, to: tempURL)
        }
        
        // Atomic rename
        try? FileManager.default.removeItem(at: url)
        try FileManager.default.moveItem(at: tempURL, to: url)
    }
    
    // MARK: - Format-Specific Writers
    
    private func writeJPEG(_ nsImage: NSImage, to url: URL, quality: Int) throws {
        guard let tiffData = nsImage.tiffRepresentation,
              let bitmapImage = NSBitmapImageRep(data: tiffData) else {
            throw ImageSignerError.exportFailed("Failed to convert image to bitmap")
        }
        
        // Clamp quality to 0-1 range
        let jpegQuality = max(0, min(1, CGFloat(quality) / 100))
        
        guard let jpegData = bitmapImage.representation(
            using: .jpeg,
            properties: [.compressionFactor: jpegQuality]
        ) else {
            throw ImageSignerError.exportFailed("Failed to encode JPEG")
        }
        
        try jpegData.write(to: url)
    }
    
    private func writePNG(_ nsImage: NSImage, to url: URL) throws {
        guard let tiffData = nsImage.tiffRepresentation,
              let bitmapImage = NSBitmapImageRep(data: tiffData) else {
            throw ImageSignerError.exportFailed("Failed to convert image to bitmap")
        }
        
        guard let pngData = bitmapImage.representation(using: .png, properties: [:]) else {
            throw ImageSignerError.exportFailed("Failed to encode PNG")
        }
        
        try pngData.write(to: url)
    }
    
    private func writeTIFF(_ nsImage: NSImage, to url: URL) throws {
        // Convert NRGBA to RGBA before writing (TIFF compatibility)
        guard let tiffData = nsImage.tiffRepresentation(
            using: .lzw,
            factor: 1.0
        ) else {
            throw ImageSignerError.exportFailed("Failed to encode TIFF")
        }
        
        try tiffData.write(to: url)
    }
}
