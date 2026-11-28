#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
SRC_SVG="$REPO_ROOT/Icon.svg"
DST_PNG="$REPO_ROOT/Icon.png"

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/linn-icon.XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT

python3 - "$SRC_SVG" "$TMP_DIR/Icon.svg" <<'PY'
import sys

src, dst = sys.argv[1], sys.argv[2]
with open(src, "r", encoding="utf-8") as f:
    svg = f.read()

target = '<path fill="#050b17" d="M104 0h304c57 0 104 47 104 104v304c0 57-47 104-104 104H104C47 512 0 465 0 408V104C0 47 47 0 104 0Z"/>'
if target not in svg:
    raise SystemExit("Expected rounded background path not found in Icon.svg")

with open(dst, "w", encoding="utf-8") as f:
    f.write(svg.replace(target, '<rect width="512" height="512" fill="#050b17"/>', 1))
PY

qlmanage -t -s 1024 -o "$TMP_DIR" "$TMP_DIR/Icon.svg" >/dev/null 2>&1

swift - "$TMP_DIR/Icon.svg.png" "$DST_PNG" <<'SWIFT'
import Foundation
import CoreGraphics
import ImageIO
import UniformTypeIdentifiers

let args = CommandLine.arguments
let srcPath = args[1]
let dstPath = args[2]

guard let srcProvider = CGDataProvider(filename: srcPath),
      let srcImage = CGImage(pngDataProviderSource: srcProvider, decode: nil, shouldInterpolate: true, intent: .defaultIntent) else {
    fputs("Failed to load rendered PNG\n", stderr)
    exit(1)
}

let w = srcImage.width
let h = srcImage.height
let s = CGFloat(w) / 512.0

guard let colorSpace = CGColorSpace(name: CGColorSpace.sRGB),
      let ctx = CGContext(
        data: nil,
        width: w,
        height: h,
        bitsPerComponent: 8,
        bytesPerRow: 0,
        space: colorSpace,
        bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
      ) else {
    fputs("Failed to create sRGB CGContext\n", stderr)
    exit(1)
}

ctx.clear(CGRect(x: 0, y: 0, width: w, height: h))
ctx.setAllowsAntialiasing(true)
ctx.setShouldAntialias(true)

// Clip to the exact rounded-square silhouette from Icon.svg so corners stay transparent.
let path = CGMutablePath()
path.move(to: CGPoint(x: 104*s, y: 0*s))
path.addLine(to: CGPoint(x: 408*s, y: 0*s))
path.addCurve(to: CGPoint(x: 512*s, y: 104*s), control1: CGPoint(x: 465*s, y: 0*s), control2: CGPoint(x: 512*s, y: 47*s))
path.addLine(to: CGPoint(x: 512*s, y: 408*s))
path.addCurve(to: CGPoint(x: 408*s, y: 512*s), control1: CGPoint(x: 512*s, y: 465*s), control2: CGPoint(x: 465*s, y: 512*s))
path.addLine(to: CGPoint(x: 104*s, y: 512*s))
path.addCurve(to: CGPoint(x: 0*s, y: 408*s), control1: CGPoint(x: 47*s, y: 512*s), control2: CGPoint(x: 0*s, y: 465*s))
path.addLine(to: CGPoint(x: 0*s, y: 104*s))
path.addCurve(to: CGPoint(x: 104*s, y: 0*s), control1: CGPoint(x: 0*s, y: 47*s), control2: CGPoint(x: 47*s, y: 0*s))
path.closeSubpath()

ctx.addPath(path)
ctx.clip()
ctx.draw(srcImage, in: CGRect(x: 0, y: 0, width: w, height: h))

guard let outImage = ctx.makeImage(),
      let dest = CGImageDestinationCreateWithURL(URL(fileURLWithPath: dstPath) as CFURL, UTType.png.identifier as CFString, 1, nil) else {
    fputs("Failed to write output PNG\n", stderr)
    exit(1)
}
CGImageDestinationAddImage(dest, outImage, nil)
if !CGImageDestinationFinalize(dest) {
    fputs("Failed to finalize output PNG\n", stderr)
    exit(1)
}
SWIFT
