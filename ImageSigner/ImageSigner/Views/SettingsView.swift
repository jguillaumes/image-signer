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
                
                Slider(value: Double($appState.settings.jpegQuality), in: 10...100, step: 10)
                Text("Default JPEG Quality: \(appState.settings.jpegQuality)%")
                    .font(.caption)
                    .foregroundColor(.secondary)
            }
            
            Section("UI") {
                HStack {
                    Text("Default Font Color")
                    Spacer()
                    ColorPicker("", selection: $appState.settings.fontColor)
                }
                
                Slider(value: Double($appState.settings.textboxWidthPercent), in: 1...100, step: 1)
                Text("Default Textbox Width: \(appState.settings.textboxWidthPercent)%")
                    .font(.caption)
                    .foregroundColor(.secondary)
            }
        }
        .padding()
    }
}

#Preview {
    SettingsView()
        .environmentObject(AppState())
}
