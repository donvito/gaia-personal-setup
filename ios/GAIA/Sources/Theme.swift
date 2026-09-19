import SwiftUI

enum GAIATheme {
  static let indigo = Color(hex: 0x6256E8)
  static let violet = Color(hex: 0x9B5DE5)
  static let ink = Color(hex: 0x171827)
  static let muted = Color(hex: 0x6B7280)
  static let canvas = Color(hex: 0xF6F6FA)
  static let success = Color(hex: 0x16A085)
  static let warning = Color(hex: 0xF59E0B)

  static let heroGradient = LinearGradient(
    colors: [Color(hex: 0x292A67), Color(hex: 0x6256E8), Color(hex: 0x9B5DE5)],
    startPoint: .topLeading,
    endPoint: .bottomTrailing
  )
}

extension Color {
  init(hex: UInt) {
    self.init(
      .sRGB,
      red: Double((hex >> 16) & 0xFF) / 255,
      green: Double((hex >> 8) & 0xFF) / 255,
      blue: Double(hex & 0xFF) / 255,
      opacity: 1
    )
  }
}

struct SurfaceModifier: ViewModifier {
  @Environment(\.colorScheme) private var colorScheme

  func body(content: Content) -> some View {
    content
      .background(colorScheme == .dark ? Color.white.opacity(0.075) : Color.white)
      .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
      .overlay {
        RoundedRectangle(cornerRadius: 22, style: .continuous)
          .stroke(colorScheme == .dark ? Color.white.opacity(0.08) : Color.black.opacity(0.04))
      }
      .shadow(color: Color.black.opacity(colorScheme == .dark ? 0 : 0.055), radius: 18, y: 7)
  }
}

extension View {
  func gaiaSurface() -> some View {
    modifier(SurfaceModifier())
  }
}

struct CategoryIcon: View {
  let category: WorkCategory
  var size: CGFloat = 42

  var body: some View {
    Image(systemName: category.icon)
      .font(.system(size: size * 0.42, weight: .semibold))
      .foregroundStyle(category.tint)
      .frame(width: size, height: size)
      .background(category.tint.opacity(0.12))
      .clipShape(RoundedRectangle(cornerRadius: size * 0.3, style: .continuous))
  }
}

struct SectionHeading: View {
  let title: String
  var action: String?
  var onAction: (() -> Void)?

  var body: some View {
    HStack {
      Text(title)
        .font(.title3.weight(.bold))
        .foregroundStyle(.primary)
      Spacer()
      if let action {
        Button(action) {
          onAction?()
        }
        .font(.subheadline.weight(.semibold))
      }
    }
  }
}
