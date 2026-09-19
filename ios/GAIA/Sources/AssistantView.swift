import PhotosUI
import SwiftUI
import UniformTypeIdentifiers

struct AssistantView: View {
  @Environment(\.dismiss) private var dismiss
  @EnvironmentObject private var appState: AppState
  @State private var prompt = ""
  @State private var attachments: [String] = []
  @State private var selectedPhoto: PhotosPickerItem?
  @State private var showFileImporter = false
  @State private var isListening = false

  var body: some View {
    NavigationStack {
      ScrollViewReader { proxy in
        ScrollView {
          LazyVStack(spacing: 16) {
            contextBanner
            ForEach(appState.messages) { message in
              MessageBubble(message: message)
                .id(message.id)
            }
          }
          .padding(.horizontal, 16)
          .padding(.vertical, 18)
        }
        .background(GAIATheme.canvas)
        .onChange(of: appState.messages.count) {
          if let last = appState.messages.last {
            withAnimation {
              proxy.scrollTo(last.id, anchor: .bottom)
            }
          }
        }
      }
      .navigationTitle("GAIA")
      .navigationBarTitleDisplayMode(.inline)
      .toolbar {
        ToolbarItem(placement: .topBarLeading) {
          Button {
            dismiss()
          } label: {
            Image(systemName: "xmark")
              .font(.subheadline.weight(.bold))
          }
        }

        ToolbarItem(placement: .principal) {
          VStack(spacing: 1) {
            Text("GAIA")
              .font(.headline)
            HStack(spacing: 4) {
              Circle()
                .fill(GAIATheme.success)
                .frame(width: 6, height: 6)
              Text("Ready to work")
                .font(.caption2)
                .foregroundStyle(.secondary)
            }
          }
        }

        ToolbarItem(placement: .topBarTrailing) {
          Button {
            prompt = "Show me what you remember about my preferences"
          } label: {
            Image(systemName: "brain.head.profile")
          }
        }
      }
      .safeAreaInset(edge: .bottom) {
        composer
      }
    }
    .onAppear {
      if !appState.draftPrompt.isEmpty {
        prompt = appState.draftPrompt
        appState.draftPrompt = ""
      }
    }
    .onChange(of: selectedPhoto) {
      guard selectedPhoto != nil else { return }
      attachments.append("Photo")
      selectedPhoto = nil
    }
    .fileImporter(
      isPresented: $showFileImporter,
      allowedContentTypes: [.item],
      allowsMultipleSelection: true
    ) { result in
      guard let urls = try? result.get() else { return }
      attachments.append(contentsOf: urls.map(\.lastPathComponent))
    }
  }

  private var contextBanner: some View {
    HStack(spacing: 12) {
      Image(systemName: "lock.shield.fill")
        .foregroundStyle(GAIATheme.success)
      Text(
        "You stay in control. I’ll ask before sending, publishing, buying, or changing your data."
      )
      .font(.caption)
      .foregroundStyle(.secondary)
      Spacer(minLength: 0)
    }
    .padding(13)
    .background(GAIATheme.success.opacity(0.09))
    .clipShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
  }

  private var composer: some View {
    VStack(spacing: 10) {
      if !attachments.isEmpty {
        ScrollView(.horizontal, showsIndicators: false) {
          HStack(spacing: 8) {
            ForEach(attachments, id: \.self) { attachment in
              HStack(spacing: 7) {
                Image(systemName: "paperclip")
                Text(attachment)
                  .lineLimit(1)
                Button {
                  attachments.removeAll { $0 == attachment }
                } label: {
                  Image(systemName: "xmark.circle.fill")
                }
              }
              .font(.caption.weight(.semibold))
              .padding(.horizontal, 10)
              .padding(.vertical, 7)
              .background(GAIATheme.indigo.opacity(0.1))
              .clipShape(Capsule())
            }
          }
        }
      }

      HStack(alignment: .bottom, spacing: 9) {
        Menu {
          Button {
            showFileImporter = true
          } label: {
            Label("Choose a file", systemImage: "folder")
          }

          PhotosPicker(selection: $selectedPhoto, matching: .images) {
            Label("Choose a photo", systemImage: "photo")
          }
        } label: {
          Image(systemName: "plus")
            .font(.headline.weight(.semibold))
            .frame(width: 38, height: 38)
            .background(Color.primary.opacity(0.06))
            .clipShape(Circle())
        }

        TextField("Tell GAIA what to do…", text: $prompt, axis: .vertical)
          .lineLimit(1...5)
          .padding(.horizontal, 14)
          .padding(.vertical, 10)
          .background(Color.primary.opacity(0.055))
          .clipShape(RoundedRectangle(cornerRadius: 18, style: .continuous))

        Button {
          if prompt.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
            withAnimation(.snappy) {
              isListening.toggle()
            }
          } else {
            send()
          }
        } label: {
          Image(
            systemName: prompt.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
              ? (isListening ? "stop.fill" : "waveform") : "arrow.up"
          )
          .font(.headline.weight(.bold))
          .foregroundStyle(.white)
          .frame(width: 42, height: 42)
          .background(isListening ? Color.red : GAIATheme.indigo)
          .clipShape(Circle())
        }
      }

      if isListening {
        HStack(spacing: 6) {
          Circle().frame(width: 4, height: 4)
          Circle().frame(width: 7, height: 7)
          Circle().frame(width: 4, height: 4)
          Text("Listening…")
            .font(.caption.weight(.semibold))
        }
        .foregroundStyle(Color.red)
        .transition(.opacity.combined(with: .move(edge: .bottom)))
      }
    }
    .padding(.horizontal, 14)
    .padding(.top, 10)
    .padding(.bottom, 8)
    .background(.ultraThinMaterial)
  }

  private func send() {
    appState.sendPrompt(prompt, attachments: attachments)
    prompt = ""
    attachments = []
    isListening = false
  }
}

struct MessageBubble: View {
  @EnvironmentObject private var appState: AppState
  let message: AssistantMessage

  private var linkedWork: WorkItem? {
    guard let workItemID = message.workItemID else { return nil }
    return appState.workItems.first { $0.id == workItemID }
  }

  var body: some View {
    HStack(alignment: .bottom, spacing: 9) {
      if message.role == .user {
        Spacer(minLength: 52)
      } else {
        Image(systemName: "sparkles")
          .font(.caption.weight(.bold))
          .foregroundStyle(.white)
          .frame(width: 28, height: 28)
          .background(GAIATheme.heroGradient)
          .clipShape(Circle())
      }

      VStack(alignment: .leading, spacing: 14) {
        Text(message.text)
          .font(.body)
          .foregroundStyle(message.role == .user ? Color.white : Color.primary)

        if !message.plan.isEmpty {
          VStack(alignment: .leading, spacing: 9) {
            Text("PLAN")
              .font(.caption2.weight(.heavy))
              .tracking(1)
              .foregroundStyle(.secondary)
            ForEach(Array(message.plan.enumerated()), id: \.offset) { index, step in
              HStack(alignment: .top, spacing: 9) {
                Text("\(index + 1)")
                  .font(.caption2.weight(.bold))
                  .foregroundStyle(GAIATheme.indigo)
                  .frame(width: 21, height: 21)
                  .background(GAIATheme.indigo.opacity(0.1))
                  .clipShape(Circle())
                Text(step)
                  .font(.subheadline)
              }
            }
          }
          .padding(12)
          .background(Color.primary.opacity(0.045))
          .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
        }

        if let linkedWork {
          HStack(spacing: 10) {
            CategoryIcon(category: linkedWork.category, size: 34)
            VStack(alignment: .leading, spacing: 4) {
              Text("Working in the background")
                .font(.caption.weight(.semibold))
              ProgressView(value: linkedWork.progress)
                .tint(linkedWork.category.tint)
            }
          }
        }
      }
      .padding(message.role == .user ? 14 : 16)
      .background(
        message.role == .user ? AnyShapeStyle(GAIATheme.indigo) : AnyShapeStyle(Color.white)
      )
      .clipShape(
        UnevenRoundedRectangle(
          topLeadingRadius: 20,
          bottomLeadingRadius: message.role == .user ? 20 : 6,
          bottomTrailingRadius: message.role == .user ? 6 : 20,
          topTrailingRadius: 20
        )
      )
      .shadow(color: .black.opacity(message.role == .user ? 0 : 0.04), radius: 10, y: 4)

      if message.role == .assistant {
        Spacer(minLength: 38)
      }
    }
  }
}
