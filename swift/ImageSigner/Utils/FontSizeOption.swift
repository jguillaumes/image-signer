/// Named font size presets, matching the Go version's five-step scale.
/// The `points` value is passed to the renderer as the *maximum* font size;
/// the renderer auto-shrinks down to `minFontSize` if the text box does not fit.
struct FontSizeOption {
    let label: String
    let points: Int

    static let all: [FontSizeOption] = [
        FontSizeOption(label: "Small",       points: 18),
        FontSizeOption(label: "Medium",      points: 22),
        FontSizeOption(label: "Large",       points: 26),
        FontSizeOption(label: "Extra Large", points: 30),
        FontSizeOption(label: "Huge",        points: 34),
    ]

    /// Returns the label for a stored point value, falling back to "Medium".
    static func label(for points: Int) -> String {
        all.first { $0.points == points }?.label ?? "Medium"
    }
}
