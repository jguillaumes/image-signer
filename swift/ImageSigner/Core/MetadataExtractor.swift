import Foundation
import AppKit
import ImageIO

/// Extracts metadata from images in various formats.
/// Supports EXIF from JPEG/PNG and basic FITS headers.
actor MetadataExtractor {
    
    /// Extract metadata based on image format
    func extractMetadata(
        from url: URL,
        format: ImageFormat,
        nsImage: NSImage
    ) async throws -> ImageMetadata {
        switch format {
        case .jpeg, .png:
            return try await extractEXIFMetadata(from: url)
        case .tiff:
            return try await extractTIFFMetadata(from: url)
        }
    }
    
    // MARK: - EXIF Extraction (JPEG/PNG)
    
    private func extractEXIFMetadata(from url: URL) async throws -> ImageMetadata {
        guard let imageSource = CGImageSourceCreateWithURL(url as CFURL, nil) else {
            return ImageMetadata()
        }
        
        // Get EXIF metadata dictionary
        guard let exifDict = CGImageSourceCopyPropertiesAtIndex(imageSource, 0, nil) as? [String: Any] else {
            return ImageMetadata()
        }
        
        var metadata = ImageMetadata()
        
        // Extract common EXIF tags
        if let exif = exifDict[kCGImagePropertyExifDictionary as String] as? [String: Any] {
            // DateTime
            if let dateTime = exif[kCGImagePropertyExifDateTimeOriginal as String] as? String {
                metadata.dateTime = dateTime
            } else if let dateTime = exif[kCGImagePropertyExifDateTimeDigitized as String] as? String {
                metadata.dateTime = dateTime
            }
            
            // Exposure time
            if let exposureTime = exif[kCGImagePropertyExifExposureTime as String] as? NSNumber {
                metadata.exposure = formatExposureTime(exposureTime.doubleValue)
            }
            
            // Temperature (from maker notes if available)
            // This is format-specific and may not be in standard EXIF
        }
        
        // Extract TIFF tags (common metadata)
        if let tiff = exifDict[kCGImagePropertyTIFFDictionary as String] as? [String: Any] {
            // DateTime
            if let dateTime = tiff[kCGImagePropertyTIFFDateTime as String] as? String {
                if metadata.dateTime.isEmpty {
                    metadata.dateTime = dateTime
                }
            }
            
            // Equipment info
            if let make = tiff[kCGImagePropertyTIFFMake as String] as? String {
                metadata.instrument = make
            }
        }
        
        return metadata
    }
    
    // MARK: - TIFF Extraction (Basic)
    
    private func extractTIFFMetadata(from url: URL) async throws -> ImageMetadata {
        guard let imageSource = CGImageSourceCreateWithURL(url as CFURL, nil) else {
            return ImageMetadata()
        }
        
        guard let tiffDict = CGImageSourceCopyPropertiesAtIndex(imageSource, 0, nil) as? [String: Any],
              let tiff = tiffDict[kCGImagePropertyTIFFDictionary as String] as? [String: Any] else {
            return ImageMetadata()
        }
        
        var metadata = ImageMetadata()
        
        // DateTime
        if let dateTime = tiff[kCGImagePropertyTIFFDateTime as String] as? String {
            metadata.dateTime = dateTime
        }
        
        // Equipment
        if let make = tiff[kCGImagePropertyTIFFMake as String] as? String {
            metadata.instrument = make
        }
        
        return metadata
    }
    
    // MARK: - FITS Extraction (Basic Pure Swift)
    
    /// Parse basic FITS headers from raw FITS file
    /// FITS files are block-aligned to 2880 bytes with 80-character header records
    func extractFITSMetadata(from url: URL) async throws -> ImageMetadata {
        let data = try Data(contentsOf: url)
        guard data.count >= 2880 else {
            return ImageMetadata()
        }
        
        // Check FITS magic bytes: "SIMPLE  ="
        let header = String(data: data.subdata(in: 0..<9), encoding: .ascii) ?? ""
        guard header.starts(with: "SIMPLE") else {
            return ImageMetadata()
        }
        
        var metadata = ImageMetadata()
        var headerRecords: [String] = []
        
        // Parse 80-character header records
        var offset = 0
        while offset < data.count && offset < 2880 {
            if offset + 80 > data.count { break }
            
            let recordData = data.subdata(in: offset..<(offset + 80))
            if let record = String(data: recordData, encoding: .ascii) {
                headerRecords.append(record)
            }
            offset += 80
        }
        
        // Extract common FITS keywords
        for record in headerRecords {
            if record.starts(with: "END") {
                break
            }
            
            if record.starts(with: "DATE-OBS") {
                if let value = extractFITSValue(from: record) {
                    metadata.dateTime = value
                }
            } else if record.starts(with: "TELESCOP") {
                if let value = extractFITSValue(from: record) {
                    metadata.instrument = value
                }
            } else if record.starts(with: "INSTRUME") {
                if let value = extractFITSValue(from: record) {
                    if metadata.instrument.isEmpty {
                        metadata.instrument = value
                    }
                }
            } else if record.starts(with: "OBSERVER") {
                if let value = extractFITSValue(from: record) {
                    if metadata.author.isEmpty {
                        metadata.author = value
                    }
                }
            } else if record.starts(with: "EXPTIME") {
                if let value = extractFITSValue(from: record) {
                    metadata.exposure = "\(value) seconds"
                }
            } else if record.starts(with: "COMMENT") {
                if let value = extractFITSValue(from: record) {
                    if metadata.processing.isEmpty {
                        metadata.processing = value
                    }
                }
            }
        }
        
        return metadata
    }
    
    // MARK: - Private Helpers
    
    /// Extract value from FITS keyword record (format: "KEYWORD = value / comment")
    nonisolated func extractFITSValue(from record: String) -> String? {
        guard let eqIndex = record.firstIndex(of: "=") else {
            return nil
        }
        
        let afterEq = String(record[record.index(after: eqIndex)...]).trimmingCharacters(in: .whitespaces)
        
        // Find comment separator
        let commentIndex = afterEq.firstIndex(of: "/") ?? afterEq.endIndex
        var value = String(afterEq[..<commentIndex]).trimmingCharacters(in: .whitespaces)
        
        // Remove quotes if present
        if value.starts(with: "'") && value.hasSuffix("'") {
            value = String(value.dropFirst().dropLast()).trimmingCharacters(in: .whitespaces)
        }
        
        return value.isEmpty ? nil : value
    }
    
    /// Format exposure time as a readable string
    nonisolated func formatExposureTime(_ seconds: Double) -> String {
        if seconds < 0.001 {
            return String(format: "%.0f µs", seconds * 1_000_000)
        } else if seconds < 1.0 {
            return String(format: "1/%.0f", 1.0 / seconds)
        } else {
            return String(format: "%.2f s", seconds)
        }
    }
}
