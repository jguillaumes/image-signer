import Foundation
import AppKit
import CFitsBridge

/// Reads FITS images and headers through the CFITSIO helpers in `CFitsBridge`.
/// Mirrors the Go implementation: first non-empty 2D/3-plane image HDU, linear
/// stretch to 8 bits, and FITS bottom-up row order flipped to top-down.
enum FitsReader {
    private static let errorBufferSize = 256

    /// Returns true when the file starts with the FITS "SIMPLE  =" signature.
    static func isFITS(at url: URL) -> Bool {
        guard let handle = try? FileHandle(forReadingFrom: url) else { return false }
        defer { try? handle.close() }
        guard let head = try? handle.read(upToCount: 9) else { return false }
        return head == Data("SIMPLE  =".utf8)
    }

    // MARK: - Pixels

    static func readImage(at url: URL) throws -> NSImage {
        let (width, height, depth, topDown, pixels) = try readPixels(at: url)
        return try displayImage(
            width: width, height: height, depth: depth, pixels: pixels,
            topDown: topDown)
    }

    private static func readPixels(at url: URL) throws -> (Int, Int, Int, Bool, [Float]) {
        var message = [CChar](repeating: 0, count: errorBufferSize)
        var hdu: Int32 = 0
        var width = 0, height = 0, depth = 0
        var topDown: Int32 = 0

        let infoStatus = url.path.withCString {
            image_signer_info($0, &hdu, &width, &height, &depth, &topDown, &message, message.count)
        }
        guard infoStatus == 0 else {
            throw ImageSignerError.loadFailed("inspect FITS image: \(String(cString: message))")
        }
        guard width > 0, height > 0, depth > 0,
              width <= Int.max / height, width * height <= Int.max / depth else {
            throw ImageSignerError.loadFailed("FITS image dimensions are too large")
        }

        let count = width * height * depth
        var pixels = [Float](repeating: 0, count: count)
        let readStatus = url.path.withCString {
            image_signer_read($0, hdu, Int64(count), &pixels, &message, message.count)
        }
        guard readStatus == 0 else {
            throw ImageSignerError.loadFailed("read FITS image: \(String(cString: message))")
        }
        return (width, height, depth, topDown != 0, pixels)
    }

    /// Converts FITS pixels to an RGB image with a linear stretch.
    /// FITS row 0 is at the bottom, so rows are inverted (`fitsY = height - 1 - y`) unless the
    /// file declares ROWORDER = 'TOP-DOWN', in which case row 0 is already the top.
    static func displayImage(
        width: Int, height: Int, depth: Int, pixels: [Float], topDown: Bool = false
    ) throws -> NSImage {
        guard depth == 1 || depth == 3, pixels.count == width * height * depth else {
            throw ImageSignerError.loadFailed(
                "FITS data cannot be rendered (dimensions \(width)x\(height), depth \(depth))")
        }

        var minimum = Float.infinity
        var maximum = -Float.infinity
        for value in pixels where value.isFinite {
            minimum = min(minimum, value)
            maximum = max(maximum, value)
        }
        guard minimum.isFinite, maximum > minimum else {
            throw ImageSignerError.loadFailed("FITS image has no finite pixel range for rendering")
        }

        let plane = width * height
        let scale = 255 / (maximum - minimum)
        var rgba = [UInt8](repeating: 255, count: plane * 4)
        for y in 0..<height {
            let fitsY = topDown ? y : height - 1 - y
            for x in 0..<width {
                let out = (y * width + x) * 4
                for channel in 0..<3 {
                    let source = (depth == 3 ? channel : 0) * plane + fitsY * width + x
                    let value = pixels[source]
                    rgba[out + channel] = value.isFinite
                        ? UInt8(((value - minimum) * scale).rounded())
                        : 0
                }
            }
        }

        guard let provider = CGDataProvider(data: Data(rgba) as CFData),
              let cgImage = CGImage(
                width: width,
                height: height,
                bitsPerComponent: 8,
                bitsPerPixel: 32,
                bytesPerRow: width * 4,
                space: CGColorSpaceCreateDeviceRGB(),
                bitmapInfo: CGBitmapInfo(rawValue: CGImageAlphaInfo.noneSkipLast.rawValue),
                provider: provider,
                decode: nil,
                shouldInterpolate: false,
                intent: .defaultIntent
              ) else {
            throw ImageSignerError.loadFailed("could not create image from FITS data")
        }
        return NSImage(cgImage: cgImage, size: NSSize(width: width, height: height))
    }

    // MARK: - Metadata

    static func readMetadata(at url: URL) throws -> ImageMetadata {
        let size = errorBufferSize
        func makeBuffer() -> UnsafeMutablePointer<CChar> {
            let buffer = UnsafeMutablePointer<CChar>.allocate(capacity: size)
            buffer.initialize(repeating: 0, count: size)
            return buffer
        }
        let dateTime = makeBuffer(), location = makeBuffer(), instrument = makeBuffer()
        let exposure = makeBuffer(), author = makeBuffer(), copyright = makeBuffer()
        let message = makeBuffer()
        defer {
            [dateTime, location, instrument, exposure, author, copyright, message]
                .forEach { $0.deallocate() }
        }

        var expTime = 0.0, nStack = 0.0, latitude = 0.0, longitude = 0.0
        var hasExpTime: Int32 = 0, hasNStack: Int32 = 0
        var hasLatitude: Int32 = 0, hasLongitude: Int32 = 0

        let status = url.path.withCString {
            image_signer_read_metadata_full(
                $0,
                dateTime, size, location, size, instrument, size,
                exposure, size, author, size, copyright, size,
                &expTime, &hasExpTime, &nStack, &hasNStack,
                &latitude, &hasLatitude, &longitude, &hasLongitude,
                message, size)
        }
        guard status == 0 else {
            throw ImageSignerError.loadFailed("read FITS metadata: \(String(cString: message))")
        }

        func text(_ buffer: UnsafeMutablePointer<CChar>) -> String {
            String(cString: buffer).trimmingCharacters(in: .whitespacesAndNewlines)
        }

        var metadata = ImageMetadata()
        metadata.dateTime = displayDateTime(text(dateTime))
        metadata.location = text(location)
        metadata.instrument = text(instrument)
        metadata.exposure = text(exposure)
        metadata.author = text(author)
        metadata.copyright = text(copyright)
        return metadata
    }

    /// Converts an ISO 8601 FITS date to the system's short date/time format.
    /// Unparseable values are returned unchanged. FITS dates are UTC, so no zone shift is applied.
    static func displayDateTime(_ iso: String) -> String {
        guard !iso.isEmpty else { return iso }
        let withoutFraction = iso.split(separator: ".", maxSplits: 1).first.map(String.init) ?? iso

        let parser = DateFormatter()
        parser.locale = Locale(identifier: "en_US_POSIX")
        parser.timeZone = TimeZone(identifier: "UTC")

        let output = DateFormatter()
        output.locale = .current
        output.timeZone = TimeZone(identifier: "UTC")
        output.dateStyle = .short

        for (format, hasTime) in [("yyyy-MM-dd'T'HH:mm:ss", true), ("yyyy-MM-dd", false)] {
            parser.dateFormat = format
            if let date = parser.date(from: withoutFraction) {
                output.timeStyle = hasTime ? .short : .none
                return output.string(from: date)
            }
        }
        return iso
    }
}
