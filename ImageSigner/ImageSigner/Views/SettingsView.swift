import SwiftUI

struct SettingsView: View {
    @EnvironmentObject var appState: AppState
    
    var body: some View {
        Form {
            Section("Export Defaults") {
                Picker("Default Output Format", selection: $appState.settings.outputFormat) {
                    ForEach(ImageFormat.allCases, id: \.self) { format in
                        Text(format.rawValue).tag(format)
                    }
                }
                
                HStack {
                    Text("Default JPEG Quality")
                    Spacer()
                    Slider(value: Binding(
                        get: { Double(appState.settings.jpegQuality) },
                        set: { appState.settings.jpegQuality = Int($0) }
                    ), in: 10...100, step: 10)
                        .frame(maxWidth: 150)
                    Text("\(appState.settings.jpegQuality)%")
                        .frame(width: 40)
                }
            }
            
            Section("UI") {
                HStack {
                    Text("Default Font Color")
                    Spacer()
                    let fontColor = Binding(
                        get: { appState.settings.getFontColor().swiftUIColor },
                        set: { appState.settings.setFontColor($0.nsColor) }
                    )
                    ColorPicker("", selection: fontColor)
                }
                
                HStack {
                    Text("Default Textbox Width")
                    Spacer()
                    Slider(value: Binding(
                        get: { Double(appState.settings.textboxWidthPercent) },
                        set: { appState.settings.textboxWidthPercent = Int($0) }
                    ), in: 1...100, step: 1)
                        .frame(maxWidth: 150)
                    Text("\(appState.settings.textboxWidthPercent)%")
                        .frame(width: 40)
                }
            }
        }
        .padding()
    }
}

#Preview {
    SettingsView()
        .environmentObject(AppState())
}
