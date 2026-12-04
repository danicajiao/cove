//
//  BrandLogo.swift
//  Cove
//
//  Created by Daniel Cajiao on 5/26/26.
//

import SwiftUI

/// Resolves a Garage image key to a signed URL and renders a brand logo.
///
/// Fetches the signed imgproxy URL from the environment `ImageRepository`,
/// then passes it to `AsyncImage`. Sized at 91 × 91 pts to fit inside the
/// 131 × 131 `Circle` frame used in the Stores section of `HomeView`.
///
/// A business can have no logo until its owner adds one. With no image key,
/// or when the logo fails to load, it shows the name's first letter, like
/// `BusinessLogo`.
struct BrandLogo: View {
    let imageKey: String
    var name: String = ""

    @Environment(\.imageRepository) private var imageRepository

    @State private var imageURL: URL?
    @State private var hasNoImage = false

    var body: some View {
        Group {
            if hasNoImage {
                monogramText
            } else {
                AsyncImage(url: imageURL) { phase in
                    switch phase {
                    case let .success(image):
                        image
                            .resizable()
                            .aspectRatio(contentMode: .fit)
                            .frame(width: 91, height: 91)
                    case .failure:
                        monogramText
                    default:
                        ProgressView()
                    }
                }
            }
        }
        .padding(Spacing.xl)
        .task(id: imageKey) {
            guard !imageKey.isEmpty else {
                hasNoImage = true
                return
            }
            do {
                imageURL = try await imageRepository.imageURL(for: imageKey)
            } catch {
                if !Task.isCancelled { hasNoImage = true }
            }
        }
    }

    private var monogramText: some View {
        Text(name.first.map { String($0).uppercased() } ?? "")
            .textStyle(.headingLG)
            .foregroundStyle(Color.Colors.Text.primary)
    }
}

#Preview {
    HStack {
        ForEach(["images/preview-placeholder.webp", ""], id: \.self) { key in
            Circle()
                .fill(Color.Colors.Fills.inverse)
                .frame(width: 131, height: 131)
                .overlay {
                    BrandLogo(imageKey: key, name: "Mango Tree Coffee")
                }
        }
    }
}
