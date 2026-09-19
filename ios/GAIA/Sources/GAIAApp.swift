import SwiftUI

@main
struct GAIAApp: App {
  @StateObject private var appState = AppState()

  var body: some Scene {
    WindowGroup {
      RootView()
        .environmentObject(appState)
        .tint(GAIATheme.indigo)
    }
  }
}
