import Foundation
import AppKit

/// Data models for the image-signer application.

struct ImageMetadata: Codable, Equatable {
    var title: String = ""
    var dateTime: String = ""
    var location: String = ""
    var instrument: String = ""
    var exposure: String = ""
    var processing: String = ""
    var author: String = ""
    var copyright: String = ""
    
    /// Returns a copy where every non-empty field of `extracted` replaces the current one.
    func merging(extracted: ImageMetadata) -> ImageMetadata {
        var result = self
        func take(_ keyPath: WritableKeyPath<ImageMetadata, String>) {
            if !extracted[keyPath: keyPath].isEmpty { result[keyPath: keyPath] = extracted[keyPath: keyPath] }
        }
        take(\.title); take(\.dateTime); take(\.location); take(\.instrument)
        take(\.exposure); take(\.processing); take(\.author); take(\.copyright)
        return result
    }
}

enum AnnotationCorner: String, CaseIterable, Codable {
    case topLeft = "top-left"
    case topRight = "top-right"
    case bottomLeft = "bottom-left"
    case bottomRight = "bottom-right"
    
    var displayName: String {
        switch self {
        case .topLeft:
            return "Top Left"
        case .topRight:
            return "Top Right"
        case .bottomLeft:
            return "Bottom Left"
        case .bottomRight:
            return "Bottom Right"
        }
    }
}

struct AnnotationConfig {
    let inputPath: String
    let outputPath: String
    let format: ImageFormat
    let metadata: ImageMetadata
    let jpegQuality: Int
    let boxWidthPercent: Int
    let fontColor: NSColor
    let fontName: String
    let fontSize: Int
    let corner: AnnotationCorner
    /// Flips and rotations applied to the input image before annotating it.
    var transform: ImageTransform = ImageTransform()
}

enum ImageFormat: String, CaseIterable, Codable {
    case jpeg = "JPEG"
    case png = "PNG"
    case tiff = "TIFF"
    
    var fileExtension: String {
        self.rawValue.lowercased()
    }
}

enum ImageSignerError: LocalizedError {
    case noImageLoaded
    case unsupportedFormat
    case annotationFailed(String)
    case exportFailed(String)
    case loadFailed(String)
    
    var errorDescription: String? {
        switch self {
        case .noImageLoaded:
            return "No image loaded. Please select an image first."
        case .unsupportedFormat:
            return "This image format is not supported."
        case .annotationFailed(let detail):
            return "Annotation failed: \(detail)"
        case .exportFailed(let detail):
            return "Export failed: \(detail)"
        case .loadFailed(let detail):
            return "Load failed: \(detail)"
        }
    }
}

struct AppSettings: Codable {
    var outputFormat: ImageFormat = .jpeg
    var jpegQuality: Int = 80
    var fontColorHex: String = "#FFFFFF"
    var fontName: String = "System"
    var fontSize: Int = 22
    var textboxWidthPercent: Int = 20
    var annotationCorner: AnnotationCorner = .bottomLeft
    var lastInputDirectory: String?
    var lastOutputDirectory: String?
    var savedMetadata: ImageMetadata = ImageMetadata()
    var useInputDirAsOutputDir: Bool = false

    enum CodingKeys: String, CodingKey {
        case outputFormat = "output-format"
        case jpegQuality = "jpeg-quality"
        case fontColorHex = "font-color"
        case fontName = "font-name"
        case fontSize = "font-size"
        case textboxWidthPercent = "textbox-width-percent"
        case annotationCorner = "annotation-corner"
        case lastInputDirectory = "initial-directory"
        case lastOutputDirectory = "output-directory"
        case savedMetadata = "saved-metadata"
        case useInputDirAsOutputDir = "use-input-dir-as-output-dir"
    }
    
    /// Convert NSColor to AppSettings (storing hex)
    mutating func setFontColor(_ color: NSColor) {
        fontColorHex = color.hexString
    }
    
    /// Get NSColor from stored hex
    func getFontColor() -> NSColor {
        NSColor(hex: fontColorHex) ?? .white
    }
    
    /// Get NSFont from stored name and size
    func getFont() -> NSFont {
        if fontName == "System" {
            return NSFont.systemFont(ofSize: CGFloat(fontSize))
        }
        return NSFont(name: fontName, size: CGFloat(fontSize)) ?? NSFont.systemFont(ofSize: CGFloat(fontSize))
    }
}
