import XCTest
@testable import ImageSigner
import AppKit

final class FitsReaderTests: XCTestCase {

    private func card(_ keyword: String, _ value: String) -> String {
        let text = keyword.padding(toLength: 8, withPad: " ", startingAt: 0) + "= " + value
        return text.padding(toLength: 80, withPad: " ", startingAt: 0)
    }

    private func number(_ value: String) -> String {
        String(repeating: " ", count: max(0, 20 - value.count)) + value
    }

    /// Writes a 3x2 16-bit FITS file: FITS row 0 (bottom) is all 0, row 1 (top) is all 100.
    private func makeFITS(extraCards: [String] = []) throws -> URL {
        var cards = [
            card("SIMPLE", number("T")),
            card("BITPIX", number("16")),
            card("NAXIS", number("2")),
            card("NAXIS1", number("3")),
            card("NAXIS2", number("2")),
        ] + extraCards
        cards.append("END".padding(toLength: 80, withPad: " ", startingAt: 0))

        var header = Data(cards.joined().utf8)
        header.append(Data(repeating: 0x20, count: (2880 - header.count % 2880) % 2880))

        var data = Data()
        for value in [Int16(0), 0, 0, 100, 100, 100] {
            data.append(contentsOf: withUnsafeBytes(of: value.bigEndian) { Array($0) })
        }
        data.append(Data(repeating: 0, count: 2880 - data.count))

        let url = FileManager.default.temporaryDirectory
            .appendingPathComponent("test-\(UUID().uuidString).fits")
        try (header + data).write(to: url)
        addTeardownBlock { try? FileManager.default.removeItem(at: url) }
        return url
    }

    func testIsFITSDetectsSignature() throws {
        let url = try makeFITS()
        XCTAssertTrue(FitsReader.isFITS(at: url))

        let other = FileManager.default.temporaryDirectory
            .appendingPathComponent("test-\(UUID().uuidString).bin")
        try Data("not a fits file".utf8).write(to: other)
        addTeardownBlock { try? FileManager.default.removeItem(at: other) }
        XCTAssertFalse(FitsReader.isFITS(at: other))
    }

    func testReadImageFlipsRowsAndStretches() throws {
        let image = try FitsReader.readImage(at: try makeFITS())
        XCTAssertEqual(image.size, NSSize(width: 3, height: 2))

        let cgImage = try XCTUnwrap(image.cgImage(forProposedRect: nil, context: nil, hints: nil))
        let bitmap = NSBitmapImageRep(cgImage: cgImage)
        // FITS row 1 (value 100) is the top display row; row 0 (value 0) is the bottom.
        XCTAssertEqual(bitmap.colorAt(x: 0, y: 0)?.redComponent ?? 0, 1.0, accuracy: 0.01)
        XCTAssertEqual(bitmap.colorAt(x: 0, y: 1)?.redComponent ?? 1, 0.0, accuracy: 0.01)
    }

    func testReadImageHonorsTopDownRowOrder() throws {
        let image = try FitsReader.readImage(at: try makeFITS(extraCards: [card("ROWORDER", "'TOP-DOWN'")]))
        let cgImage = try XCTUnwrap(image.cgImage(forProposedRect: nil, context: nil, hints: nil))
        let bitmap = NSBitmapImageRep(cgImage: cgImage)
        // Stored row 0 (value 0) is already the top display row, so no inversion.
        XCTAssertEqual(bitmap.colorAt(x: 0, y: 0)?.redComponent ?? 1, 0.0, accuracy: 0.01)
        XCTAssertEqual(bitmap.colorAt(x: 0, y: 1)?.redComponent ?? 0, 1.0, accuracy: 0.01)
    }

    func testReadMetadataUsesGoFallbacksAndExposureFormat() throws {
        let url = try makeFITS(extraCards: [
            card("DATE-OBS", "'2024-03-05T21:30:15'"),
            card("EXPTIME", number("30.0")),
            card("NSTACK", number("10")),
            card("TELESCOP", "'Seestar S50'"),
            card("OBSERVER", "'Jane Doe'"),
            card("SITELAT", number("41.5")),
            card("SITELONG", number("2.1")),
        ])
        let metadata = try FitsReader.readMetadata(at: url)

        XCTAssertEqual(metadata.exposure, "10 subs of 30 seconds")
        XCTAssertEqual(metadata.instrument, "Seestar S50")
        XCTAssertEqual(metadata.author, "Jane Doe")
        XCTAssertEqual(metadata.location, "41.5 deg lat, 2.1 deg lon")
        XCTAssertEqual(metadata.dateTime, FitsReader.displayDateTime("2024-03-05T21:30:15"))
        XCTAssertNotEqual(metadata.dateTime, "2024-03-05T21:30:15")
    }

    func testDisplayDateTimeKeepsUnparseableValues() {
        XCTAssertEqual(FitsReader.displayDateTime("sometime last night"), "sometime last night")
        XCTAssertEqual(FitsReader.displayDateTime(""), "")
    }
}
