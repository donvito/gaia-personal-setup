import SwiftUI

struct ProfileView: View {
  @EnvironmentObject private var appState: AppState
  @State private var showIntegrations = false

  var body: some View {
    NavigationStack {
      ZStack {
        GAIATheme.canvas.ignoresSafeArea()
        ScrollView {
          VStack(spacing: 18) {
            identity
            memoryCard
            privacyCard
            settingsCard
          }
          .padding(.horizontal, 18)
          .padding(.bottom, 30)
        }
      }
      .navigationTitle("You")
      .sheet(isPresented: $showIntegrations) {
        IntegrationsView()
          .environmentObject(appState)
      }
    }
  }

  private var identity: some View {
    VStack(spacing: 12) {
      Circle()
        .fill(GAIATheme.heroGradient)
        .frame(width: 78, height: 78)
        .overlay {
          Text("M")
            .font(.largeTitle.weight(.bold))
            .foregroundStyle(.white)
        }
      VStack(spacing: 4) {
        Text("Melvin")
          .font(.title2.weight(.bold))
        Text("GAIA is learning how you like to work")
          .font(.subheadline)
          .foregroundStyle(.secondary)
      }
    }
    .frame(maxWidth: .infinity)
    .padding(.vertical, 14)
  }

  private var memoryCard: some View {
    VStack(alignment: .leading, spacing: 15) {
      HStack {
        Label("Memory", systemImage: "brain.head.profile")
          .font(.headline)
        Spacer()
        Text("ON")
          .font(.caption2.weight(.heavy))
          .foregroundStyle(GAIATheme.success)
      }

      Text(
        "GAIA remembers preferences you approve, so you repeat yourself less and get more useful results over time."
      )
      .font(.subheadline)
      .foregroundStyle(.secondary)

      Button("Review what GAIA knows") {}
        .font(.subheadline.weight(.semibold))
    }
    .padding(17)
    .gaiaSurface()
  }

  private var privacyCard: some View {
    VStack(alignment: .leading, spacing: 14) {
      Label("Private by design", systemImage: "lock.shield.fill")
        .font(.headline)
        .foregroundStyle(GAIATheme.success)
      Text(
        "You choose what GAIA can access. Sensitive actions always come back to you for approval."
      )
      .font(.subheadline)
      .foregroundStyle(.secondary)
      HStack {
        privacyItem("3", "Connected")
        privacyItem("0", "Shared")
        privacyItem("2", "Approvals")
      }
    }
    .padding(17)
    .gaiaSurface()
  }

  private var settingsCard: some View {
    VStack(spacing: 0) {
      settingsRow("Connections", icon: "link") {
        showIntegrations = true
      }
      Divider().padding(.leading, 50)
      settingsRow("Notifications", icon: "bell") {}
      Divider().padding(.leading, 50)
      settingsRow("Permissions", icon: "hand.raised") {}
      Divider().padding(.leading, 50)
      settingsRow("Assistant preferences", icon: "slider.horizontal.3") {}
    }
    .gaiaSurface()
  }

  private func privacyItem(_ value: String, _ label: String) -> some View {
    VStack(spacing: 2) {
      Text(value)
        .font(.headline)
      Text(label)
        .font(.caption2)
        .foregroundStyle(.secondary)
    }
    .frame(maxWidth: .infinity)
  }

  private func settingsRow(_ title: String, icon: String, action: @escaping () -> Void) -> some View
  {
    Button(action: action) {
      HStack(spacing: 13) {
        Image(systemName: icon)
          .font(.subheadline.weight(.semibold))
          .foregroundStyle(GAIATheme.indigo)
          .frame(width: 34, height: 34)
          .background(GAIATheme.indigo.opacity(0.1))
          .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
        Text(title)
          .font(.subheadline.weight(.medium))
          .foregroundStyle(.primary)
        Spacer()
        Image(systemName: "chevron.right")
          .font(.caption.weight(.bold))
          .foregroundStyle(.tertiary)
      }
      .padding(14)
    }
  }
}

struct IntegrationsView: View {
  @Environment(\.dismiss) private var dismiss
  @EnvironmentObject private var appState: AppState

  var body: some View {
    NavigationStack {
      List {
        Section {
          ForEach(appState.integrations) { integration in
            HStack(spacing: 13) {
              Image(systemName: integration.icon)
                .font(.headline)
                .foregroundStyle(.white)
                .frame(width: 42, height: 42)
                .background(integration.tint)
                .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))

              VStack(alignment: .leading, spacing: 3) {
                Text(integration.name)
                  .font(.headline)
                Text(integration.detail)
                  .font(.caption)
                  .foregroundStyle(.secondary)
              }

              Spacer()

              Button(integration.isConnected ? "Connected" : "Connect") {
                appState.toggleIntegration(integration)
              }
              .font(.caption.weight(.bold))
              .buttonStyle(integration.isConnected ? .bordered : .borderedProminent)
              .tint(integration.isConnected ? GAIATheme.success : GAIATheme.indigo)
            }
            .padding(.vertical, 5)
          }
        } header: {
          Text("Give GAIA useful context")
        } footer: {
          Text("Connections are permission-based. GAIA asks before taking external actions.")
        }
      }
      .navigationTitle("Connections")
      .navigationBarTitleDisplayMode(.inline)
      .toolbar {
        ToolbarItem(placement: .confirmationAction) {
          Button("Done") {
            dismiss()
          }
        }
      }
    }
  }
}
