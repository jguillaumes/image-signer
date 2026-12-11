import XCTest
@testable import ImageSigner
import Foundation

final class MetadataExtractorTests: XCTestCase {
    
    var extractor: MetadataExtractor!
    
    override func setUp() {
        super.setUp()
        extractor = MetadataExtractor()
    }
    
    // MARK: - FITS Metadata Tests
    
    func testExtractFITSValue_simpleString() {
        let record = "TELESCOP= 'Hubble Space Telescope' / Observatory name"
        let value = extractor.extractFITSValue(from: record)
        XCTAssertEqual(value, "Hubble Space Telescope")
    }
    
    func testExtractFITSValue_numeric() {
        let record = "EXPTIME =                 300.0 / Exposure time in seconds"
        let value = extractor.extractFITSValue(from: record)
        XCTAssertEqual(value, "300.0")
    }
    
    func testExtractFITSValue_noComment() {
        let record = "INSTRUME= 'WFPC2'"
        let value = extractor.extractFITSValue(from: record)
        XCTAssertEqual(value, "WFPC2")
    }
    
    func testExtractFITSValue_emptyValue() {
        let record = "COMMENT                                     "
        let value = extractor.extractFITSValue(from: record)
        XCTAssertNil(value)
    }
    
    // MARK: - Exposure Time Formatting
    
    func testFormatExposureTime_microseconds() {
        let formatted = extractor.formatExposureTime(0.0001)
        XCTAssert(formatted.contains("µs"), "Should format as microseconds")
    }
    
    func testFormatExposureTime_fraction() {
        let formatted = extractor.formatExposureTime(0.1)
        XCTAssert(formatted.contains("1/"), "Should format as fraction")
    }
    
    func testFormatExposureTime_seconds() {
        let formatted = extractor.formatExposureTime(2.5)
        XCTAssert(formatted.contains("s"), "Should format as seconds")
    }
}
