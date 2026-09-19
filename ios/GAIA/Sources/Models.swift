import Foundation
import SwiftUI

enum WorkCategory: String, CaseIterable, Identifiable, Codable {
  case research = "Research"
  case calendar = "Calendar"
  case email = "Email"
  case create = "Create"
  case health = "Health"
  case marketing = "Marketing"
  case personal = "Personal"

  var id: String { rawValue }

  var icon: String {
    switch self {
    case .research: "safari"
    case .calendar: "calendar"
    case .email: "envelope"
    case .create: "sparkles.rectangle.stack"
    case .health: "heart"
    case .marketing: "megaphone"
    case .personal: "checkmark.circle"
    }
  }

  var tint: Color {
    switch self {
    case .research: Color(hex: 0x367AF6)
    case .calendar: Color(hex: 0x7C5CFC)
    case .email: Color(hex: 0xED6A5A)
    case .create: Color(hex: 0xA354E8)
    case .health: Color(hex: 0xEF476F)
    case .marketing: Color(hex: 0xF59E0B)
    case .personal: Color(hex: 0x16A085)
    }
  }
}

enum WorkStatus: String, CaseIterable, Identifiable, Codable {
  case active = "Active"
  case review = "Review"
  case completed = "Completed"

  var id: String { rawValue }
}

struct WorkStep: Identifiable, Hashable, Codable {
  let id: UUID
  let title: String
  var isComplete: Bool

  init(id: UUID = UUID(), title: String, isComplete: Bool = false) {
    self.id = id
    self.title = title
    self.isComplete = isComplete
  }
}

struct WorkItem: Identifiable, Hashable, Codable {
  let id: UUID
  var title: String
  var summary: String
  var category: WorkCategory
  var status: WorkStatus
  var progress: Double
  var steps: [WorkStep]
  var updatedAt: Date
  var approvalTitle: String?
  var approvalDetail: String?

  init(
    id: UUID = UUID(),
    title: String,
    summary: String,
    category: WorkCategory,
    status: WorkStatus,
    progress: Double,
    steps: [WorkStep],
    updatedAt: Date = .now,
    approvalTitle: String? = nil,
    approvalDetail: String? = nil
  ) {
    self.id = id
    self.title = title
    self.summary = summary
    self.category = category
    self.status = status
    self.progress = progress
    self.steps = steps
    self.updatedAt = updatedAt
    self.approvalTitle = approvalTitle
    self.approvalDetail = approvalDetail
  }
}

enum MessageRole: Codable {
  case user
  case assistant
}

struct AssistantMessage: Identifiable, Hashable, Codable {
  let id: UUID
  let role: MessageRole
  let text: String
  let timestamp: Date
  let plan: [String]
  let workItemID: UUID?

  init(
    id: UUID = UUID(),
    role: MessageRole,
    text: String,
    timestamp: Date = .now,
    plan: [String] = [],
    workItemID: UUID? = nil
  ) {
    self.id = id
    self.role = role
    self.text = text
    self.timestamp = timestamp
    self.plan = plan
    self.workItemID = workItemID
  }
}

enum ArtifactKind: String, Codable {
  case document = "Document"
  case image = "Image"
  case video = "Video"
  case research = "Research"
  case spreadsheet = "Spreadsheet"

  var icon: String {
    switch self {
    case .document: "doc.text"
    case .image: "photo"
    case .video: "play.rectangle"
    case .research: "safari"
    case .spreadsheet: "tablecells"
    }
  }
}

struct Artifact: Identifiable, Hashable, Codable {
  let id: UUID
  let title: String
  let subtitle: String
  let kind: ArtifactKind
  let createdAt: Date
  let tintHex: UInt

  init(
    id: UUID = UUID(),
    title: String,
    subtitle: String,
    kind: ArtifactKind,
    createdAt: Date,
    tintHex: UInt
  ) {
    self.id = id
    self.title = title
    self.subtitle = subtitle
    self.kind = kind
    self.createdAt = createdAt
    self.tintHex = tintHex
  }
}

struct Integration: Identifiable, Hashable {
  let id: UUID
  let name: String
  let detail: String
  let icon: String
  let tint: Color
  var isConnected: Bool

  init(
    id: UUID = UUID(),
    name: String,
    detail: String,
    icon: String,
    tint: Color,
    isConnected: Bool
  ) {
    self.id = id
    self.name = name
    self.detail = detail
    self.icon = icon
    self.tint = tint
    self.isConnected = isConnected
  }
}
