import AppKit
import SwiftUI

extension NSColor {
    /// Create NSColor from hex string (e.g., "#FFFFFF" or "#FFFFFFFF")
    convenience init?(hex: String) {
        let cleanHex = hex.trimmingCharacters(in: CharacterSet(charactersIn: "#"))
        guard cleanHex.count == 6 || cleanHex.count == 8 else { return nil }
        
        var rgb: UInt64 = 0
        guard Scanner(string: cleanHex).scanHexInt64(&rgb) else { return nil }
        
        if cleanHex.count == 6 {
            let red = CGFloat((rgb >> 16) & 0xFF) / 255.0
            let green = CGFloat((rgb >> 8) & 0xFF) / 255.0
            let blue = CGFloat(rgb & 0xFF) / 255.0
            self.init(red: red, green: green, blue: blue, alpha: 1.0)
        } else {
            let red = CGFloat((rgb >> 24) & 0xFF) / 255.0
            let green = CGFloat((rgb >> 16) & 0xFF) / 255.0
            let blue = CGFloat((rgb >> 8) & 0xFF) / 255.0
            let alpha = CGFloat(rgb & 0xFF) / 255.0
            self.init(red: red, green: green, blue: blue, alpha: alpha)
        }
    }
    
    /// Convert NSColor to hex string
    var hexString: String {
        guard let rgbColor = self.usingColorSpace(.sRGB) else {
            return "#FFFFFF"
        }
        
        let red = Int(rgbColor.redComponent * 255)
        let green = Int(rgbColor.greenComponent * 255)
        let blue = Int(rgbColor.blueComponent * 255)
        let alpha = Int(rgbColor.alphaComponent * 255)
        
        return String(format: "#%02X%02X%02X%02X", red, green, blue, alpha)
    }
    
    /// Convert to SwiftUI Color
    var swiftUIColor: Color {
        Color(self)
    }
}

extension Color {
    /// Convert SwiftUI Color to NSColor
    var nsColor: NSColor {
        NSColor(self)
    }
}
