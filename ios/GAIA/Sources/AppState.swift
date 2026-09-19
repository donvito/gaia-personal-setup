import Combine
import Foundation
import SwiftUI

@MainActor
final class AppState: ObservableObject {
  @Published var draftPrompt = ""
  @Published var messages: [AssistantMessage]
  @Published var workItems: [WorkItem]
  @Published var artifacts: [Artifact]
  @Published var integrations: [Integration]

  init() {
    let researchTask = WorkItem(
      title: "Compare family health plans",
      summary: "Reviewing coverage, exclusions, and annual cost for three options.",
      category: .health,
      status: .active,
      progress: 0.68,
      steps: [
        WorkStep(title: "Read plan documents", isComplete: true),
        WorkStep(title: "Compare expected annual cost", isComplete: true),
        WorkStep(title: "Check specialist coverage"),
        WorkStep(title: "Prepare recommendation"),
      ],
      updatedAt: .now.addingTimeInterval(-420)
    )

    let approvalTask = WorkItem(
      title: "Schedule project kickoff",
      summary: "Found a time that works for all five attendees.",
      category: .calendar,
      status: .review,
      progress: 0.92,
      steps: [
        WorkStep(title: "Check calendars", isComplete: true),
        WorkStep(title: "Find a common time", isComplete: true),
        WorkStep(title: "Draft agenda", isComplete: true),
        WorkStep(title: "Send invitations"),
      ],
      updatedAt: .now.addingTimeInterval(-1_400),
      approvalTitle: "Send 5 calendar invitations?",
      approvalDetail: "Tuesday, 10:00–10:45 AM · Google Meet"
    )

    let campaignTask = WorkItem(
      title: "Launch product update campaign",
      summary: "Campaign copy and social visuals are ready for review.",
      category: .marketing,
      status: .review,
      progress: 0.88,
      steps: [
        WorkStep(title: "Summarize release notes", isComplete: true),
        WorkStep(title: "Draft email", isComplete: true),
        WorkStep(title: "Create social graphics", isComplete: true),
        WorkStep(title: "Publish campaign"),
      ],
      updatedAt: .now.addingTimeInterval(-3_200),
      approvalTitle: "Publish the campaign?",
      approvalDetail: "1 email and 3 social posts are ready"
    )

    workItems = [researchTask, approvalTask, campaignTask]
    messages = [
      AssistantMessage(
        role: .assistant,
        text:
          "Good morning. I’ve organized the work that needs your attention. What would you like me to take care of?"
      )
    ]
    artifacts = [
      Artifact(
        title: "Health plan comparison",
        subtitle: "PDF · 8 pages",
        kind: .document,
        createdAt: .now.addingTimeInterval(-3_600),
        tintHex: 0xEF476F
      ),
      Artifact(
        title: "Launch social kit",
        subtitle: "6 images",
        kind: .image,
        createdAt: .now.addingTimeInterval(-7_200),
        tintHex: 0x9B5DE5
      ),
      Artifact(
        title: "AI market brief",
        subtitle: "12 sources",
        kind: .research,
        createdAt: .now.addingTimeInterval(-86_400),
        tintHex: 0x367AF6
      ),
      Artifact(
        title: "Q4 content calendar",
        subtitle: "Spreadsheet",
        kind: .spreadsheet,
        createdAt: .now.addingTimeInterval(-172_800),
        tintHex: 0x16A085
      ),
    ]
    integrations = [
      Integration(
        name: "Calendar", detail: "Google Calendar", icon: "calendar", tint: Color(hex: 0x7C5CFC),
        isConnected: true),
      Integration(
        name: "Mail", detail: "Gmail", icon: "envelope.fill", tint: Color(hex: 0xED6A5A),
        isConnected: true),
      Integration(
        name: "Health", detail: "Apple Health", icon: "heart.fill", tint: Color(hex: 0xEF476F),
        isConnected: false),
      Integration(
        name: "Files", detail: "iCloud Drive", icon: "folder.fill", tint: Color(hex: 0x367AF6),
        isConnected: true),
      Integration(
        name: "Slack", detail: "Work messages", icon: "number", tint: Color(hex: 0xA354E8),
        isConnected: false),
      Integration(
        name: "Notion", detail: "Notes and projects", icon: "doc.richtext.fill",
        tint: Color(hex: 0x111827), isConnected: false),
    ]
  }

  var activeWork: [WorkItem] {
    workItems.filter { $0.status == .active }
  }

  var reviewWork: [WorkItem] {
    workItems.filter { $0.status == .review }
  }

  func sendPrompt(_ prompt: String, attachments: [String] = []) {
    let cleanPrompt = prompt.trimmingCharacters(in: .whitespacesAndNewlines)
    guard !cleanPrompt.isEmpty else { return }

    let attachmentText =
      attachments.isEmpty ? "" : "\nAttached: \(attachments.joined(separator: ", "))"
    messages.append(AssistantMessage(role: .user, text: cleanPrompt + attachmentText))

    let category = category(for: cleanPrompt)
    let workItem = WorkItem(
      title: title(for: cleanPrompt),
      summary: "I’m gathering the context and completing this in the background.",
      category: category,
      status: .active,
      progress: 0.12,
      steps: [
        WorkStep(title: "Understand the goal", isComplete: true),
        WorkStep(title: "Gather relevant context"),
        WorkStep(title: "Create the deliverable"),
        WorkStep(title: "Ask for approval if needed"),
      ]
    )
    workItems.insert(workItem, at: 0)

    let plan = plan(for: category)
    Task { @MainActor in
      try? await Task.sleep(for: .milliseconds(550))
      messages.append(
        AssistantMessage(
          role: .assistant,
          text: "I can take care of that. I’ve started a task and will keep you updated here.",
          plan: plan,
          workItemID: workItem.id
        )
      )
    }
  }

  func approve(_ item: WorkItem) {
    guard let index = workItems.firstIndex(where: { $0.id == item.id }) else { return }
    workItems[index].status = .completed
    workItems[index].progress = 1
    workItems[index].approvalTitle = nil
    workItems[index].approvalDetail = nil
    workItems[index].steps = workItems[index].steps.map {
      WorkStep(id: $0.id, title: $0.title, isComplete: true)
    }
    workItems[index].updatedAt = .now
  }

  func cancel(_ item: WorkItem) {
    workItems.removeAll { $0.id == item.id }
  }

  func toggleIntegration(_ integration: Integration) {
    guard let index = integrations.firstIndex(where: { $0.id == integration.id }) else { return }
    integrations[index].isConnected.toggle()
  }

  func importArtifact(named name: String) {
    artifacts.insert(
      Artifact(
        title: name,
        subtitle: "Imported file",
        kind: .document,
        createdAt: .now,
        tintHex: 0x367AF6
      ),
      at: 0
    )
  }

  private func category(for prompt: String) -> WorkCategory {
    let lower = prompt.lowercased()
    if lower.contains("calendar") || lower.contains("schedule") || lower.contains("meeting") {
      return .calendar
    }
    if lower.contains("email") || lower.contains("reply") || lower.contains("inbox") {
      return .email
    }
    if lower.contains("health") || lower.contains("meal") || lower.contains("workout") {
      return .health
    }
    if lower.contains("campaign") || lower.contains("market") || lower.contains("social") {
      return .marketing
    }
    if lower.contains("image") || lower.contains("video") || lower.contains("document")
      || lower.contains("file")
    {
      return .create
    }
    if lower.contains("research") || lower.contains("compare") || lower.contains("find") {
      return .research
    }
    return .personal
  }

  private func title(for prompt: String) -> String {
    let trimmed = prompt.trimmingCharacters(in: .whitespacesAndNewlines)
    guard trimmed.count > 48 else { return trimmed }
    let end = trimmed.index(trimmed.startIndex, offsetBy: 48)
    return String(trimmed[..<end]) + "…"
  }

  private func plan(for category: WorkCategory) -> [String] {
    switch category {
    case .research:
      ["Search trustworthy sources", "Compare the key findings", "Create a cited brief"]
    case .calendar:
      ["Check availability", "Prepare the event details", "Ask before sending invitations"]
    case .email:
      ["Review the thread", "Draft a concise response", "Ask before sending"]
    case .create:
      ["Review your source material", "Create a first version", "Package the finished files"]
    case .health:
      [
        "Review the information you shared", "Organize practical options",
        "Flag anything needing a professional",
      ]
    case .marketing:
      ["Review the campaign goal", "Create the assets", "Ask before publishing"]
    case .personal:
      ["Break the goal into steps", "Complete what I can", "Bring decisions back to you"]
    }
  }
}
