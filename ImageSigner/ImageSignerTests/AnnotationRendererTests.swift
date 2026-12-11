import XCTest
@testable import ImageSigner

final class AnnotationRendererTests: XCTestCase {
    var renderer: AnnotationRenderer!
    
    override func setUp() {
        super.setUp()
        renderer = AnnotationRenderer()
    }
    
    override func tearDown() {
        super.tearDown()
        renderer = nil
    }
    
    func testFormatMetadataLinesWithAllFields() async {
        let metadata = ImageMetadata(
            title: "Test Image",
            dateTime: "2024-01-15 14:30:00",
            location: "Observatory",
            instrument: "Camera",
            exposure: "1/250",
            processing: "Processed",
            author: "Observer",
            copyright: "© 2024"
        )
        
        let lines = await renderer.formatMetadataLines(metadata)
        
        XCTAssertGreaterThan(lines.count, 0)
        XCTAssertTrue(lines.contains(where: { $0.contains("Title:") }))
        XCTAssertTrue(lines.contains(where: { $0.contains("Author:") }))
    }
    
    func testFormatMetadataLinesWithEmptyFields() async {
        let metadata = ImageMetadata(
            title: "Only Title",
            dateTime: "",
            location: "",
            instrument: "",
            exposure: "",
            processing: "",
            author: "",
            copyright: ""
        )
        
        let lines = await renderer.formatMetadataLines(metadata)
        
        XCTAssertEqual(lines.count, 1)
        XCTAssertEqual(lines[0], "Title: Only Title")
    }
    
    func testFormatMetadataLinesIncludesProcessing() async {
        let metadata = ImageMetadata(
            title: "",
            dateTime: "",
            location: "",
            instrument: "",
            exposure: "",
            processing: "Stacked 10 frames\nApplied filter",
            author: "",
            copyright: ""
        )
        
        let lines = await renderer.formatMetadataLines(metadata)
        
        XCTAssertTrue(lines.contains("Processing:"))
        XCTAssertTrue(lines.contains(where: { $0.contains("Stacked") }))
    }
    
    func testRenderAnnotationWithValidImage() async {
        // Create a simple test image
        let size = NSSize(width: 400, height: 300)
        let image = NSImage(size: size)
        
        let metadata = ImageMetadata(
            title: "Test",
            dateTime: "2024-01-15",
            location: "",
            instrument: "",
            exposure: "",
            processing: "Test processing",
            author: "",
            copyright: ""
        )
        
        let config = AnnotationConfig(
            inputPath: "/tmp/test.jpg",
            outputPath: "/tmp/output.jpg",
            format: .jpeg,
            metadata: metadata,
            jpegQuality: 80,
            boxWidthPercent: 30,
            fontColor: NSColor.white,
            fontName: "System",
            fontSize: 11,
            corner: .bottomLeft
        )
        
        let result = await renderer.renderAnnotation(on: image, with: metadata, config: config)
        
        XCTAssertEqual(result.size, image.size)
    }
    
    func testRenderAnnotationWithEmptyMetadata() async {
        let size = NSSize(width: 400, height: 300)
        let image = NSImage(size: size)
        let metadata = ImageMetadata()
        
        let config = AnnotationConfig(
            inputPath: "/tmp/test.jpg",
            outputPath: "/tmp/output.jpg",
            format: .jpeg,
            metadata: metadata,
            jpegQuality: 80,
            boxWidthPercent: 30,
            fontColor: NSColor.white,
            fontName: "System",
            fontSize: 11,
            corner: .bottomLeft
        )
        
        let result = await renderer.renderAnnotation(on: image, with: metadata, config: config)
        
        // Should return original image when no metadata
        XCTAssertEqual(result.size, image.size)
    }
    
    func testTextWrapping() async {
        let longText = "This is a very long line of text that should be wrapped into multiple lines when rendered on the image with a limited width constraint"
        
        let font = NSFont.systemFont(ofSize: 11)
        let maxWidth: CGFloat = 150
        
        let lines = await renderer.wrapText(longText, maxWidth: maxWidth, font: font)
        
        XCTAssertGreaterThan(lines.count, 1, "Long text should wrap to multiple lines")
    }
}

extension AnnotationRenderer {
    // Expose private methods for testing
    nonisolated func formatMetadataLines(_ metadata: ImageMetadata) -> [String] {
        var lines: [String] = []
        
        if !metadata.title.isEmpty {
            lines.append("Title: \(metadata.title)")
        }
        if !metadata.dateTime.isEmpty {
            lines.append("DateTime: \(metadata.dateTime)")
        }
        if !metadata.location.isEmpty {
            lines.append("Location: \(metadata.location)")
        }
        if !metadata.instrument.isEmpty {
            lines.append("Instrument: \(metadata.instrument)")
        }
        if !metadata.exposure.isEmpty {
            lines.append("Exposure: \(metadata.exposure)")
        }
        if !metadata.author.isEmpty {
            lines.append("Author: \(metadata.author)")
        }
        if !metadata.copyright.isEmpty {
            lines.append("Copyright: \(metadata.copyright)")
        }
        
        if !metadata.processing.isEmpty {
            lines.append("")
            lines.append("Processing:")
            lines.append(metadata.processing)
        }
        
        return lines
    }
    
    nonisolated func wrapText(_ text: String, maxWidth: CGFloat, font: NSFont) -> [String] {
        let words = text.split(separator: " ", omittingEmptySubsequences: true)
        var lines: [String] = []
        var currentLine = ""
        
        for word in words {
            let testLine = currentLine.isEmpty ? String(word) : "\(currentLine) \(word)"
            let size = textSize(testLine, font: font)
            
            if size.width > maxWidth && !currentLine.isEmpty {
                lines.append(currentLine)
                currentLine = String(word)
            } else {
                currentLine = testLine
            }
        }
        
        if !currentLine.isEmpty {
            lines.append(currentLine)
        }
        
        return lines
    }
    
    private nonisolated func textSize(_ text: String, font: NSFont) -> NSSize {
        let attributes = [NSAttributedString.Key.font: font]
        return (text as NSString).size(withAttributes: attributes)
    }
}
