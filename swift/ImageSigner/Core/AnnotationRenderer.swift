import Foundation
import AppKit

/// Renders text annotations onto images with configurable positioning and formatting.
actor AnnotationRenderer {
    
    /// Render metadata text onto an image
    func renderAnnotation(
        on nsImage: NSImage,
        with metadata: ImageMetadata,
        config: AnnotationConfig
    ) -> NSImage {
        // Collect non-empty metadata fields
        let lines = formatMetadataLines(metadata)
        
        guard !lines.isEmpty else {
            return nsImage
        }
        
        // Create new image with annotation
        let size = nsImage.size
        let annotatedImage = NSImage(size: size)
        
        // Draw onto the new image
        annotatedImage.lockFocus()
        defer { annotatedImage.unlockFocus() }
        
        // Draw original image
        nsImage.draw(
            in: NSRect(origin: .zero, size: size),
            from: NSRect(origin: .zero, size: size),
            operation: .sourceOver,
            fraction: 1
        )
        
        // Draw annotation overlay
        drawTextBox(
            lines: lines,
            imageSize: size,
            color: config.fontColor,
            fontName: config.fontName,
            fontSize: config.fontSize,
            boxWidthPercent: config.boxWidthPercent,
            corner: config.corner
        )
        
        return annotatedImage
    }
    
    // MARK: - Private Helpers
    
    /// Format metadata into displayable lines
    private func formatMetadataLines(_ metadata: ImageMetadata) -> [String] {
        var lines: [String] = []
        
        // Add fields in order if non-empty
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
        
        // Add processing section if present
        if !metadata.processing.isEmpty {
            lines.append("")
            lines.append("Processing:")
            lines.append(metadata.processing)
        }
        
        return lines
    }
    
    /// Draw a text box with metadata
    private func drawTextBox(
        lines: [String],
        imageSize: NSSize,
        color: NSColor,
        fontName: String,
        fontSize: Int,
        boxWidthPercent: Int,
        corner: AnnotationCorner
    ) {
        let width = imageSize.width
        let height = imageSize.height
        
        // Box dimensions: percentage of image width
        let boxWidth = width * CGFloat(boxWidthPercent) / 100.0
        let padding: CGFloat = 8
        let lineHeight: CGFloat = CGFloat(fontSize) + 3
        
        // Calculate box height based on number of lines
        let textHeight = CGFloat(lines.count) * lineHeight + padding * 2
        
        // Position based on corner
        let boxRect: NSRect
        switch corner {
        case .topLeft:
            boxRect = NSRect(
                x: padding,
                y: height - textHeight - padding,
                width: boxWidth,
                height: textHeight
            )
        case .topRight:
            boxRect = NSRect(
                x: width - boxWidth - padding,
                y: height - textHeight - padding,
                width: boxWidth,
                height: textHeight
            )
        case .bottomLeft:
            boxRect = NSRect(
                x: padding,
                y: padding,
                width: boxWidth,
                height: textHeight
            )
        case .bottomRight:
            boxRect = NSRect(
                x: width - boxWidth - padding,
                y: padding,
                width: boxWidth,
                height: textHeight
            )
        }
        
        // Draw semi-transparent background
        drawBoxBackground(boxRect)
        
        // Draw text lines
        drawTextLines(
            lines,
            startingAt: NSPoint(x: boxRect.minX + padding, y: boxRect.maxY - lineHeight),
            lineHeight: lineHeight,
            maxWidth: boxWidth - padding * 2,
            color: color,
            fontName: fontName,
            fontSize: fontSize
        )
    }
    
    /// Draw semi-transparent background box
    private func drawBoxBackground(_ rect: NSRect) {
        // Transparent background (no fill, just border)
        NSColor.clear.setFill()
        NSBezierPath(rect: rect).fill()
        
        // Light border
        NSColor(red: 0.3, green: 0.3, blue: 0.3, alpha: 0.9).setStroke()
        let border = NSBezierPath(rect: rect)
        border.lineWidth = 1
        border.stroke()
    }
    
    /// Draw text lines onto image
    private func drawTextLines(
        _ lines: [String],
        startingAt origin: NSPoint,
        lineHeight: CGFloat,
        maxWidth: CGFloat,
        color: NSColor,
        fontName: String,
        fontSize: Int
    ) {
        let font: NSFont
        if fontName == "System" {
            font = NSFont.systemFont(ofSize: CGFloat(fontSize))
        } else {
            font = NSFont(name: fontName, size: CGFloat(fontSize)) ?? NSFont.systemFont(ofSize: CGFloat(fontSize))
        }
        
        let paragraphStyle = NSMutableParagraphStyle()
        paragraphStyle.lineHeightMultiple = 1.0
        
        let attributes: [NSAttributedString.Key: Any] = [
            .font: font,
            .foregroundColor: color,
            .paragraphStyle: paragraphStyle
        ]
        
        var currentY = origin.y
        
        for line in lines {
            let wrappedLines = wrapText(line, maxWidth: maxWidth, font: font)
            
            for wrappedLine in wrappedLines {
                let attributedString = NSAttributedString(string: wrappedLine, attributes: attributes)
                attributedString.draw(at: NSPoint(x: origin.x, y: currentY))
                currentY -= lineHeight
            }
        }
    }
    
    /// Wrap text to fit within maximum width
    private func wrapText(_ text: String, maxWidth: CGFloat, font: NSFont) -> [String] {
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
    
    /// Calculate text size for given font
    private func textSize(_ text: String, font: NSFont) -> NSSize {
        let attributes = [NSAttributedString.Key.font: font]
        return (text as NSString).size(withAttributes: attributes)
    }
}

