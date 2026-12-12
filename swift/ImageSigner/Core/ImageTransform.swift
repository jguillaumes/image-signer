import AppKit
import CoreGraphics

/// A combination of flips and 90° rotations, applied to an image regardless of its file type.
///
/// Internally the transform is "mirror horizontally (optional), then rotate `quarterTurns`
/// clockwise". Each editing operation acts on the image as currently displayed.
struct ImageTransform: Equatable {
    private(set) var isMirrored = false
    private(set) var quarterTurns = 0
    
    var isIdentity: Bool { !isMirrored && quarterTurns == 0 }
    
    func rotatedRight() -> ImageTransform {
        ImageTransform(isMirrored: isMirrored, quarterTurns: (quarterTurns + 1) % 4)
    }
    
    func rotatedLeft() -> ImageTransform {
        ImageTransform(isMirrored: isMirrored, quarterTurns: (quarterTurns + 3) % 4)
    }
    
    /// Mirrors left/right. A mirror after a rotation reverses the rotation: H∘R^k = R^-k∘H.
    func flippedHorizontally() -> ImageTransform {
        ImageTransform(isMirrored: !isMirrored, quarterTurns: (4 - quarterTurns) % 4)
    }
    
    /// Mirrors top/bottom, which is a horizontal mirror followed by a 180° turn.
    func flippedVertically() -> ImageTransform {
        ImageTransform(isMirrored: !isMirrored, quarterTurns: (6 - quarterTurns) % 4)
    }
    
    /// Returns the transformed image, or the same image when the transform is the identity.
    /// Works on the image's pixels so that no resolution is lost.
    func apply(to image: NSImage) -> NSImage {
        guard !isIdentity,
              let source = image.cgImage(forProposedRect: nil, context: nil, hints: nil) else {
            return image
        }
        
        let width = source.width
        let height = source.height
        let swapsAxes = quarterTurns % 2 == 1
        let outWidth = swapsAxes ? height : width
        let outHeight = swapsAxes ? width : height
        
        let colorSpace = source.colorSpace.flatMap { $0.supportsOutput ? $0 : nil } ?? CGColorSpaceCreateDeviceRGB()
        guard let context = CGContext(
            data: nil,
            width: outWidth,
            height: outHeight,
            bitsPerComponent: 8,
            bytesPerRow: 0,
            space: colorSpace,
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
        ) ?? CGContext(
            data: nil,
            width: outWidth,
            height: outHeight,
            bitsPerComponent: 8,
            bytesPerRow: 0,
            space: CGColorSpaceCreateDeviceRGB(),
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
        ) else {
            return image
        }
        
        // CoreGraphics' origin is bottom-left; a clockwise quarter turn maps (x, y) to (y, w - x).
        var matrix = CGAffineTransform.identity
        var currentWidth = CGFloat(width)
        var currentHeight = CGFloat(height)
        if isMirrored {
            matrix = matrix.concatenating(CGAffineTransform(a: -1, b: 0, c: 0, d: 1, tx: currentWidth, ty: 0))
        }
        for _ in 0..<quarterTurns {
            matrix = matrix.concatenating(CGAffineTransform(a: 0, b: -1, c: 1, d: 0, tx: 0, ty: currentWidth))
            swap(&currentWidth, &currentHeight)
        }
        
        context.interpolationQuality = .none
        context.concatenate(matrix)
        context.draw(source, in: CGRect(x: 0, y: 0, width: width, height: height))
        
        guard let output = context.makeImage() else { return image }
        let size = swapsAxes
            ? NSSize(width: image.size.height, height: image.size.width)
            : image.size
        return NSImage(cgImage: output, size: size)
    }
}
