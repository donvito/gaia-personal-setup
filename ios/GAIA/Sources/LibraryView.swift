import SwiftUI
import UniformTypeIdentifiers

struct LibraryView: View {
  @EnvironmentObject private var appState: AppState
  @State private var showImporter = false
  @State private var selectedKind: ArtifactKind?

  private let columns = [GridItem(.flexible()), GridItem(.flexible())]

  private var visibleArtifacts: [Artifact] {
    guard let selectedKind else { return appState.artifacts }
    return appState.artifacts.filter { $0.kind == selectedKind }
  }

  var body: some View {
    NavigationStack {
      ZStack {
        GAIATheme.canvas.ignoresSafeArea()
        ScrollView {
          VStack(alignment: .leading, spacing: 18) {
            searchAndImport
            kindFilter

            LazyVGrid(columns: columns, spacing: 13) {
              ForEach(visibleArtifacts) { artifact in
                ArtifactTile(artifact: artifact)
              }
            }
          }
          .padding(.horizontal, 18)
          .padding(.bottom, 30)
        }
      }
      .navigationTitle("Library")
      .fileImporter(
        isPresented: $showImporter,
        allowedContentTypes: [.item],
        allowsMultipleSelection: true
      ) { result in
        guard let urls = try? result.get() else { return }
        for url in urls {
          appState.importArtifact(named: url.lastPathComponent)
        }
      }
    }
  }

  private var searchAndImport: some View {
    VStack(spacing: 13) {
      HStack(spacing: 10) {
        Image(systemName: "magnifyingglass")
          .foregroundStyle(.secondary)
        Text("Search everything GAIA has made")
          .font(.subheadline)
          .foregroundStyle(.secondary)
        Spacer()
      }
      .padding(14)
      .background(Color.primary.opacity(0.055))
      .clipShape(RoundedRectangle(cornerRadius: 16, style: .continuous))

      Button {
        showImporter = true
      } label: {
        Label("Add files for GAIA to understand", systemImage: "plus.circle.fill")
          .font(.subheadline.weight(.semibold))
          .frame(maxWidth: .infinity)
          .padding(.vertical, 13)
      }
      .buttonStyle(.borderedProminent)
    }
  }

  private var kindFilter: some View {
    ScrollView(.horizontal, showsIndicators: false) {
      HStack(spacing: 8) {
        kindButton("All", icon: "square.grid.2x2", kind: nil)
        kindButton("Documents", icon: "doc.text", kind: .document)
        kindButton("Images", icon: "photo", kind: .image)
        kindButton("Research", icon: "safari", kind: .research)
      }
    }
  }

  private func kindButton(_ title: String, icon: String, kind: ArtifactKind?) -> some View {
    Button {
      withAnimation(.snappy) {
        selectedKind = kind
      }
    } label: {
      Label(title, systemImage: icon)
        .font(.caption.weight(.semibold))
        .foregroundStyle(selectedKind == kind ? Color.white : Color.primary)
        .padding(.horizontal, 13)
        .padding(.vertical, 9)
        .background(selectedKind == kind ? GAIATheme.indigo : Color.primary.opacity(0.055))
        .clipShape(Capsule())
    }
  }
}

struct ArtifactTile: View {
  let artifact: Artifact

  var body: some View {
    VStack(alignment: .leading, spacing: 13) {
      ZStack {
        RoundedRectangle(cornerRadius: 16, style: .continuous)
          .fill(
            LinearGradient(
              colors: [Color(hex: artifact.tintHex).opacity(0.85), Color(hex: artifact.tintHex)],
              startPoint: .topLeading,
              endPoint: .bottomTrailing
            )
          )
        Image(systemName: artifact.kind.icon)
          .font(.system(size: 30, weight: .medium))
          .foregroundStyle(.white)
      }
      .frame(height: 106)

      VStack(alignment: .leading, spacing: 4) {
        Text(artifact.title)
          .font(.subheadline.weight(.bold))
          .foregroundStyle(.primary)
          .lineLimit(2)
        Text(artifact.subtitle)
          .font(.caption)
          .foregroundStyle(.secondary)
      }
    }
    .padding(11)
    .gaiaSurface()
  }
}

struct ArtifactRow: View {
  let artifact: Artifact

  var body: some View {
    HStack(spacing: 13) {
      Image(systemName: artifact.kind.icon)
        .font(.title3.weight(.semibold))
        .foregroundStyle(.white)
        .frame(width: 48, height: 48)
        .background(Color(hex: artifact.tintHex))
        .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
      VStack(alignment: .leading, spacing: 4) {
        Text(artifact.title)
          .font(.headline)
        Text(artifact.subtitle)
          .font(.caption)
          .foregroundStyle(.secondary)
      }
      Spacer()
      Image(systemName: "arrow.up.right")
        .font(.caption.weight(.bold))
        .foregroundStyle(.tertiary)
    }
    .padding(15)
    .gaiaSurface()
  }
}
