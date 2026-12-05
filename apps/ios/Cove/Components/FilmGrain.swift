//
//  FilmGrain.swift
//  Cove
//

import CoreImage
import CoreImage.CIFilterBuiltins
import SwiftUI

/// Fine colored noise for texturing photos, like Figma's multitone noise
/// effect. One random tile is made once and repeated, one noise dot per
/// screen pixel. Lay it over a photo at a low opacity.
struct FilmGrain: View {
    @Environment(\.displayScale) private var displayScale

    var body: some View {
        if let tile = Self.tile {
            Image(decorative: tile, scale: displayScale)
                .resizable(resizingMode: .tile)
                .allowsHitTesting(false)
                .accessibilityHidden(true)
        }
    }

    private static let tileSize = 256

    /// Random RGB at full alpha. CIRandomGenerator randomizes alpha too, so
    /// the color matrix pins it to 1.
    private static let tile: CGImage? = {
        let rect = CGRect(x: 0, y: 0, width: tileSize, height: tileSize)
        let opaque = CIFilter.colorMatrix()
        opaque.inputImage = CIFilter.randomGenerator().outputImage?.cropped(to: rect)
        opaque.aVector = CIVector(x: 0, y: 0, z: 0, w: 0)
        opaque.biasVector = CIVector(x: 0, y: 0, z: 0, w: 1)
        guard let output = opaque.outputImage else { return nil }
        return CIContext().createCGImage(output, from: rect)
    }()
}

#Preview {
    Image("HomeHeaderFallback")
        .resizable()
        .scaledToFill()
        .frame(width: 402, height: 208)
        .overlay { FilmGrain().opacity(0.15) }
        .clipped()
}
