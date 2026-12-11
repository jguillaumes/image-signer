import XCTest
@testable import ImageSigner
import AppKit

final class ImageTransformTests: XCTestCase {

    private let source: [[UInt8]] = [[10, 20, 30], [40, 50, 60]]

    private func makeImage(_ rows: [[UInt8]]) -> NSImage {
        let height = rows.count, width = rows[0].count
        var bytes = [UInt8]()
        for row in rows { for value in row { bytes += [value, value, value, 255] } }
        let provider = CGDataProvider(data: Data(bytes) as CFData)!
        let cgImage = CGImage(
            width: width, height: height, bitsPerComponent: 8, bitsPerPixel: 32,
            bytesPerRow: width * 4, space: CGColorSpaceCreateDeviceRGB(),
            bitmapInfo: CGBitmapInfo(rawValue: CGImageAlphaInfo.noneSkipLast.rawValue),
            provider: provider, decode: nil, shouldInterpolate: false, intent: .defaultIntent)!
        return NSImage(cgImage: cgImage, size: NSSize(width: width, height: height))
    }

    private func rows(of image: NSImage) -> [[UInt8]] {
        let cgImage = image.cgImage(forProposedRect: nil, context: nil, hints: nil)!
        let rep = NSBitmapImageRep(cgImage: cgImage)
        let data = rep.bitmapData!
        let stride = rep.bitsPerPixel / 8
        return (0..<rep.pixelsHigh).map { y in
            (0..<rep.pixelsWide).map { x in data[y * rep.bytesPerRow + x * stride] }
        }
    }

    func testFlipHorizontally() {
        let result = ImageTransform().flippedHorizontally().apply(to: makeImage(source))
        XCTAssertEqual(rows(of: result), [[30, 20, 10], [60, 50, 40]])
    }

    func testFlipVertically() {
        let result = ImageTransform().flippedVertically().apply(to: makeImage(source))
        XCTAssertEqual(rows(of: result), [[40, 50, 60], [10, 20, 30]])
    }

    func testRotateRightIsClockwise() {
        let result = ImageTransform().rotatedRight().apply(to: makeImage(source))
        XCTAssertEqual(rows(of: result), [[40, 10], [50, 20], [60, 30]])
        XCTAssertEqual(result.size, NSSize(width: 2, height: 3))
    }

    func testRotateLeftIsCounterClockwise() {
        let result = ImageTransform().rotatedLeft().apply(to: makeImage(source))
        XCTAssertEqual(rows(of: result), [[30, 60], [20, 50], [10, 40]])
        XCTAssertEqual(result.size, NSSize(width: 2, height: 3))
    }

    func testIdentityReturnsSameImage() {
        let image = makeImage(source)
        XCTAssertTrue(ImageTransform().apply(to: image) === image)
        XCTAssertTrue(ImageTransform().rotatedRight().rotatedLeft().isIdentity)
        XCTAssertTrue(ImageTransform().flippedHorizontally().flippedHorizontally().isIdentity)
    }

    /// Every orientation followed by every operation must equal applying that operation to the
    /// already-transformed image, i.e. the accumulated transform tracks what the user sees.
    func testAccumulatedTransformMatchesSequentialOperations() {
        let operations: [(String, (ImageTransform) -> ImageTransform)] = [
            ("flipH", { $0.flippedHorizontally() }), ("flipV", { $0.flippedVertically() }),
            ("rotL", { $0.rotatedLeft() }), ("rotR", { $0.rotatedRight() }),
        ]
        var states = [ImageTransform()]
        var index = 0
        while index < states.count {
            for (_, operation) in operations {
                let next = operation(states[index])
                if !states.contains(next) { states.append(next) }
            }
            index += 1
        }
        XCTAssertEqual(states.count, 8)

        let original = makeImage(source)
        for state in states {
            let shown = state.apply(to: original)
            for (name, operation) in operations {
                let accumulated = rows(of: operation(state).apply(to: original))
                let sequential = rows(of: operation(ImageTransform()).apply(to: shown))
                XCTAssertEqual(accumulated, sequential, "\(state) then \(name)")
            }
        }
    }
}
