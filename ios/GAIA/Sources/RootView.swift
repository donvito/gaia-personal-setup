import SwiftUI

struct RootView: View {
  @State private var selection = 0

  var body: some View {
    TabView(selection: $selection) {
      HomeView()
        .tabItem {
          Label("Home", systemImage: selection == 0 ? "sparkles" : "sparkle")
        }
        .tag(0)

      WorkView()
        .tabItem {
          Label(
            "Work", systemImage: selection == 1 ? "square.stack.3d.up.fill" : "square.stack.3d.up")
        }
        .tag(1)

      LibraryView()
        .tabItem {
          Label("Library", systemImage: selection == 2 ? "folder.fill" : "folder")
        }
        .tag(2)

      ProfileView()
        .tabItem {
          Label(
            "You", systemImage: selection == 3 ? "person.crop.circle.fill" : "person.crop.circle")
        }
        .tag(3)
    }
  }
}
