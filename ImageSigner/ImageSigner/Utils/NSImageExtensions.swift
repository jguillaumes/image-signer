import AppKit

extension NSImage {
    
    /// Get the size as CGSize (more convenient than the Size property)
    var cgSize: CGSize {
        self.size
    }
    
    /// Convert to CGImage for pixel-level operations
    var cgImage: CGImage? {
        self.cgImage(forProposedRect: nil, context: nil, hints: nil)
    }
    
    /// Get bitmap representation for pixel manipulation
    var bitmapRepresentation: NSBitmapImageRep? {
        guard let cgImage = self.cgImage else { return nil }
        return NSBitmapImageRep(cgImage: cgImage)
    }
    
    /// Create a new NSImage with specified size and draw closure
    static func create(size: CGSize, draw: (NSImage) -> Void) -> NSImage {
        let image = NSImage(size: size)
        image.lockFocus()
        draw(image)
        image.unlockFocus()
        return image
    }
}
