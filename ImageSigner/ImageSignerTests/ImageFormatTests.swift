import XCTest
@testable import ImageSigner

final class ImageFormatDetectorTests: XCTestCase {
    
    func testDetectJPEGByMagicBytes() throws {
        // JPEG magic bytes: FF D8 FF
        let jpegData = Data([0xFF, 0xD8, 0xFF, 0xE0])
        let format = ImageFormatDetector.verifyFormatByMagicBytes(data: jpegData)
        XCTAssertEqual(format, .jpeg)
    }
    
    func testDetectPNGByMagicBytes() throws {
        // PNG magic bytes: 89 50 4E 47
        let pngData = Data([0x89, 0x50, 0x4E, 0x47])
        let format = ImageFormatDetector.verifyFormatByMagicBytes(data: pngData)
        XCTAssertEqual(format, .png)
    }
    
    func testDetectTIFFLittleEndianByMagicBytes() throws {
        // TIFF LE magic bytes: 49 49 2A 00
        let tiffData = Data([0x49, 0x49, 0x2A, 0x00])
        let format = ImageFormatDetector.verifyFormatByMagicBytes(data: tiffData)
        XCTAssertEqual(format, .tiff)
    }
    
    func testDetectTIFFBigEndianByMagicBytes() throws {
        // TIFF BE magic bytes: 4D 4D 00 2A
        let tiffData = Data([0x4D, 0x4D, 0x00, 0x2A])
        let format = ImageFormatDetector.verifyFormatByMagicBytes(data: tiffData)
        XCTAssertEqual(format, .tiff)
    }
    
    func testInvalidMagicBytesReturnsNil() throws {
        let invalidData = Data([0x00, 0x00, 0x00, 0x00])
        let format = ImageFormatDetector.verifyFormatByMagicBytes(data: invalidData)
        XCTAssertNil(format)
    }
    
    func testInsufficientDataReturnsNil() throws {
        let shortData = Data([0xFF, 0xD8])
        let format = ImageFormatDetector.verifyFormatByMagicBytes(data: shortData)
        XCTAssertNil(format)
    }
}

final class ImageFormatTests: XCTestCase {
    
    func testImageFormatFileExtensions() {
        XCTAssertEqual(ImageFormat.jpeg.fileExtension, "jpeg")
        XCTAssertEqual(ImageFormat.png.fileExtension, "png")
        XCTAssertEqual(ImageFormat.tiff.fileExtension, "tiff")
    }
    
    func testImageFormatCaseIterable() {
        let formats = ImageFormat.allCases
        XCTAssertEqual(formats.count, 3)
        XCTAssert(formats.contains(.jpeg))
        XCTAssert(formats.contains(.png))
        XCTAssert(formats.contains(.tiff))
    }
}
