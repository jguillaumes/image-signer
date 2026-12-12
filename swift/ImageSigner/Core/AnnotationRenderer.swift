import Foundation
import AppKit

private struct AnnotationLine {
    let text: String
    let isBold: Bool
}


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
        
        // Work at pixel dimensions to avoid a white edge caused by point/pixel
        // mismatch when the source image DPI != 72.
        guard let sourceCG = nsImage.cgImage(forProposedRect: nil, context: nil, hints: nil) else {
            return nsImage
        }
        let pixelWidth  = sourceCG.width
        let pixelHeight = sourceCG.height
        let pixelSize   = NSSize(width: pixelWidth, height: pixelHeight)
        
        let colorSpace = sourceCG.colorSpace ?? CGColorSpaceCreateDeviceRGB()
        guard let context = CGContext(
            data: nil,
            width: pixelWidth,
            height: pixelHeight,
            bitsPerComponent: sourceCG.bitsPerComponent,
            bytesPerRow: 0,
            space: colorSpace,
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
        ) else {
            return nsImage
        }
        
        // Draw original image pixel-exact
        context.draw(sourceCG, in: CGRect(origin: .zero, size: CGSize(width: pixelWidth, height: pixelHeight)))
        
        // Switch to AppKit drawing on this context for text overlay
        let nsContext = NSGraphicsContext(cgContext: context, flipped: false)
        NSGraphicsContext.saveGraphicsState()
        NSGraphicsContext.current = nsContext
        
        // Draw annotation overlay at pixel dimensions
        drawTextBox(
            lines: lines,
            imageSize: pixelSize,
            color: config.fontColor,
            fontName: config.fontName,
            fontSize: config.fontSize,
            boxWidthPercent: config.boxWidthPercent,
            corner: config.corner
        )
        
        NSGraphicsContext.restoreGraphicsState()
        
        guard let outputCG = context.makeImage() else { return nsImage }
        return NSImage(cgImage: outputCG, size: nsImage.size)
    }
    
    // MARK: - Private Helpers
    
    /// Format metadata into displayable lines
private func formatMetadataLines(_ metadata: ImageMetadata) -> [AnnotationLine] {
    var lines: [AnnotationLine] = []

    if !metadata.title.isEmpty {
        lines.append(AnnotationLine(text: metadata.title, isBold: true))
    }
    if !metadata.dateTime.isEmpty {
        lines.append(AnnotationLine(text: "DateTime: \(metadata.dateTime)", isBold: false))
    }
    if !metadata.location.isEmpty {
        lines.append(AnnotationLine(text: "Location: \(metadata.location)", isBold: false))
    }
    if !metadata.instrument.isEmpty {
        lines.append(AnnotationLine(text: "Instrument: \(metadata.instrument)", isBold: false))
    }
    if !metadata.exposure.isEmpty {
        lines.append(AnnotationLine(text: "Exposure: \(metadata.exposure)", isBold: false))
    }
    if !metadata.author.isEmpty {
        lines.append(AnnotationLine(text: "Author: \(metadata.author)", isBold: false))
    }
    if !metadata.copyright.isEmpty {
        lines.append(AnnotationLine(text: "Copyright: \(metadata.copyright)", isBold: false))
    }

    if !metadata.processing.isEmpty {
        lines.append(AnnotationLine(text: "", isBold: false))
        lines.append(AnnotationLine(text: "Processing:", isBold: false))
        lines.append(AnnotationLine(text: metadata.processing, isBold: false))
    }

    return lines
}   
    /// Minimum font size the auto-shrink loop will try before giving up.
    private static let minFontSize = 7

    /// Draw a text box with metadata, auto-shrinking the font if the box would
    /// overflow the image. Mirrors the Go version's downward size loop.
    private func drawTextBox(
        lines: [AnnotationLine],
        imageSize: NSSize,
        color: NSColor,
        fontName: String,
        fontSize: Int,
        boxWidthPercent: Int,
        corner: AnnotationCorner
    ) {
        let width = imageSize.width
        let height = imageSize.height
        let margin: CGFloat = 8
        let padding: CGFloat = 6

        let maxBoxWidth = min(width - 2 * margin, width * CGFloat(boxWidthPercent) / 100.0)
        let maxTextWidth = maxBoxWidth - 2 * padding
        let availableHeight = height - 2 * margin

        guard maxTextWidth > 0, availableHeight > 0 else { return }

        // Try font sizes from the requested size down to the minimum.
        var size = fontSize
        while size >= Self.minFontSize {
            let font = makeFont(name: fontName, size: size)
            let boldFont = makeBoldFont(name: fontName, size: size)
            let lineHeight = font.ascender - font.descender + font.leading + 2

            // Wrap all lines at this size and count total wrapped lines.
            var wrappedLines: [AnnotationLine] = []
            for line in lines {
                let measureFont = line.isBold ? boldFont : font
                wrappedLines.append(contentsOf: wrapText(line, maxWidth: maxTextWidth, font: measureFont))
            }

            let boxHeight = CGFloat(wrappedLines.count) * lineHeight + 2 * padding
            if boxHeight <= availableHeight {
                // This size fits — commit and draw.
                let boxRect = textBoxRect(
                    corner: corner,
                    width: width, height: height,
                    boxWidth: maxBoxWidth, boxHeight: boxHeight,
                    margin: margin
                )
                drawBoxBackground(boxRect)
                drawTextLines(
                    wrappedLines,
                    startingAt: NSPoint(x: boxRect.minX + padding,
                                       y: boxRect.maxY - padding - font.ascender),
                    lineHeight: lineHeight,
                    color: color,
                    font: font,
                    boldFont: boldFont
                )
                return
            }
            size -= 1
        }
        // If nothing fits, draw at minimum size anyway (may clip at the edge).
        let font = makeFont(name: fontName, size: Self.minFontSize)
        let boldFont = makeBoldFont(name: fontName, size: Self.minFontSize)
        let lineHeight = font.ascender - font.descender + font.leading + 2
        var wrappedLines: [AnnotationLine] = []
        for line in lines {
            let measureFont = line.isBold ? boldFont : font
            wrappedLines.append(contentsOf: wrapText(line, maxWidth: maxTextWidth, font: measureFont))
        }
        let boxHeight = min(CGFloat(wrappedLines.count) * lineHeight + 2 * padding, availableHeight)
        let boxRect = textBoxRect(
            corner: corner,
            width: width, height: height,
            boxWidth: maxBoxWidth, boxHeight: boxHeight,
            margin: margin
        )
        drawBoxBackground(boxRect)
        drawTextLines(
            wrappedLines,
            startingAt: NSPoint(x: boxRect.minX + padding,
                                y: boxRect.maxY - padding - font.ascender),
            lineHeight: lineHeight,
            color: color,
            font: font,
            boldFont: boldFont
        )
    }

    /// Compute the box NSRect for a given corner, dimensions, and margin.
    private func textBoxRect(
        corner: AnnotationCorner,
        width: CGFloat, height: CGFloat,
        boxWidth: CGFloat, boxHeight: CGFloat,
        margin: CGFloat
    ) -> NSRect {
        switch corner {
        case .topLeft:
            return NSRect(x: margin, y: height - boxHeight - margin, width: boxWidth, height: boxHeight)
        case .topRight:
            return NSRect(x: width - boxWidth - margin, y: height - boxHeight - margin, width: boxWidth, height: boxHeight)
        case .bottomLeft:
            return NSRect(x: margin, y: margin, width: boxWidth, height: boxHeight)
        case .bottomRight:
            return NSRect(x: width - boxWidth - margin, y: margin, width: boxWidth, height: boxHeight)
        }
    }

    /// Resolve font name to NSFont.
    private func makeFont(name: String, size: Int) -> NSFont {
        if name == "System" {
            return NSFont.systemFont(ofSize: CGFloat(size))
        }
        return NSFont(name: name, size: CGFloat(size)) ?? NSFont.systemFont(ofSize: CGFloat(size))
    }
    
 /// Resolve font name to its bold variant NSFont.  
    private func makeBoldFont(name: String, size: Int) -> NSFont {
        if name == "System" {
            return NSFont.boldSystemFont(ofSize: CGFloat(size))
        }
        return NSFont(name: "\(name)-Bold", size: CGFloat(size))
            ?? NSFont(name: name, size: CGFloat(size))
            ?? NSFont.boldSystemFont(ofSize: CGFloat(size))
    }   

    /// Draw semi-transparent background box
    private func drawBoxBackground(_ rect: NSRect) {
        // Transparent background, no border
        NSColor.clear.setFill()
        NSBezierPath(rect: rect).fill()
    }
    
    /// Draw pre-wrapped text lines onto the current graphics context.
    private func drawTextLines(
        _ lines: [AnnotationLine],
        startingAt origin: NSPoint,
        lineHeight: CGFloat,
        color: NSColor,
        font: NSFont,
        boldFont: NSFont
    ) {
        var currentY = origin.y
        for line in lines {
            let activeFont = line.isBold ? boldFont : font
            let attributes: [NSAttributedString.Key: Any] = [
                .font: activeFont,
                .foregroundColor: color,
            ]
            NSAttributedString(string: line.text , attributes: attributes)
                .draw(at: NSPoint(x: origin.x, y: currentY))
            currentY -= lineHeight
        }
    }
    
    /// Wrap text to fit within maximum width
    private func wrapText(_ line: AnnotationLine, maxWidth: CGFloat, font: NSFont) -> [AnnotationLine] {
        let words = line.text.split(separator: " ", omittingEmptySubsequences: true)
        var result: [AnnotationLine] = []
        var currentLine = ""
        
        for word in words {
            let testLine = currentLine.isEmpty ? String(word) : "\(currentLine) \(word)"
            let size = textSize(testLine, font: font)
            
            if size.width > maxWidth && !currentLine.isEmpty {
                result.append(AnnotationLine(text: currentLine, isBold: line.isBold))
                currentLine = String(word)
            } else {
                currentLine = testLine
            }
        }
        
        if !currentLine.isEmpty {
            result.append(AnnotationLine(text: currentLine, isBold: line.isBold))
        }
        
        return result
    }
    
    /// Calculate text size for given font
    private func textSize(_ text: String, font: NSFont) -> NSSize {
        let attributes = [NSAttributedString.Key.font: font]
        return (text as NSString).size(withAttributes: attributes)
    }
}

