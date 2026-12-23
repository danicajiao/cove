//
//  DetailScreen.swift
//  Cove
//

import SwiftUI

/// The frame shared by the place and business views: a 300 pt cover that runs
/// under the status bar, as in Figma, and grows when pulled down, a content sheet with 16 pt top corners
/// that overlaps the cover by 16 pt, and the back button below the status bar.
///
/// The cover is the page's photo (a business's cover, a place's photo). With
/// none, or while it loads or if it fails, it's `fills/quinary` with a symbol
/// for the kind of page.
struct DetailScreen<Content: View>: View {
    var cover: Components.Schemas.ImageVariants?
    let coverSymbol: String
    @ViewBuilder let content: Content

    private static var coverHeight: CGFloat {
        300
    }

    /// The top safe area, which the scroll view ignores.
    @State private var topInset: CGFloat = 0

    var body: some View {
        ZStack(alignment: .top) {
            scrollView

            HStack {
                BackButton()
                Spacer()
            }
            .padding(.horizontal, Spacing.xl)
        }
        .background(Color.Colors.Fills.inverse.ignoresSafeArea())
        .onGeometryChange(for: CGFloat.self) { $0.safeAreaInsets.top } action: { topInset = $0 }
        .navigationBarHidden(true)
    }

    private var scrollView: some View {
        ScrollView {
            VStack(spacing: 0) {
                Color.Colors.Fills.quinary
                    .frame(height: Self.coverHeight)
                    .overlay {
                        GeometryReader { proxy in
                            coverImage(slot: proxy.size)
                                .frame(width: proxy.size.width, height: proxy.size.height)
                        }
                    }
                    .clipped()
                    .visualEffect { content, proxy in
                        // Pulling down past the top grows the cover from its bottom
                        // edge, as Home's header photo does, so it fills the gap
                        // instead of showing the background, and the edge stays
                        // under the sheet's rounded corners.
                        let pull = max(0, proxy.frame(in: .global).minY)
                        return content.scaleEffect(1 + pull / proxy.size.height, anchor: .bottom)
                    }
                    .background(Color.Colors.Fills.quinary.padding(.top, -1000))
                    .accessibilityHidden(true)

                VStack(spacing: Spacing.xl) {
                    content
                }
                .padding(.top, Spacing.xxxl)
                .padding(.bottom, Spacing.xl)
                .frame(maxWidth: .infinity)
                .background(
                    UnevenRoundedRectangle(topLeadingRadius: Radius.xl, topTrailingRadius: Radius.xl, style: .continuous)
                        .fill(Color.Colors.Fills.inverse)
                        .padding(.bottom, -1000)
                )
                .padding(.top, -Radius.xl)
            }
        }
        .ignoresSafeArea(edges: .top)
        // The scroll view runs under the status bar, so the room includes it.
        .scrollsToVerification(room: topInset + VerificationScroll.roomBelowTopBar)
    }

    /// The cover photo, sized for the cover's `slot` and drawn as its fit
    /// says, or the page's symbol.
    @ViewBuilder
    private func coverImage(slot: CGSize) -> some View {
        if let cover, let url = cover.url(forSlot: slot) {
            AsyncImage(url: url) { phase in
                if let loaded = phase.image {
                    loaded
                        .resizable()
                        .aspectRatio(contentMode: cover.contentMode)
                } else {
                    coverPlaceholder
                }
            }
        } else {
            coverPlaceholder
        }
    }

    private var coverPlaceholder: some View {
        Image(systemName: coverSymbol)
            .font(.system(size: 56))
            .foregroundStyle(Color.Colors.Fills.quaternary)
    }
}

/// The thin rule between sections (Figma Divider, Thin): 1 pt of
/// `fills/quinary`, inset by the screen margin.
struct SectionRule: View {
    var body: some View {
        Rectangle()
            .fill(Color.Colors.Fills.quinary)
            .frame(height: 1)
            .padding(.horizontal, Spacing.xl)
    }
}

/// A label and value row in More details. A row with a URL is a link, and one
/// with a path opens that page in the app. A placeholder value ("Not added
/// yet") is quieter, and can have an action link under it ("Add hours").
struct MoreDetailsRow: Identifiable {
    struct Action {
        let title: String
        let perform: () -> Void
    }

    let label: String
    let value: String
    var url: URL?
    /// The page in the app the value opens ("Run by").
    var path: Path?
    var isPlaceholder = false
    var action: Action?

    var id: String {
        label
    }
}

/// The "More details" section: a title, an optional block first (the
/// Verification Section), then label and value rows split by hairlines. A row
/// with a URL or a path is a link in `brand/accent`.
struct MoreDetailsSection<Leading: View>: View {
    let rows: [MoreDetailsRow]
    /// Shown before the rows, with a hairline between them.
    let leading: Leading?

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Text("More details")
                .textStyle(.bodyLG)
                .foregroundStyle(Color.Colors.Text.primary)

            if let leading {
                leading
            }

            ForEach(Array(rows.enumerated()), id: \.element.id) { index, row in
                if index > 0 || leading != nil {
                    Rectangle()
                        .fill(Color.Colors.Fills.quinary)
                        .frame(height: 1)
                }
                rowView(row)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, Spacing.xl)
    }

    private func rowView(_ row: MoreDetailsRow) -> some View {
        VStack(alignment: .leading, spacing: Spacing.xs) {
            Text(row.label)
                .textStyle(.bodySM)
                .foregroundStyle(Color.Colors.Text.tertiary)
            if let url = row.url {
                Link(destination: url) {
                    Text(row.value)
                        .textStyle(.bodyMD)
                        .foregroundStyle(Color.Colors.Brand.accent)
                }
            } else if let path = row.path {
                NavigationLink(value: path) {
                    Text(row.value)
                        .textStyle(.bodyMD)
                        .foregroundStyle(Color.Colors.Brand.accent)
                }
                .buttonStyle(.plain)
            } else {
                Text(row.value)
                    .textStyle(.bodyMD)
                    .foregroundStyle(row.isPlaceholder ? Color.Colors.Text.tertiary : Color.Colors.Text.primary)
            }
            if let action = row.action {
                Button(action: action.perform) {
                    Text(action.title)
                        .textStyle(.bodySMBold)
                        .foregroundStyle(Color.Colors.Brand.accent)
                }
                .buttonStyle(.plain)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.vertical, 14)
    }
}

extension MoreDetailsSection where Leading == EmptyView {
    init(rows: [MoreDetailsRow]) {
        self.init(rows: rows, leading: nil)
    }
}

extension MoreDetailsRow {
    /// A Website row showing the bare host, e.g. `southpearlstreet.com`.
    /// `nil` when `urlString` is missing or not a URL.
    static func website(_ urlString: String?) -> Self? {
        guard let urlString, let url = URL(string: urlString), let host = url.host() else { return nil }
        let display = host.hasPrefix("www.") ? String(host.dropFirst(4)) : host
        return .init(label: "Website", value: display, url: url)
    }
}

/// Fills a detail screen while it loads or after it fails.
struct DetailLoadState: View {
    let isLoading: Bool
    let errorMessage: String?
    let retry: () async -> Void

    var body: some View {
        VStack(spacing: Spacing.md) {
            if isLoading {
                ProgressView()
            } else if let errorMessage {
                Text(errorMessage)
                    .textStyle(.bodySM)
                    .foregroundStyle(Color.Colors.Text.tertiary)
                    .multilineTextAlignment(.center)
                Button("Try again") {
                    Task { await retry() }
                }
                .textStyle(.bodySMBold)
                .foregroundStyle(Color.Colors.Brand.accent)
            }
        }
        .padding(Spacing.xl)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Color.Colors.Backgrounds.primary.ignoresSafeArea(.all))
        .overlay(alignment: .topLeading) {
            BackButton()
                .padding(.horizontal, Spacing.xl)
        }
        .navigationBarHidden(true)
    }
}

#Preview {
    DetailScreen(coverSymbol: "basket") {
        Text("Header")
            .textStyle(.headingXL)
            .foregroundStyle(Color.Colors.Text.primary)
        SectionRule()
        MoreDetailsSection(rows: [
            .website("https://southpearlstreet.com"),
            .init(label: "Address", value: "S Pearl St, Denver, CO")
        ].compactMap(\.self))
    }
}
