import SwiftUI

struct WorkView: View {
  @EnvironmentObject private var appState: AppState
  @State private var filter: WorkStatus? = nil
  @State private var selectedItem: WorkItem?

  private var visibleItems: [WorkItem] {
    guard let filter else { return appState.workItems }
    return appState.workItems.filter { $0.status == filter }
  }

  var body: some View {
    NavigationStack {
      ZStack {
        GAIATheme.canvas.ignoresSafeArea()
        ScrollView {
          LazyVStack(spacing: 14) {
            overview
            filterBar

            if visibleItems.isEmpty {
              ContentUnavailableView(
                "Nothing here",
                systemImage: "checkmark.circle",
                description: Text("GAIA will keep finished and active work organized for you.")
              )
              .padding(.top, 50)
            } else {
              ForEach(visibleItems) { item in
                Button {
                  selectedItem = item
                } label: {
                  DetailedWorkCard(item: item)
                }
                .buttonStyle(.plain)
              }
            }
          }
          .padding(.horizontal, 18)
          .padding(.bottom, 30)
        }
      }
      .navigationTitle("Work")
      .sheet(item: $selectedItem) { item in
        WorkDetailView(itemID: item.id)
          .environmentObject(appState)
      }
    }
  }

  private var overview: some View {
    HStack(spacing: 0) {
      stat(value: appState.activeWork.count, label: "Active", color: GAIATheme.indigo)
      Divider().frame(height: 36)
      stat(value: appState.reviewWork.count, label: "Review", color: GAIATheme.warning)
      Divider().frame(height: 36)
      stat(
        value: appState.workItems.filter { $0.status == .completed }.count, label: "Done",
        color: GAIATheme.success)
    }
    .padding(.vertical, 17)
    .gaiaSurface()
  }

  private var filterBar: some View {
    ScrollView(.horizontal, showsIndicators: false) {
      HStack(spacing: 8) {
        filterButton("All", value: nil)
        ForEach(WorkStatus.allCases) { status in
          filterButton(status.rawValue, value: status)
        }
      }
    }
  }

  private func stat(value: Int, label: String, color: Color) -> some View {
    VStack(spacing: 3) {
      Text("\(value)")
        .font(.title2.weight(.bold))
        .foregroundStyle(color)
      Text(label)
        .font(.caption)
        .foregroundStyle(.secondary)
    }
    .frame(maxWidth: .infinity)
  }

  private func filterButton(_ title: String, value: WorkStatus?) -> some View {
    Button(title) {
      withAnimation(.snappy) {
        filter = value
      }
    }
    .font(.subheadline.weight(.semibold))
    .foregroundStyle(filter == value ? Color.white : Color.primary)
    .padding(.horizontal, 16)
    .padding(.vertical, 9)
    .background(filter == value ? GAIATheme.indigo : Color.primary.opacity(0.055))
    .clipShape(Capsule())
  }
}

struct DetailedWorkCard: View {
  let item: WorkItem

  var body: some View {
    VStack(alignment: .leading, spacing: 14) {
      HStack(alignment: .top, spacing: 12) {
        CategoryIcon(category: item.category, size: 46)
        VStack(alignment: .leading, spacing: 4) {
          Text(item.title)
            .font(.headline)
            .foregroundStyle(.primary)
          Text(item.summary)
            .font(.caption)
            .foregroundStyle(.secondary)
            .lineLimit(2)
        }
        Spacer(minLength: 8)
        StatusPill(status: item.status)
      }

      if item.status != .completed {
        VStack(spacing: 6) {
          ProgressView(value: item.progress)
            .tint(item.category.tint)
          HStack {
            Text("\(Int(item.progress * 100))% complete")
            Spacer()
            Text(item.updatedAt, style: .relative)
          }
          .font(.caption2)
          .foregroundStyle(.secondary)
        }
      }

      if item.status == .review {
        Label("Waiting for your approval", systemImage: "hand.raised.fill")
          .font(.caption.weight(.semibold))
          .foregroundStyle(GAIATheme.warning)
      }
    }
    .padding(16)
    .gaiaSurface()
  }
}

struct StatusPill: View {
  let status: WorkStatus

  private var color: Color {
    switch status {
    case .active: GAIATheme.indigo
    case .review: GAIATheme.warning
    case .completed: GAIATheme.success
    }
  }

  var body: some View {
    Text(status.rawValue)
      .font(.caption2.weight(.bold))
      .foregroundStyle(color)
      .padding(.horizontal, 8)
      .padding(.vertical, 5)
      .background(color.opacity(0.1))
      .clipShape(Capsule())
  }
}

struct WorkDetailView: View {
  @Environment(\.dismiss) private var dismiss
  @EnvironmentObject private var appState: AppState
  let itemID: UUID

  private var item: WorkItem? {
    appState.workItems.first { $0.id == itemID }
  }

  var body: some View {
    NavigationStack {
      Group {
        if let item {
          ScrollView {
            VStack(alignment: .leading, spacing: 24) {
              HStack(spacing: 14) {
                CategoryIcon(category: item.category, size: 54)
                VStack(alignment: .leading, spacing: 5) {
                  Text(item.title)
                    .font(.title2.weight(.bold))
                  Text(item.summary)
                    .font(.subheadline)
                    .foregroundStyle(.secondary)
                }
              }

              VStack(alignment: .leading, spacing: 14) {
                SectionHeading(title: "Progress")
                ForEach(Array(item.steps.enumerated()), id: \.element.id) { index, step in
                  HStack(alignment: .top, spacing: 12) {
                    Image(
                      systemName: step.isComplete
                        ? "checkmark.circle.fill"
                        : index == item.steps.firstIndex(where: { !$0.isComplete })
                          ? "circle.dotted" : "circle"
                    )
                    .foregroundStyle(step.isComplete ? GAIATheme.success : item.category.tint)
                    VStack(alignment: .leading, spacing: 3) {
                      Text(step.title)
                        .font(.subheadline.weight(.semibold))
                      if !step.isComplete
                        && index == item.steps.firstIndex(where: { !$0.isComplete })
                      {
                        Text("In progress")
                          .font(.caption)
                          .foregroundStyle(.secondary)
                      }
                    }
                  }
                }
              }
              .padding(18)
              .gaiaSurface()

              if item.status == .review {
                ApprovalCard(item: item)
              }

              Button(role: .destructive) {
                appState.cancel(item)
                dismiss()
              } label: {
                Label("Stop this task", systemImage: "stop.circle")
                  .frame(maxWidth: .infinity)
              }
              .buttonStyle(.bordered)
            }
            .padding(18)
          }
          .background(GAIATheme.canvas)
        } else {
          ContentUnavailableView("Task unavailable", systemImage: "exclamationmark.circle")
        }
      }
      .navigationTitle("Task")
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
