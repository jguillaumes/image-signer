import XCTest
@testable import ImageSigner

final class ModelsTests: XCTestCase {

    func testMergingOnlyReplacesFieldsTheImageProvides() {
        var current = ImageMetadata()
        current.title = "My title"
        current.processing = "Stacked in Siril"
        current.author = "Old author"

        var extracted = ImageMetadata()
        extracted.author = "Jane Doe"
        extracted.instrument = "Seestar S50"

        let merged = current.merging(extracted: extracted)
        XCTAssertEqual(merged.title, "My title")
        XCTAssertEqual(merged.processing, "Stacked in Siril")
        XCTAssertEqual(merged.author, "Jane Doe")
        XCTAssertEqual(merged.instrument, "Seestar S50")
    }
}
