import Foundation
import AppKit

/// Detects and handles image format-specific operations.
enum ImageFormatDetector {
    
    /// Detect image format from file URL
    static func detectFormat(from url: URL) throws -> ImageFormat {
        let ext = url.pathExtension.lowercased()
        
        switch ext {
        case "jpg", "jpeg":
            return .jpeg
        case "png":
            return .png
        case "tiff", "tif":
            return .tiff
        case "fits", "fit", "fts":
            // FITS is input-only and has no ImageFormat; see FitsReader.
            throw ImageSignerError.unsupportedFormat
        default:
            throw ImageSignerError.unsupportedFormat
        }
    }
    
    /// Verify format by reading magic bytes (file signature)
    static func verifyFormatByMagicBytes(data: Data) -> ImageFormat? {
        guard data.count >= 4 else { return nil }
        
        let bytes = [UInt8](data.prefix(4))
        
        // JPEG: FF D8 FF
        if bytes[0] == 0xFF && bytes[1] == 0xD8 && bytes[2] == 0xFF {
            return .jpeg
        }
        
        // PNG: 89 50 4E 47
        if bytes[0] == 0x89 && bytes[1] == 0x50 && bytes[2] == 0x4E && bytes[3] == 0x47 {
            return .png
        }
        
        // TIFF (little-endian: 49 49 2A 00 or big-endian: 4D 4D 00 2A)
        if (bytes[0] == 0x49 && bytes[1] == 0x49 && bytes[2] == 0x2A && bytes[3] == 0x00) ||
           (bytes[0] == 0x4D && bytes[1] == 0x4D && bytes[2] == 0x00 && bytes[3] == 0x2A) {
            return .tiff
        }
        
        return nil
    }
}
