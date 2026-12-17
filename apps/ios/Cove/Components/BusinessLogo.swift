//
//  BusinessLogo.swift
//  Cove
//

import SwiftUI

/// A business's logo in a circle. Matches the Figma Business Logo component:
/// `.large` (64) on the business header, `.small` (48) on the Business Card.
/// Shows the logo image when there is one, otherwise a monogram (the first
/// letter of the name).
struct BusinessLogo: View {
    enum Size {
        case large
        case small

        var diameter: CGFloat {
            switch self {
            case .large: 64
            case .small: 48
            }
        }

        /// The logo image inside the circle (Figma Logo Image).
        var imageSize: CGFloat {
            switch self {
            case .large: 48
            case .small: 36
            }
        }

        var monogramStyle: TextStyle {
            switch self {
            case .large: .headingLG
            case .small: .headingMD
            }
        }
    }

    let name: String
    var logo: Components.Schemas.ImageVariants?
    var size: Size = .large

    private var monogram: String {
        name.first.map { String($0).uppercased() } ?? ""
    }

    var body: some View {
        Circle()
            .fill(Color.Colors.Fills.senary)
            .strokeBorder(Color.Colors.Strokes.primary, lineWidth: 1)
            .frame(width: size.diameter, height: size.diameter)
            .overlay {
                // A logo is always shown whole.
                if let url = logo?.url(forSlot: CGSize(width: size.imageSize, height: size.imageSize), mode: .fit) {
                    AsyncImage(url: url) { image in
                        image
                            .resizable()
                            .scaledToFit()
                    } placeholder: {
                        monogramText
                    }
                    .frame(width: size.imageSize, height: size.imageSize)
                } else {
                    monogramText
                }
            }
            .accessibilityHidden(true)
    }

    private var monogramText: some View {
        Text(monogram)
            .textStyle(size.monogramStyle)
            .foregroundStyle(Color.Colors.Text.primary)
    }
}

#Preview {
    HStack(spacing: Spacing.lg) {
        BusinessLogo(name: "Jarman and Co")
        BusinessLogo(name: "Mango Tree Coffee", size: .small)
    }
    .padding()
}
