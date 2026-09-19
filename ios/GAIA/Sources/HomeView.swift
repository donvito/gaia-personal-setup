import SwiftUI

struct HomeView: View {
  @EnvironmentObject private var appState: AppState
  @State private var prompt = ""
  @State private var showAssistant = false
  @State private var showIntegrations = false

  private let quickActions: [(String, String, WorkCategory, String)] = [
    ("Research", "Explore any topic", .research, "Research the latest developments in "),
    (
      "Plan my day", "Calendar + priorities", .calendar,
      "Plan my day around my calendar and top priorities"
    ),
    ("Handle email", "Draft and organize", .email, "Review my important email and draft replies"),
    ("Create", "Files, images, video", .create, "Create a polished "),
  ]

  var body: some View {
    NavigationStack {
      ZStack {
        GAIATheme.canvas
          .ignoresSafeArea()

        ScrollView {
          LazyVStack(spacing: 24) {
            header
            hero
            quickActionGrid
            if !appState.activeWork.isEmpty {
              activeSection
            }
            if !appState.reviewWork.isEmpty {
              reviewSection
            }
            latestOutputSection
          }
          .padding(.horizontal, 18)
          .padding(.bottom, 36)
        }
      }
      .toolbar(.hidden, for: .navigationBar)
    }
    .fullScreenCover(isPresented: $showAssistant) {
      AssistantView()
        .environmentObject(appState)
    }
    .sheet(isPresented: $showIntegrations) {
      IntegrationsView()
        .environmentObject(appState)
    }
  }

  private var header: some View {
    HStack {
      VStack(alignment: .leading, spacing: 3) {
        Text("Good morning")
          .font(.subheadline)
          .foregroundStyle(.secondary)
        Text("Melvin")
          .font(.title2.weight(.bold))
      }
      Spacer()
      Button {
        showIntegrations = true
      } label: {
        ZStack(alignment: .bottomTrailing) {
          Circle()
            .fill(GAIATheme.heroGradient)
            .frame(width: 44, height: 44)
            .overlay {
              Text("M")
                .font(.headline.weight(.bold))
                .foregroundStyle(.white)
            }
          Circle()
            .fill(GAIATheme.success)
            .frame(width: 12, height: 12)
            .overlay(Circle().stroke(Color.white, lineWidth: 2))
        }
      }
      .accessibilityLabel("Open connections")
    }
    .padding(.top, 12)
  }

  private var hero: some View {
    VStack(alignment: .leading, spacing: 20) {
      HStack {
        Label("GAIA", systemImage: "sparkles")
          .font(.subheadline.weight(.bold))
          .foregroundStyle(.white.opacity(0.88))
        Spacer()
        Text("READY")
          .font(.caption2.weight(.heavy))
          .tracking(1)
          .foregroundStyle(.white.opacity(0.72))
      }

      VStack(alignment: .leading, spacing: 8) {
        Text("What should I")
        Text("take care of?")
      }
      .font(.system(size: 34, weight: .bold, design: .rounded))
      .foregroundStyle(.white)

      HStack(spacing: 10) {
        TextField("Ask for an outcome…", text: $prompt, axis: .vertical)
          .lineLimit(1...3)
          .padding(.horizontal, 16)
          .padding(.vertical, 13)
          .background(.white.opacity(0.14))
          .clipShape(RoundedRectangle(cornerRadius: 18, style: .continuous))
          .foregroundStyle(.white)
          .tint(.white)

        Button {
          startPrompt(prompt)
        } label: {
          Image(systemName: "arrow.up")
            .font(.headline.weight(.bold))
            .foregroundStyle(GAIATheme.indigo)
            .frame(width: 48, height: 48)
            .background(.white)
            .clipShape(Circle())
        }
        .disabled(prompt.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
        .opacity(prompt.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty ? 0.6 : 1)
      }

      HStack(spacing: 18) {
        Label("Add a file", systemImage: "paperclip")
        Label("Use a photo", systemImage: "camera")
        Label("Talk", systemImage: "waveform")
      }
      .font(.caption.weight(.semibold))
      .foregroundStyle(.white.opacity(0.82))
    }
    .padding(22)
    .background(GAIATheme.heroGradient)
    .clipShape(RoundedRectangle(cornerRadius: 30, style: .continuous))
    .shadow(color: GAIATheme.indigo.opacity(0.28), radius: 24, y: 12)
  }

  private var quickActionGrid: some View {
    VStack(alignment: .leading, spacing: 14) {
      SectionHeading(title: "Start something")

      LazyVGrid(columns: [GridItem(.flexible()), GridItem(.flexible())], spacing: 12) {
        ForEach(quickActions, id: \.0) { action in
          Button {
            appState.draftPrompt = action.3
            showAssistant = true
          } label: {
            VStack(alignment: .leading, spacing: 13) {
              CategoryIcon(category: action.2)
              VStack(alignment: .leading, spacing: 3) {
                Text(action.0)
                  .font(.headline)
                  .foregroundStyle(.primary)
                Text(action.1)
                  .font(.caption)
                  .foregroundStyle(.secondary)
                  .lineLimit(1)
              }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(16)
            .gaiaSurface()
          }
          .buttonStyle(.plain)
        }
      }
    }
  }

  private var activeSection: some View {
    VStack(alignment: .leading, spacing: 14) {
      SectionHeading(title: "Working now")

      ForEach(appState.activeWork.prefix(2)) { item in
        WorkCard(item: item)
      }
    }
  }

  private var reviewSection: some View {
    VStack(alignment: .leading, spacing: 14) {
      SectionHeading(title: "Needs your approval")

      ForEach(appState.reviewWork.prefix(1)) { item in
        ApprovalCard(item: item)
      }
    }
  }

  private var latestOutputSection: some View {
    VStack(alignment: .leading, spacing: 14) {
      SectionHeading(title: "Latest output")
      if let artifact = appState.artifacts.first {
        ArtifactRow(artifact: artifact)
      }
    }
  }

  private func startPrompt(_ value: String) {
    let cleanValue = value.trimmingCharacters(in: .whitespacesAndNewlines)
    guard !cleanValue.isEmpty else { return }
    appState.draftPrompt = cleanValue
    prompt = ""
    showAssistant = true
  }
}

struct WorkCard: View {
  let item: WorkItem

  var body: some View {
    HStack(spacing: 14) {
      CategoryIcon(category: item.category, size: 48)
      VStack(alignment: .leading, spacing: 7) {
        Text(item.title)
          .font(.headline)
          .lineLimit(2)
        Text(item.summary)
          .font(.caption)
          .foregroundStyle(.secondary)
          .lineLimit(2)
        ProgressView(value: item.progress)
          .tint(item.category.tint)
      }
      Image(systemName: "chevron.right")
        .font(.caption.weight(.bold))
        .foregroundStyle(.tertiary)
    }
    .padding(16)
    .gaiaSurface()
  }
}

struct ApprovalCard: View {
  @EnvironmentObject private var appState: AppState
  let item: WorkItem

  var body: some View {
    VStack(alignment: .leading, spacing: 16) {
      HStack(spacing: 12) {
        CategoryIcon(category: item.category, size: 44)
        VStack(alignment: .leading, spacing: 3) {
          Text(item.approvalTitle ?? item.title)
            .font(.headline)
          Text(item.approvalDetail ?? item.summary)
            .font(.caption)
            .foregroundStyle(.secondary)
        }
      }

      HStack(spacing: 10) {
        Button("Not now") {
          appState.cancel(item)
        }
        .buttonStyle(.bordered)
        .frame(maxWidth: .infinity)

        Button("Approve") {
          appState.approve(item)
        }
        .buttonStyle(.borderedProminent)
        .frame(maxWidth: .infinity)
      }
      .font(.subheadline.weight(.semibold))
    }
    .padding(16)
    .gaiaSurface()
  }
}
