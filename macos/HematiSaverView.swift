import AppKit
import CoreGraphics
import QuartzCore
import ScreenSaver

// MARK: - Embedded Hemati ASCII Art

private let defaultHematiArt = """
   ▄█    █▄       ▄████████   ▄▄▄▄███▄▄▄▄      ▄████████     ███      ▄█
  ███    ███     ███    ███ ▄██▀▀▀███▀▀▀██▄   ███    ███ ▀█████████▄ ███
  ███    ███     ███    █▀  ███   ███   ███   ███    ███    ▀███▀▀██ ███▌
 ▄███▄▄▄▄███▄▄  ▄███▄▄▄     ███   ███   ███   ███    ███     ███   ▀ ███▌
▀▀███▀▀▀▀███▀  ▀▀███▀▀▀     ███   ███   ███ ▀███████████     ███     ███▌
  ███    ███     ███    █▄  ███   ███   ███   ███    ███     ███     ███
  ███    ███     ███    ███ ███   ███   ███   ███    ███     ███     ███
  ███    █▀      ██████████  ▀█   ███   █▀    ███    █▀     ▄████▀   █▀
"""

// MARK: - Color & Easing Helpers

private struct RGB {
    var r: CGFloat
    var g: CGFloat
    var b: CGFloat

    init(_ r: CGFloat, _ g: CGFloat, _ b: CGFloat) {
        self.r = r; self.g = g; self.b = b
    }

    init(hex: String) {
        let s = hex.trimmingCharacters(in: .whitespacesAndNewlines).replacingOccurrences(of: "#", with: "")
        var val: UInt64 = 0
        Scanner(string: s).scanHexInt64(&val)
        self.r = CGFloat((val >> 16) & 0xFF) / 255.0
        self.g = CGFloat((val >> 8) & 0xFF) / 255.0
        self.b = CGFloat(val & 0xFF) / 255.0
    }

    var cgColor: CGColor { CGColor(srgbRed: r, green: g, blue: b, alpha: 1.0) }
    var nsColor: NSColor { NSColor(srgbRed: r, green: g, blue: b, alpha: 1.0) }
}

private func clamp01(_ v: Double) -> Double { max(0.0, min(1.0, v)) }

private func lerpRGB(_ a: RGB, _ b: RGB, _ t: Double) -> RGB {
    let k = CGFloat(clamp01(t))
    return RGB(a.r + (b.r - a.r) * k, a.g + (b.g - a.g) * k, a.b + (b.b - a.b) * k)
}

private func gradientRGB(_ stops: [RGB], _ t: Double) -> RGB {
    guard !stops.isEmpty else { return RGB(1, 1, 1) }
    if stops.count == 1 { return stops[0] }
    let u = clamp01(t) * Double(stops.count - 1)
    let i = Int(floor(u))
    if i >= stops.count - 1 { return stops[stops.count - 1] }
    return lerpRGB(stops[i], stops[i + 1], u - Double(i))
}

private func easeOutCubic(_ t: Double) -> Double {
    let u = 1.0 - clamp01(t)
    return 1.0 - u * u * u
}

private func easeInOutCubic(_ t: Double) -> Double {
    let x = clamp01(t)
    if x < 0.5 { return 4 * x * x * x }
    let u = -2 * x + 2
    return 1 - (u * u * u) / 2
}

private func easeOutBack(_ t: Double) -> Double {
    let c1 = 1.70158
    let c3 = c1 + 1.0
    let u = clamp01(t) - 1.0
    return 1.0 + c3 * u * u * u + c1 * u * u
}

// MARK: - Themes & Config

private struct HematiTheme {
    let id: String
    let name: String
    let background: RGB
    let dimText: RGB
    let primary: [RGB]
    let accent: RGB
    let highlight: RGB
    let useEffectPalettes: Bool
}

private let allThemes: [HematiTheme] = [
    HematiTheme(
        id: "hackerman", name: "Hackerman (Omarchy Theme)",
        background: RGB(hex: "#0B0C16"), dimText: RGB(hex: "#2D3450"),
        primary: [RGB(hex: "#82FB9C"), RGB(hex: "#50F7D4"), RGB(hex: "#7CF8F7"), RGB(hex: "#829DD4")],
        accent: RGB(hex: "#82FB9C"), highlight: RGB(hex: "#DDF7FF"), useEffectPalettes: false
    ),
    HematiTheme(
        id: "classic", name: "Omarchy Classic (Per-Effect Colors)",
        background: RGB(hex: "#000000"), dimText: RGB(hex: "#262A36"),
        primary: [RGB(hex: "#8A008A"), RGB(hex: "#00D1FF"), RGB(hex: "#FFFFFF")],
        accent: RGB(hex: "#00D1FF"), highlight: RGB(hex: "#FFFFFF"), useEffectPalettes: true
    ),
    HematiTheme(
        id: "oled-hackerman", name: "OLED Black + Hackerman",
        background: RGB(hex: "#000000"), dimText: RGB(hex: "#1D2630"),
        primary: [RGB(hex: "#50F872"), RGB(hex: "#50F7D4"), RGB(hex: "#7CF8F7"), RGB(hex: "#DDF7FF")],
        accent: RGB(hex: "#82FB9C"), highlight: RGB(hex: "#FFFFFF"), useEffectPalettes: false
    ),
    HematiTheme(
        id: "amber", name: "Amber Phosphor",
        background: RGB(hex: "#080604"), dimText: RGB(hex: "#3A2510"),
        primary: [RGB(hex: "#FF7B00"), RGB(hex: "#FFB000"), RGB(hex: "#FFE082")],
        accent: RGB(hex: "#FFB000"), highlight: RGB(hex: "#FFF4CC"), useEffectPalettes: false
    ),
    HematiTheme(
        id: "monochrome", name: "Monochrome Ice",
        background: RGB(hex: "#000000"), dimText: RGB(hex: "#2E3440"),
        primary: [RGB(hex: "#8FA3BF"), RGB(hex: "#D8E4F2"), RGB(hex: "#FFFFFF")],
        accent: RGB(hex: "#D8E4F2"), highlight: RGB(hex: "#FFFFFF"), useEffectPalettes: false
    ),
]

private let allEffectNames: [String] = [
    "beams", "matrix", "decrypt", "rain", "fireworks", "waves", "burn",
    "slide", "wipe", "blackhole", "spotlights", "scattered", "synthgrid", "rings"
]

private let effectDisplayNames: [String: String] = [
    "random": "Random (All Effects)",
    "beams": "Beams", "matrix": "Matrix", "decrypt": "Decrypt", "rain": "Rain",
    "fireworks": "Fireworks", "waves": "Waves", "burn": "Burn", "slide": "Slide",
    "wipe": "Wipe", "blackhole": "Blackhole", "spotlights": "Spotlights",
    "scattered": "Scattered", "synthgrid": "Synthgrid", "rings": "Rings"
]

private func effectGradient(_ name: String) -> [RGB] {
    switch name {
    case "beams":      return [RGB(hex: "#8A008A"), RGB(hex: "#00D1FF"), RGB(hex: "#FFFFFF")]
    case "matrix":     return [RGB(hex: "#008F11"), RGB(hex: "#00FF41"), RGB(hex: "#C8FFCE")]
    case "decrypt":    return [RGB(hex: "#376CFF"), RGB(hex: "#00D1FF"), RGB(hex: "#92F2E8")]
    case "rain":       return [RGB(hex: "#488BFF"), RGB(hex: "#57EAF7"), RGB(hex: "#B2E7DE")]
    case "fireworks":  return [RGB(hex: "#FFA15C"), RGB(hex: "#FF5E7E"), RGB(hex: "#44D492")]
    case "waves":      return [RGB(hex: "#0077FF"), RGB(hex: "#00E5FF"), RGB(hex: "#82FB9C")]
    case "burn":       return [RGB(hex: "#FF650D"), RGB(hex: "#FFB000"), RGB(hex: "#FFF75D")]
    case "slide":      return [RGB(hex: "#833AB4"), RGB(hex: "#FD1D1D"), RGB(hex: "#FCB045")]
    case "wipe":       return [RGB(hex: "#833AB4"), RGB(hex: "#FD1D1D"), RGB(hex: "#FCB045")]
    case "blackhole":  return [RGB(hex: "#9B5DE5"), RGB(hex: "#F15BB5"), RGB(hex: "#00F5D4")]
    case "spotlights": return [RGB(hex: "#AB48FF"), RGB(hex: "#E7B2B2"), RGB(hex: "#FFFEBD")]
    case "scattered":  return [RGB(hex: "#F8FFAE"), RGB(hex: "#43C6AC"), RGB(hex: "#50F7D4")]
    case "synthgrid":  return [RGB(hex: "#FF007F"), RGB(hex: "#B967FF"), RGB(hex: "#05FFA1")]
    case "rings":      return [RGB(hex: "#00D1FF"), RGB(hex: "#82FB9C"), RGB(hex: "#FFE066")]
    default:           return [RGB(hex: "#82FB9C"), RGB(hex: "#50F7D4"), RGB(hex: "#7CF8F7")]
    }
}

private struct HematiConfig {
    var effect: String = "random"
    var theme: String = "hackerman"
    var speed: Double = 1.0
    var showLabel: Bool = false

    static let defaultsDomain = "com.hemati.screensaver"

    static func load() -> HematiConfig {
        var cfg = HematiConfig()
        guard let d = ScreenSaverDefaults(forModuleWithName: defaultsDomain) else { return cfg }
        if let e = d.string(forKey: "Effect"), !e.isEmpty { cfg.effect = e }
        if let th = d.string(forKey: "Theme"), !th.isEmpty { cfg.theme = th }
        let sp = d.double(forKey: "Speed")
        if sp >= 0.3 && sp <= 3.0 { cfg.speed = sp }
        cfg.showLabel = d.bool(forKey: "ShowLabel")
        return cfg
    }

    func save() {
        guard let d = ScreenSaverDefaults(forModuleWithName: HematiConfig.defaultsDomain) else { return }
        d.set(effect, forKey: "Effect")
        d.set(theme, forKey: "Theme")
        d.set(speed, forKey: "Speed")
        d.set(showLabel, forKey: "ShowLabel")
        d.synchronize()
    }
}

// MARK: - Grid & CellBuffer

private struct Cell {
    var char: Character = " "
    var fg: RGB = RGB(1, 1, 1)
    var set: Bool = false
}

private final class CellBuffer {
    var cols: Int
    var rows: Int
    var cells: [Cell]

    init(cols: Int, rows: Int) {
        self.cols = max(1, cols)
        self.rows = max(1, rows)
        self.cells = Array(repeating: Cell(), count: self.cols * self.rows)
    }

    func clear() {
        for i in 0..<cells.count {
            cells[i].set = false
        }
    }

    func set(_ col: Int, _ row: Int, _ ch: Character, _ fg: RGB) {
        guard col >= 0, col < cols, row >= 0, row < rows, ch != " " else { return }
        cells[row * cols + col] = Cell(char: ch, fg: fg, set: true)
    }

    func fade(toward bg: RGB, alpha: Double) {
        let a = clamp01(alpha)
        for i in 0..<cells.count where cells[i].set {
            cells[i].fg = lerpRGB(bg, cells[i].fg, a)
        }
    }
}

private struct TargetGlyph {
    let char: Character
    let artCol: Int
    let artRow: Int
    let col: Int
    let row: Int
    let normX: Double
    let normY: Double
    let finalCol: RGB
}

private struct EffectContext {
    let cols: Int
    let rows: Int
    let artStartX: Int
    let artStartY: Int
    let artW: Int
    let artH: Int
    let glyphs: [TargetGlyph]
    let theme: HematiTheme
}

private protocol HematiEffect: AnyObject {
    var name: String { get }
    func setup(_ ctx: EffectContext)
    func update(dt: Double) -> Bool
    func render(into buf: CellBuffer)
}

// MARK: - 14 Signature Effects

private final class BeamsEffect: HematiEffect {
    let name = "beams"
    private struct Beam { var horiz: Bool; var index: Int; var pos: Double; var dir: Double; var speed: Double; var delay: Double }
    private var ctx: EffectContext!
    private var t = 0.0
    private var beams: [Beam] = []
    private var litAt: [Double] = []

    func setup(_ ctx: EffectContext) {
        self.ctx = ctx; t = 0
        litAt = Array(repeating: -1, count: ctx.glyphs.count)
        beams = []
        for r in 0..<ctx.artH {
            let odd = r % 2 == 1
            beams.append(Beam(
                horiz: true, index: ctx.artStartY + r,
                pos: odd ? Double(ctx.cols) + 6 : -6, dir: odd ? -1 : 1,
                speed: Double(ctx.cols) * Double.random(in: 0.72...1.07),
                delay: Double(r) * 0.14
            ))
        }
        for i in 0..<10 {
            let c = ctx.artStartX + Int(Double(i) / 9.0 * Double(max(1, ctx.artW - 1)))
            let odd = i % 2 == 1
            beams.append(Beam(
                horiz: false, index: c,
                pos: odd ? Double(ctx.rows) + 3 : -3, dir: odd ? -1 : 1,
                speed: Double(ctx.rows) * Double.random(in: 0.95...1.35),
                delay: 0.45 + Double(i) * 0.11
            ))
        }
    }

    func update(dt: Double) -> Bool {
        t += dt
        for i in 0..<beams.count {
            if t < beams[i].delay { continue }
            let prev = beams[i].pos
            beams[i].pos += beams[i].dir * beams[i].speed * dt
            let lo = min(prev, beams[i].pos) - 1.5
            let hi = max(prev, beams[i].pos) + 1.5
            for gi in 0..<ctx.glyphs.count where litAt[gi] < 0 {
                let g = ctx.glyphs[gi]
                if beams[i].horiz && g.row == beams[i].index && Double(g.col) >= lo && Double(g.col) <= hi {
                    litAt[gi] = t
                } else if !beams[i].horiz && abs(g.col - beams[i].index) <= 2 && Double(g.row) >= lo && Double(g.row) <= hi {
                    litAt[gi] = t
                }
            }
        }
        if t > 2.8 {
            for gi in 0..<litAt.count where litAt[gi] < 0 { litAt[gi] = t }
        }
        return t >= 4.1
    }

    func render(into buf: CellBuffer) {
        let trail = ctx.theme.useEffectPalettes
            ? [RGB(hex: "#FFFFFF"), RGB(hex: "#00D1FF"), RGB(hex: "#8A008A"), ctx.theme.background]
            : [ctx.theme.highlight, ctx.theme.accent, RGB(hex: "#376CFF"), ctx.theme.background]

        for (gi, g) in ctx.glyphs.enumerated() {
            if litAt[gi] < 0 {
                buf.set(g.col, g.row, g.char, lerpRGB(ctx.theme.background, ctx.theme.dimText, 0.25))
            } else {
                let age = t - litAt[gi]
                let fg: RGB
                if age < 0.22 { fg = lerpRGB(ctx.theme.highlight, ctx.theme.accent, age / 0.22) }
                else if age < 0.85 { fg = lerpRGB(ctx.theme.accent, g.finalCol, (age - 0.22) / 0.63) }
                else { fg = g.finalCol }
                buf.set(g.col, g.row, g.char, fg)
            }
        }
        for b in beams where t >= b.delay {
            for s in 0..<14 {
                let coord = Int((b.pos - b.dir * Double(s)).rounded())
                let c = gradientRGB(trail, Double(s) / 13.0)
                if b.horiz {
                    buf.set(coord, b.index, s < 3 ? "━" : "─", c)
                } else {
                    buf.set(b.index, coord, s < 3 ? "┃" : "│", c)
                }
            }
        }
    }
}

private final class MatrixEffect: HematiEffect {
    let name = "matrix"
    private struct Col { var y: Double; var speed: Double; var len: Int; var delay: Double; var glyphs: [Int]; var seed: Int }
    private let chars: [Character] = Array("0123456789ABCDEF@#$%&*+-=<>?/|\\")
    private var ctx: EffectContext!
    private var t = 0.0
    private var cols: [Col] = []
    private var lockedAt: [Double] = []

    func setup(_ ctx: EffectContext) {
        self.ctx = ctx; t = 0
        lockedAt = Array(repeating: -1, count: ctx.glyphs.count)
        cols = (0..<ctx.cols).map { _ in
            Col(y: -Double(Int.random(in: 0...max(4, ctx.rows / 2))),
                speed: Double(ctx.rows) * Double.random(in: 0.48...1.0),
                len: Int.random(in: 5...max(6, ctx.rows / 2)),
                delay: Double.random(in: 0...0.9),
                glyphs: [], seed: Int.random(in: 0..<10000))
        }
        for (gi, g) in ctx.glyphs.enumerated() where g.col >= 0 && g.col < ctx.cols {
            cols[g.col].glyphs.append(gi)
        }
    }

    func update(dt: Double) -> Bool {
        t += dt
        for c in 0..<cols.count {
            if t < cols[c].delay { continue }
            cols[c].y += cols[c].speed * dt
            if t < 2.3 && cols[c].y - Double(cols[c].len) > Double(ctx.rows) {
                cols[c].y = -Double(Int.random(in: 0...4))
            }
            if t >= 0.95 {
                for gi in cols[c].glyphs where lockedAt[gi] < 0 && cols[c].y >= Double(ctx.glyphs[gi].row) {
                    lockedAt[gi] = t
                }
            }
        }
        if t > 3.2 {
            for gi in 0..<lockedAt.count where lockedAt[gi] < 0 { lockedAt[gi] = t }
        }
        return t >= 4.6
    }

    func render(into buf: CellBuffer) {
        let isGreen = ctx.theme.useEffectPalettes || ctx.theme.id == "hackerman" || ctx.theme.id == "oled-hackerman"
        let head = isGreen ? RGB(hex: "#E0FFE8") : ctx.theme.highlight
        let mid = isGreen ? RGB(hex: "#50F872") : ctx.theme.accent
        let tail = isGreen ? RGB(hex: "#114D24") : lerpRGB(ctx.theme.background, ctx.theme.accent, 0.25)
        let rainFade = t > 2.9 ? 1.0 - clamp01((t - 2.9) / 1.2) : 1.0
        let tick = Int(t * 14)

        if rainFade > 0.01 {
            for (c, mc) in cols.enumerated() where t >= mc.delay {
                let h = Int(floor(mc.y))
                for s in 0..<mc.len {
                    let r = h - s
                    if r < 0 || r >= buf.rows { continue }
                    let frac = Double(s) / Double(max(1, mc.len - 1))
                    var col = s == 0 ? head : lerpRGB(mid, tail, frac)
                    col = lerpRGB(ctx.theme.background, col, rainFade)
                    let ch = chars[(mc.seed + r * 7 + tick / (1 + (c % 3))) % chars.count]
                    buf.set(c, r, ch, col)
                }
            }
        }
        for (gi, g) in ctx.glyphs.enumerated() where lockedAt[gi] >= 0 {
            let age = t - lockedAt[gi]
            let fg = age < 0.55 ? lerpRGB(head, g.finalCol, easeOutCubic(age / 0.55)) : g.finalCol
            buf.set(g.col, g.row, g.char, fg)
        }
    }
}

private final class DecryptEffect: HematiEffect {
    let name = "decrypt"
    private let runes: [Character] = Array("░▒▓█▄▀0123456789ABCDEF#$%&@*+=-<>?/")
    private var ctx: EffectContext!
    private var t = 0.0
    private var lockTimes: [Double] = []
    private var seeds: [Int] = []

    func setup(_ ctx: EffectContext) {
        self.ctx = ctx; t = 0
        lockTimes = ctx.glyphs.map { 1.0 + $0.normX * 0.7 + Double.random(in: 0...1.9) }
        seeds = ctx.glyphs.map { _ in Int.random(in: 0..<10000) }
    }

    func update(dt: Double) -> Bool { t += dt; return t >= 4.3 }

    func render(into buf: CellBuffer) {
        let cipherCol = ctx.theme.useEffectPalettes ? RGB(hex: "#7E8799") : RGB(hex: "#6A6E95")
        let step = Int(t * 22)
        let n = max(1, ctx.glyphs.count)
        for (i, g) in ctx.glyphs.enumerated() {
            if t < 0.45 && t < Double(i) / Double(n) * 0.42 { continue }
            let lt = lockTimes[i]
            if t < lt {
                let ch = runes[(seeds[i] + step) % runes.count]
                let fg = (lt - t < 0.16) ? lerpRGB(cipherCol, ctx.theme.accent, 1.0 - (lt - t) / 0.16) : cipherCol
                buf.set(g.col, g.row, ch, fg)
            } else {
                let age = t - lt
                let fg = age < 0.45 ? lerpRGB(ctx.theme.highlight, g.finalCol, easeOutCubic(age / 0.45)) : g.finalCol
                buf.set(g.col, g.row, g.char, fg)
            }
        }
    }
}

private final class RainEffect: HematiEffect {
    let name = "rain"
    private struct Drop { var delay: Double; var speed: Double; var y: Double; var landedAt: Double; var sym: Character; var col: RGB }
    private var ctx: EffectContext!
    private var t = 0.0
    private var drops: [Drop] = []
    private var duration = 4.0

    func setup(_ ctx: EffectContext) {
        self.ctx = ctx; t = 0
        let syms: [Character] = ["o", ".", ",", "|", ":", "*"]
        let pal = (!ctx.theme.useEffectPalettes && ctx.theme.id == "amber")
            ? [RGB(hex: "#FF7B00"), RGB(hex: "#FFB000"), RGB(hex: "#FFE082")]
            : [RGB(hex: "#0075DB"), RGB(hex: "#3F91D9"), RGB(hex: "#57EAF7"), RGB(hex: "#82FB9C"), RGB(hex: "#DDF7FF")]
        var maxEnd = 0.0
        drops = ctx.glyphs.map { g in
            let delay = Double(ctx.artH - 1 - g.artRow) * 0.14 + Double.random(in: 0...1.35)
            let speed = Double(ctx.rows) * Double.random(in: 0.55...1.0)
            maxEnd = max(maxEnd, delay + Double(g.row + 2) / speed)
            return Drop(delay: delay, speed: speed, y: -2, landedAt: -1,
                        sym: syms.randomElement()!, col: pal.randomElement()!)
        }
        duration = maxEnd + 0.7
    }

    func update(dt: Double) -> Bool {
        t += dt
        for i in 0..<drops.count {
            if t < drops[i].delay || drops[i].landedAt >= 0 { continue }
            drops[i].y += drops[i].speed * dt
            let ty = Double(ctx.glyphs[i].row)
            if drops[i].y >= ty { drops[i].y = ty; drops[i].landedAt = t }
        }
        return t >= duration
    }

    func render(into buf: CellBuffer) {
        for (i, d) in drops.enumerated() where t >= d.delay {
            let g = ctx.glyphs[i]
            if d.landedAt < 0 {
                let r = Int(d.y.rounded())
                buf.set(g.col, r, d.sym, d.col)
                buf.set(g.col, r - 1, "|", lerpRGB(ctx.theme.background, d.col, 0.35))
            } else {
                let age = t - d.landedAt
                let fg = age < 0.4 ? lerpRGB(ctx.theme.highlight, g.finalCol, easeOutCubic(age / 0.4)) : g.finalCol
                buf.set(g.col, g.row, g.char, fg)
            }
        }
    }
}

private final class FireworksEffect: HematiEffect {
    let name = "fireworks"
    private struct Shell {
        var launchAt: Double; var burstAt: Double; var ox: Double; var bx: Double; var by: Double
        var col: RGB; var glyphs: [Int]; var sx: [Double]; var sy: [Double]
    }
    private var ctx: EffectContext!
    private var t = 0.0
    private var shells: [Shell] = []
    private var duration = 4.5

    func setup(_ ctx: EffectContext) {
        self.ctx = ctx; t = 0
        let n = 6
        let cols = ctx.theme.id == "amber"
            ? [RGB(hex: "#FF7B00"), RGB(hex: "#FFB000"), RGB(hex: "#FFE082"), RGB(hex: "#FFF4CC")]
            : [RGB(hex: "#82FB9C"), RGB(hex: "#7CF8F7"), RGB(hex: "#FFA15C"), RGB(hex: "#FF5E7E"), RGB(hex: "#A4FFEC"), RGB(hex: "#86A7DF")]
        shells = (0..<n).map { s in
            let bx = Double(ctx.artStartX) + (Double(s) + 0.5) / Double(n) * Double(ctx.artW)
            let by = Double(ctx.artStartY) + Double(ctx.artH) * Double.random(in: 0.2...0.75)
            let launch = Double(s) * 0.34
            return Shell(launchAt: launch, burstAt: launch + 0.55,
                         ox: bx + Double.random(in: -5...5), bx: bx, by: by,
                         col: cols[s % cols.count], glyphs: [], sx: [], sy: [])
        }
        for (gi, g) in ctx.glyphs.enumerated() {
            let s = min(n - 1, Int(g.normX * Double(n)))
            let ang = Double.random(in: 0...(2 * .pi))
            let rad = Double.random(in: 4...14)
            shells[s].glyphs.append(gi)
            shells[s].sx.append(cos(ang) * rad)
            shells[s].sy.append(sin(ang) * rad * 0.55)
        }
        duration = Double(n - 1) * 0.34 + 0.55 + 1.85
    }

    func update(dt: Double) -> Bool { t += dt; return t >= duration }

    func render(into buf: CellBuffer) {
        let sparks: [Character] = ["*", "+", ".", "o", "░", "▒"]
        for sh in shells where t >= sh.launchAt {
            if t < sh.burstAt {
                let p = easeOutCubic((t - sh.launchAt) / (sh.burstAt - sh.launchAt))
                let x = Int((sh.ox + (sh.bx - sh.ox) * p).rounded())
                let y = Int((Double(buf.rows - 1) + (sh.by - Double(buf.rows - 1)) * p).rounded())
                buf.set(x, y, "█", ctx.theme.highlight)
                buf.set(x, y + 1, "│", sh.col)
                buf.set(x, y + 2, ":", lerpRGB(ctx.theme.background, sh.col, 0.45))
                continue
            }
            let after = t - sh.burstAt
            for (k, gi) in sh.glyphs.enumerated() {
                let g = ctx.glyphs[gi]
                if after < 0.52 {
                    let p = easeOutCubic(after / 0.52)
                    let x = Int((sh.bx + sh.sx[k] * p).rounded())
                    let y = Int((sh.by + sh.sy[k] * p).rounded())
                    buf.set(x, y, sparks[(gi + Int(after * 16)) % sparks.count], lerpRGB(ctx.theme.highlight, sh.col, p))
                } else if after < 1.67 {
                    let p = easeInOutCubic((after - 0.52) / 1.15)
                    let sx = sh.bx + sh.sx[k], sy = sh.by + sh.sy[k]
                    let x = Int((sx + (Double(g.col) - sx) * p).rounded())
                    let y = Int((sy + (Double(g.row) - sy) * p).rounded())
                    buf.set(x, y, p < 0.45 ? sparks[gi % sparks.count] : g.char, lerpRGB(sh.col, g.finalCol, p))
                } else {
                    buf.set(g.col, g.row, g.char, g.finalCol)
                }
            }
        }
    }
}

private final class WavesEffect: HematiEffect {
    let name = "waves"
    private var ctx: EffectContext!
    private var t = 0.0
    func setup(_ ctx: EffectContext) { self.ctx = ctx; t = 0 }
    func update(dt: Double) -> Bool { t += dt; return t >= 4.2 }
    func render(into buf: CellBuffer) {
        let waveCols = (!ctx.theme.useEffectPalettes && ctx.theme.id == "amber")
            ? ctx.theme.primary
            : [RGB(hex: "#376CFF"), RGB(hex: "#00D1FF"), RGB(hex: "#82FB9C"), RGB(hex: "#DDF7FF")]
        let amp = 3.6 * (1.0 - easeInOutCubic(clamp01((t - 1.4) / 2.4)))
        let appear = clamp01(t / 0.9)
        let settle = easeInOutCubic(clamp01((t - 2.2) / 1.8))
        for g in ctx.glyphs where g.normX <= appear * 1.15 {
            let ph = g.normX * 11.0 - t * 6.8 + g.normY * 1.4
            let row = Int((Double(g.row) + sin(ph) * amp).rounded())
            let fg = lerpRGB(gradientRGB(waveCols, (sin(ph) + 1.0) * 0.5), g.finalCol, settle)
            buf.set(g.col, row, g.char, fg)
        }
    }
}

private final class BurnEffect: HematiEffect {
    let name = "burn"
    private var ctx: EffectContext!
    private var t = 0.0
    private var igniteAt: [Double] = []
    func setup(_ ctx: EffectContext) {
        self.ctx = ctx; t = 0
        igniteAt = ctx.glyphs.map { g in
            let dx = (g.normX - 0.5) * 1.4, dy = (g.normY - 0.5) * 0.6
            return 0.25 + sqrt(dx * dx + dy * dy) * 1.35 + Double.random(in: 0...0.45)
        }
    }
    func update(dt: Double) -> Bool { t += dt; return t >= 4.4 }
    func render(into buf: CellBuffer) {
        let burnGrad = [RGB(hex: "#FFF75D"), RGB(hex: "#FE650D"), RGB(hex: "#B81D13"), RGB(hex: "#510100")]
        let smoke: [Character] = ["░", "▒", ".", "^"]
        for (i, g) in ctx.glyphs.enumerated() {
            let ig = igniteAt[i]
            if t < ig {
                buf.set(g.col, g.row, g.char, lerpRGB(ctx.theme.background, ctx.theme.dimText, 0.7))
                continue
            }
            let age = t - ig
            if age < 1.15 {
                buf.set(g.col, g.row, g.char, gradientRGB(burnGrad, age / 1.15))
                if age < 0.75 && i % 3 == 0 {
                    let sy = g.row - 1 - Int(age * 4.5)
                    let sx = g.col + Int(sin(t * 8 + Double(i)) * 1.2)
                    buf.set(sx, sy, smoke[(i + Int(t * 12)) % smoke.count], lerpRGB(RGB(hex: "#FE650D"), ctx.theme.background, age / 0.75))
                }
            } else if age < 2.1 {
                buf.set(g.col, g.row, g.char, lerpRGB(RGB(hex: "#FE650D"), g.finalCol, easeOutCubic((age - 1.15) / 0.95)))
            } else {
                buf.set(g.col, g.row, g.char, g.finalCol)
            }
        }
    }
}

private final class SlideEffect: HematiEffect {
    let name = "slide"
    private var ctx: EffectContext!
    private var t = 0.0
    func setup(_ ctx: EffectContext) { self.ctx = ctx; t = 0 }
    func update(dt: Double) -> Bool { t += dt; return t >= 3.2 }
    func render(into buf: CellBuffer) {
        for g in ctx.glyphs {
            let delay = Double(g.artRow) * 0.14
            if t < delay { continue }
            let p = easeOutCubic((t - delay) / 1.45)
            let startX = g.artRow % 2 == 1 ? Double(buf.cols + ctx.artW) : Double(-ctx.artW)
            let startCol = startX + Double(g.artCol)
            let col = Int((startCol + (Double(g.col) - startCol) * p).rounded())
            buf.set(col, g.row, g.char, lerpRGB(ctx.theme.accent, g.finalCol, p))
        }
    }
}

private final class WipeEffect: HematiEffect {
    let name = "wipe"
    private var ctx: EffectContext!
    private var t = 0.0
    func setup(_ ctx: EffectContext) { self.ctx = ctx; t = 0 }
    func update(dt: Double) -> Bool { t += dt; return t >= 3.4 }
    func render(into buf: CellBuffer) {
        let grad = ctx.theme.useEffectPalettes
            ? [ctx.theme.highlight, ctx.theme.accent, RGB(hex: "#833AB4"), RGB(hex: "#FD1D1D"), RGB(hex: "#FCB045")]
            : ([ctx.theme.highlight] + ctx.theme.primary)
        let front = easeInOutCubic(clamp01(t / 2.4)) * 1.45
        for g in ctx.glyphs {
            let delta = front - (g.normX * 0.8 + g.normY * 0.2)
            if delta <= 0 { continue }
            if delta < 0.35 {
                buf.set(g.col, g.row, g.char, gradientRGB(grad, delta / 0.35))
            } else {
                buf.set(g.col, g.row, g.char, lerpRGB(grad.last!, g.finalCol, clamp01((delta - 0.35) / 0.35)))
            }
        }
    }
}

private final class BlackholeEffect: HematiEffect {
    let name = "blackhole"
    private struct Pt { var angle: Double; var dist: Double; var spin: Double }
    private var ctx: EffectContext!
    private var t = 0.0
    private var pts: [Pt] = []
    private var cx = 0.0, cy = 0.0
    func setup(_ ctx: EffectContext) {
        self.ctx = ctx; t = 0
        cx = Double(ctx.cols) / 2.0; cy = Double(ctx.rows) / 2.0
        let maxR = min(Double(ctx.cols) * 0.42, Double(ctx.rows) * 0.85)
        pts = ctx.glyphs.map { _ in
            Pt(angle: Double.random(in: 0...(2 * .pi)),
               dist: maxR * Double.random(in: 0.45...1.0),
               spin: Double.random(in: 2.4...4.4))
        }
    }
    func update(dt: Double) -> Bool { t += dt; return t >= 4.3 }
    func render(into buf: CellBuffer) {
        let collapseDur = 1.9, expandDur = 1.9
        let vortex = ctx.theme.useEffectPalettes ? RGB(hex: "#9B5DE5") : ctx.theme.accent
        if t < collapseDur + 0.25 {
            let alpha = 1.0 - clamp01((t - collapseDur + 0.2) / 0.45)
            let r = 2.8 + sin(t * 10) * 0.4
            for a in 0..<24 {
                let th = Double(a) / 24.0 * 2 * .pi + t * 4.0
                buf.set(Int((cx + cos(th) * r * 2.0).rounded()), Int((cy + sin(th) * r).rounded()),
                        "░", lerpRGB(ctx.theme.background, vortex, alpha * 0.7))
            }
        }
        for (i, g) in ctx.glyphs.enumerated() {
            let pt = pts[i]
            if t < collapseDur {
                let p = easeInOutCubic(t / collapseDur)
                let r = pt.dist * (1.0 - p * 0.92)
                let ang = pt.angle + pt.spin * t * (1.0 + p * 1.4)
                let ch: Character = p < 0.4 ? "░" : (p < 0.75 ? "▒" : "▓")
                buf.set(Int((cx + cos(ang) * r).rounded()), Int((cy + sin(ang) * r * 0.48).rounded()),
                        ch, lerpRGB(vortex, ctx.theme.highlight, p))
            } else {
                let rawP = (t - collapseDur) / expandDur
                let p = rawP >= 1.0 ? 1.0 : easeOutBack(clamp01(rawP))
                let x = Int((cx + (Double(g.col) - cx) * p).rounded())
                let y = Int((cy + (Double(g.row) - cy) * p).rounded())
                buf.set(x, y, g.char, lerpRGB(ctx.theme.highlight, g.finalCol, easeOutCubic(clamp01(rawP))))
            }
        }
    }
}

private final class SpotlightsEffect: HematiEffect {
    let name = "spotlights"
    private struct Light { var fx, fy, px, py: Double }
    private var ctx: EffectContext!
    private var t = 0.0
    private var lights: [Light] = []
    func setup(_ ctx: EffectContext) {
        self.ctx = ctx; t = 0
        lights = [
            Light(fx: 1.4, fy: 1.9, px: Double.random(in: 0...6.28), py: Double.random(in: 0...6.28)),
            Light(fx: 1.8, fy: 1.3, px: Double.random(in: 0...6.28), py: Double.random(in: 0...6.28)),
            Light(fx: 1.1, fy: 2.2, px: Double.random(in: 0...6.28), py: Double.random(in: 0...6.28)),
        ]
    }
    func update(dt: Double) -> Bool { t += dt; return t >= 4.6 }
    func render(into buf: CellBuffer) {
        let expandP = easeInOutCubic(clamp01((t - 3.1) / 1.1))
        let cx = Double(ctx.artStartX) + Double(ctx.artW) / 2.0
        let cy = Double(ctx.artStartY) + Double(ctx.artH) / 2.0
        let pos = lights.map { l -> (Double, Double) in
            let sx = cx + sin(t * l.fx + l.px) * Double(ctx.artW) * 0.44
            let sy = cy + cos(t * l.fy + l.py) * Double(ctx.artH) * 0.55
            return (sx + (cx - sx) * expandP, sy + (cy - sy) * expandP)
        }
        let rad = 8.5 + expandP * Double(ctx.artW)
        for g in ctx.glyphs {
            var best = 0.0
            for (lx, ly) in pos {
                let d = hypot((Double(g.col) - lx) * 0.55, (Double(g.row) - ly) * 1.15)
                if d < rad { best = max(best, 1.0 - d / rad) }
            }
            let lit = max(max(0.14, easeOutCubic(best)), expandP)
            var fg = lerpRGB(ctx.theme.background, g.finalCol, lit)
            if best > 0.72 && expandP < 0.85 {
                fg = lerpRGB(fg, ctx.theme.highlight, (best - 0.72) * 0.7 * (1.0 - expandP))
            }
            buf.set(g.col, g.row, g.char, fg)
        }
    }
}

private final class ScatteredEffect: HematiEffect {
    let name = "scattered"
    private struct Pt { var sx, sy, cx, cy, delay, dur: Double }
    private var ctx: EffectContext!
    private var t = 0.0
    private var pts: [Pt] = []
    private var duration = 3.5
    func setup(_ ctx: EffectContext) {
        self.ctx = ctx; t = 0
        var maxEnd = 0.0
        pts = ctx.glyphs.map { g in
            let sx = Double.random(in: 0...Double(max(1, ctx.cols - 1)))
            let sy = Double.random(in: 0...Double(max(1, ctx.rows - 1)))
            let delay = Double.random(in: 0...0.85)
            let dur = Double.random(in: 1.45...2.4)
            maxEnd = max(maxEnd, delay + dur)
            return Pt(sx: sx, sy: sy,
                      cx: (sx + Double(g.col)) / 2 + Double.random(in: -8...8),
                      cy: (sy + Double(g.row)) / 2 + Double.random(in: -4...4),
                      delay: delay, dur: dur)
        }
        duration = maxEnd + 0.55
    }
    func update(dt: Double) -> Bool { t += dt; return t >= duration }
    func render(into buf: CellBuffer) {
        for (i, g) in ctx.glyphs.enumerated() {
            let pt = pts[i]
            let p = easeInOutCubic(clamp01((t - pt.delay) / pt.dur))
            let u = 1.0 - p
            let x = u * u * pt.sx + 2 * u * p * pt.cx + p * p * Double(g.col)
            let y = u * u * pt.sy + 2 * u * p * pt.cy + p * p * Double(g.row)
            buf.set(Int(x.rounded()), Int(y.rounded()), g.char, lerpRGB(ctx.theme.dimText, g.finalCol, easeOutCubic(p)))
        }
    }
}

private final class SynthgridEffect: HematiEffect {
    let name = "synthgrid"
    private var ctx: EffectContext!
    private var t = 0.0
    private var revealAt: [Double] = []
    func setup(_ ctx: EffectContext) {
        self.ctx = ctx; t = 0
        revealAt = ctx.glyphs.map { _ in 1.0 + Double.random(in: 0...1.85) }
    }
    func update(dt: Double) -> Bool { t += dt; return t >= 4.2 }
    func render(into buf: CellBuffer) {
        let c1 = ctx.theme.useEffectPalettes ? RGB(hex: "#FF007F") : ctx.theme.accent
        let c2 = ctx.theme.useEffectPalettes ? RGB(hex: "#05FFA1") : ctx.theme.dimText
        let drawP = easeOutCubic(clamp01(t / 1.1))
        let fadeP = 1.0 - easeInOutCubic(clamp01((t - 2.4) / 1.25))
        if fadeP > 0.01 {
            let stepX = max(6, buf.cols / 10), stepY = max(3, buf.rows / 6)
            let maxC = Int(Double(buf.cols) * drawP), maxR = Int(Double(buf.rows) * drawP)
            for r in stride(from: 0, to: buf.rows, by: stepY) {
                let col = lerpRGB(ctx.theme.background, lerpRGB(c1, c2, Double(r) / Double(max(1, buf.rows))), fadeP * 0.55)
                for c in 0..<maxC { buf.set(c, r, "─", col) }
            }
            for c in stride(from: 0, to: buf.cols, by: stepX) {
                let col = lerpRGB(ctx.theme.background, lerpRGB(c2, c1, Double(c) / Double(max(1, buf.cols))), fadeP * 0.55)
                for r in 0..<maxR { buf.set(c, r, r % stepY == 0 ? "┼" : "│", col) }
            }
        }
        for (i, g) in ctx.glyphs.enumerated() where t >= revealAt[i] {
            let age = t - revealAt[i]
            let fg = age < 0.45 ? lerpRGB(ctx.theme.highlight, g.finalCol, easeOutCubic(age / 0.45)) : g.finalCol
            buf.set(g.col, g.row, g.char, fg)
        }
    }
}

private final class RingsEffect: HematiEffect {
    let name = "rings"
    private var ctx: EffectContext!
    private var t = 0.0
    private var cx = 0.0, cy = 0.0, maxDist = 40.0
    func setup(_ ctx: EffectContext) {
        self.ctx = ctx; t = 0
        cx = Double(ctx.artStartX) + Double(ctx.artW) / 2.0
        cy = Double(ctx.artStartY) + Double(ctx.artH) / 2.0
        maxDist = hypot(Double(ctx.artW) * 0.55, Double(ctx.artH) * 1.2)
    }
    func update(dt: Double) -> Bool { t += dt; return t >= 4.0 }
    func render(into buf: CellBuffer) {
        let cols = ctx.theme.id == "amber"
            ? [RGB(hex: "#FFF4CC"), RGB(hex: "#FFB000"), RGB(hex: "#FF7B00")]
            : [ctx.theme.highlight, ctx.theme.accent, RGB(hex: "#7CF8F7"), RGB(hex: "#829DD4")]
        for k in 0..<3 {
            let rt = t - Double(k) * 0.55
            if rt < 0 || rt > 2.4 { continue }
            let rad = easeOutCubic(rt / 2.4) * maxDist * 1.25
            let col = lerpRGB(ctx.theme.background, cols[k % cols.count], (1.0 - rt / 2.4) * 0.65)
            let steps = max(48, Int(rad * 6))
            for s in 0..<steps {
                let th = Double(s) / Double(steps) * 2 * .pi
                buf.set(Int((cx + cos(th) * rad).rounded()), Int((cy + sin(th) * rad * 0.48).rounded()), "░", col)
            }
        }
        let waveR = easeOutCubic(clamp01(t / 2.6)) * maxDist * 1.15
        for g in ctx.glyphs {
            let dist = hypot(Double(g.col) - cx, (Double(g.row) - cy) * 2.08)
            if dist > waveR { continue }
            let edge = waveR - dist
            let fg = edge < 7.0 ? lerpRGB(ctx.theme.highlight, g.finalCol, edge / 7.0) : g.finalCol
            buf.set(g.col, g.row, g.char, fg)
        }
    }
}

private func makeEffect(_ name: String) -> HematiEffect {
    switch name {
    case "beams":      return BeamsEffect()
    case "matrix":     return MatrixEffect()
    case "decrypt":    return DecryptEffect()
    case "rain":       return RainEffect()
    case "fireworks":  return FireworksEffect()
    case "waves":      return WavesEffect()
    case "burn":       return BurnEffect()
    case "slide":      return SlideEffect()
    case "wipe":       return WipeEffect()
    case "blackhole":  return BlackholeEffect()
    case "spotlights": return SpotlightsEffect()
    case "scattered":  return ScatteredEffect()
    case "synthgrid":  return SynthgridEffect()
    case "rings":      return RingsEffect()
    default:           return BeamsEffect()
    }
}

// MARK: - Native macOS ScreenSaverView

@objc(HematiSaverView)
public final class HematiSaverView: ScreenSaverView {
    private enum Phase { case active, hold, fadeOut }

    private var config = HematiConfig.load()
    private var theme: HematiTheme = allThemes[0]
    private var artLines: [[Character]] = []
    private var artW = 73
    private var artH = 8

    private var cols = 120
    private var rows = 34
    private var cellW: CGFloat = 10
    private var cellH: CGFloat = 20
    private var offX: CGFloat = 0
    private var offY: CGFloat = 0
    private var artStartX = 0
    private var artStartY = 0

    private var buffer = CellBuffer(cols: 120, rows: 34)
    private var glyphs: [TargetGlyph] = []
    private var currentEffect: HematiEffect = BeamsEffect()
    private var phase: Phase = .active
    private var phaseTime = 0.0
    private var lastEffectIdx = -1
    private var lastFrameTime: CFTimeInterval = CACurrentMediaTime()

    private var configController: HematiConfigSheetController?

    public override var isFlipped: Bool { true }

    public override init?(frame: NSRect, isPreview: Bool) {
        super.init(frame: frame, isPreview: isPreview)
        commonInit()
    }

    public required init?(coder: NSCoder) {
        super.init(coder: coder)
        commonInit()
    }

    private func commonInit() {
        animationTimeInterval = 1.0 / 60.0
        loadArt()
        reloadConfig(restartEffect: true)
    }

    private func loadArt() {
        var raw = defaultHematiArt
        if let appSupport = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first {
            let custom = appSupport.appendingPathComponent("HematiScreensaver/screensaver.txt")
            if let text = try? String(contentsOf: custom, encoding: .utf8),
               !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
                raw = text
            }
        }
        let cleaned = raw.replacingOccurrences(of: "\r\n", with: "\n")
        let lines = cleaned.split(separator: "\n", omittingEmptySubsequences: false).map { Array($0) }
        artLines = lines
        artH = max(1, lines.count)
        artW = max(1, lines.map(\.count).max() ?? 73)
    }

    fileprivate func reloadConfig(restartEffect: Bool) {
        config = HematiConfig.load()
        theme = allThemes.first(where: { $0.id == config.theme }) ?? allThemes[0]
        recomputeLayout(size: bounds.size)
        if restartEffect {
            startNextEffect()
        } else {
            reinitCurrentEffect()
        }
        setNeedsDisplay(bounds)
    }

    public override func setFrameSize(_ newSize: NSSize) {
        super.setFrameSize(newSize)
        recomputeLayout(size: newSize)
        reinitCurrentEffect()
    }

    private func recomputeLayout(size: NSSize) {
        let w = max(CGFloat(16), size.width)
        let h = max(CGFloat(16), size.height)

        let targetCols = w < 360 ? CGFloat(artW + 4) : (CGFloat(artW) / 0.62)
        var cw = floor(w / targetCols)
        if cw < 1 { cw = 1 }
        var ch = cw * 2

        let minRows = w < 360 ? CGFloat(artH + 2) : CGFloat(artH + 4)
        while cw > 1 && floor(h / ch) < minRows {
            cw -= 1; ch = cw * 2
        }
        while cw > 1 && floor(w / cw) < CGFloat(artW + 2) {
            cw -= 1; ch = cw * 2
        }

        cellW = cw
        cellH = ch
        cols = max(artW, Int(floor(w / cw)))
        rows = max(artH, Int(floor(h / ch)))
        offX = max(0, floor((w - CGFloat(cols) * cw) / 2))
        offY = max(0, floor((h - CGFloat(rows) * ch) / 2))
        artStartX = max(0, (cols - artW) / 2)
        artStartY = max(0, (rows - artH) / 2)
        buffer = CellBuffer(cols: cols, rows: rows)
    }

    private func buildGlyphs(stops: [RGB]) {
        var result: [TargetGlyph] = []
        result.reserveCapacity(artW * artH)
        for (r, line) in artLines.enumerated() {
            for (c, ch) in line.enumerated() where ch != " " && ch != "\t" {
                let nx = artW > 1 ? Double(c) / Double(artW - 1) : 0
                let ny = artH > 1 ? Double(r) / Double(artH - 1) : 0
                let t = clamp01(nx * 0.78 + ny * 0.22)
                result.append(TargetGlyph(
                    char: ch, artCol: c, artRow: r,
                    col: artStartX + c, row: artStartY + r,
                    normX: nx, normY: ny, finalCol: gradientRGB(stops, t)
                ))
            }
        }
        glyphs = result
    }

    private func pickEffectName() -> String {
        let want = config.effect.lowercased()
        if allEffectNames.contains(want) { return want }
        var idx = Int.random(in: 0..<allEffectNames.count)
        if allEffectNames.count > 1 && idx == lastEffectIdx {
            idx = (idx + 1 + Int.random(in: 0..<(allEffectNames.count - 1))) % allEffectNames.count
        }
        lastEffectIdx = idx
        return allEffectNames[idx]
    }

    private func startNextEffect() {
        currentEffect = makeEffect(pickEffectName())
        reinitCurrentEffect()
        phase = .active
        phaseTime = 0
    }

    private func reinitCurrentEffect() {
        let stops = theme.useEffectPalettes ? effectGradient(currentEffect.name) : theme.primary
        buildGlyphs(stops: stops)
        let ctx = EffectContext(
            cols: cols, rows: rows, artStartX: artStartX, artStartY: artStartY,
            artW: artW, artH: artH, glyphs: glyphs, theme: theme
        )
        currentEffect.setup(ctx)
    }

    public override func animateOneFrame() {
        let now = CACurrentMediaTime()
        var dt = now - lastFrameTime
        lastFrameTime = now
        if dt <= 0 || dt > 0.1 { dt = 1.0 / 60.0 }

        buffer.clear()
        switch phase {
        case .active:
            let done = currentEffect.update(dt: dt * config.speed)
            currentEffect.render(into: buffer)
            if done { phase = .hold; phaseTime = 0 }
        case .hold:
            phaseTime += dt
            renderHoldShimmer(t: phaseTime)
            if phaseTime >= 3.2 { phase = .fadeOut; phaseTime = 0 }
        case .fadeOut:
            phaseTime += dt
            renderHoldShimmer(t: 3.2 + phaseTime)
            buffer.fade(toward: theme.background, alpha: 1.0 - easeInOutCubic(phaseTime / 0.65))
            if phaseTime >= 0.65 { startNextEffect() }
        }

        if config.showLabel && cols >= 40 && rows >= 16 {
            let label = Array(currentEffect.name)
            let startC = cols - label.count - 2
            let r = rows - 2
            let fg = lerpRGB(theme.background, theme.dimText, 0.9)
            for (i, ch) in label.enumerated() { buffer.set(startC + i, r, ch, fg) }
        }

        setNeedsDisplay(bounds)
    }

    private func renderHoldShimmer(t: Double) {
        let wavePos = (t * 0.55).truncatingRemainder(dividingBy: 1.8) - 0.4
        for g in glyphs {
            let d = abs(g.normX - wavePos)
            var fg = g.finalCol
            if d < 0.14 {
                fg = lerpRGB(fg, theme.highlight, (1.0 - d / 0.14) * 0.28)
            }
            buffer.set(g.col, g.row, g.char, fg)
        }
    }

    public override func draw(_ rect: NSRect) {
        guard let cg = NSGraphicsContext.current?.cgContext else { return }
        cg.setFillColor(theme.background.cgColor)
        cg.fill(bounds)

        cg.setShouldAntialias(false)
        let cw = cellW
        let ch = cellH
        let halfW = max(1, floor(cw / 2))
        let halfH = max(1, floor(ch / 2))

        let font = NSFont.monospacedSystemFont(ofSize: max(6, ch * 0.78), weight: .regular)
        var textCells: [(CGFloat, CGFloat, Character, RGB)] = []

        for r in 0..<buffer.rows {
            let y0 = offY + CGFloat(r) * ch
            let rowOff = r * buffer.cols
            for c in 0..<buffer.cols {
                let cell = buffer.cells[rowOff + c]
                if !cell.set { continue }
                let x0 = offX + CGFloat(c) * cw

                switch cell.char {
                case "█":
                    cg.setFillColor(cell.fg.cgColor)
                    cg.fill(CGRect(x: x0, y: y0, width: cw, height: ch))
                case "▀":
                    cg.setFillColor(cell.fg.cgColor)
                    cg.fill(CGRect(x: x0, y: y0, width: cw, height: halfH))
                case "▄":
                    cg.setFillColor(cell.fg.cgColor)
                    cg.fill(CGRect(x: x0, y: y0 + halfH, width: cw, height: ch - halfH))
                case "▌":
                    cg.setFillColor(cell.fg.cgColor)
                    cg.fill(CGRect(x: x0, y: y0, width: halfW, height: ch))
                case "▐":
                    cg.setFillColor(cell.fg.cgColor)
                    cg.fill(CGRect(x: x0 + halfW, y: y0, width: cw - halfW, height: ch))
                case "░":
                    cg.setFillColor(lerpRGB(theme.background, cell.fg, 0.28).cgColor)
                    cg.fill(CGRect(x: x0, y: y0, width: cw, height: ch))
                case "▒":
                    cg.setFillColor(lerpRGB(theme.background, cell.fg, 0.55).cgColor)
                    cg.fill(CGRect(x: x0, y: y0, width: cw, height: ch))
                case "▓":
                    cg.setFillColor(lerpRGB(theme.background, cell.fg, 0.80).cgColor)
                    cg.fill(CGRect(x: x0, y: y0, width: cw, height: ch))
                case "─":
                    let th = max(1, floor(ch / 10))
                    cg.setFillColor(cell.fg.cgColor)
                    cg.fill(CGRect(x: x0, y: y0 + floor((ch - th) / 2), width: cw, height: th))
                case "━":
                    let th = max(2, floor(ch / 5))
                    cg.setFillColor(cell.fg.cgColor)
                    cg.fill(CGRect(x: x0, y: y0 + floor((ch - th) / 2), width: cw, height: th))
                case "│":
                    let th = max(1, floor(cw / 6))
                    cg.setFillColor(cell.fg.cgColor)
                    cg.fill(CGRect(x: x0 + floor((cw - th) / 2), y: y0, width: th, height: ch))
                case "┃":
                    let th = max(2, floor(cw / 3))
                    cg.setFillColor(cell.fg.cgColor)
                    cg.fill(CGRect(x: x0 + floor((cw - th) / 2), y: y0, width: th, height: ch))
                case "┼":
                    let thH = max(1, floor(ch / 10)), thV = max(1, floor(cw / 6))
                    cg.setFillColor(cell.fg.cgColor)
                    cg.fill(CGRect(x: x0, y: y0 + floor((ch - thH) / 2), width: cw, height: thH))
                    cg.fill(CGRect(x: x0 + floor((cw - thV) / 2), y: y0, width: thV, height: ch))
                default:
                    if cw >= 5 {
                        textCells.append((x0, y0, cell.char, cell.fg))
                    } else {
                        cg.setFillColor(cell.fg.cgColor)
                        cg.fill(CGRect(x: x0, y: y0 + ch * 0.25, width: max(1, cw), height: max(1, ch * 0.5)))
                    }
                }
            }
        }

        if !textCells.isEmpty {
            cg.setShouldAntialias(true)
            for (x0, y0, chGlyph, fg) in textCells {
                let s = String(chGlyph) as NSString
                let attrs: [NSAttributedString.Key: Any] = [
                    .font: font,
                    .foregroundColor: fg.nsColor
                ]
                s.draw(at: NSPoint(x: x0 + cw * 0.1, y: y0 + ch * 0.05), withAttributes: attrs)
            }
        }
    }

    // MARK: - Options Sheet

    public override var hasConfigureSheet: Bool { true }

    public override var configureSheet: NSWindow? {
        if configController == nil {
            configController = HematiConfigSheetController(saverView: self)
        }
        configController?.syncFromDefaults()
        return configController?.window
    }
}

// MARK: - Native AppKit Configure Sheet

private final class HematiConfigSheetController: NSObject {
    weak var saverView: HematiSaverView?
    let window: NSPanel
    private let effectPopup = NSPopUpButton()
    private let themePopup = NSPopUpButton()
    private let speedPopup = NSPopUpButton()
    private let labelCheck = NSButton(checkboxWithTitle: "Show subtle effect name in bottom-right corner", target: nil, action: nil)
    private let effectKeys = ["random"] + allEffectNames
    private let speedValues = [0.65, 1.0, 1.45]

    init(saverView: HematiSaverView) {
        self.saverView = saverView
        self.window = NSPanel(
            contentRect: NSRect(x: 0, y: 0, width: 420, height: 260),
            styleMask: [.titled],
            backing: .buffered,
            defer: false
        )
        super.init()
        window.title = "Hemati Screensaver Options"
        buildUI()
    }

    private func buildUI() {
        guard let root = window.contentView else { return }

        func addLabel(_ text: String, frame: NSRect) {
            let lbl = NSTextField(labelWithString: text)
            lbl.frame = frame
            lbl.alignment = .right
            root.addSubview(lbl)
        }

        addLabel("Animation Effect:", frame: NSRect(x: 16, y: 208, width: 124, height: 22))
        effectPopup.frame = NSRect(x: 148, y: 204, width: 248, height: 26)
        for key in effectKeys { effectPopup.addItem(withTitle: effectDisplayNames[key] ?? key) }
        root.addSubview(effectPopup)

        addLabel("Color Theme:", frame: NSRect(x: 16, y: 168, width: 124, height: 22))
        themePopup.frame = NSRect(x: 148, y: 164, width: 248, height: 26)
        for th in allThemes { themePopup.addItem(withTitle: th.name) }
        root.addSubview(themePopup)

        addLabel("Animation Speed:", frame: NSRect(x: 16, y: 128, width: 124, height: 22))
        speedPopup.frame = NSRect(x: 148, y: 124, width: 248, height: 26)
        for title in ["Slow (Relaxed)", "Normal (Omarchy Default)", "Fast (Energetic)"] {
            speedPopup.addItem(withTitle: title)
        }
        root.addSubview(speedPopup)

        labelCheck.frame = NSRect(x: 148, y: 90, width: 260, height: 22)
        root.addSubview(labelCheck)

        let tip = NSTextField(wrappingLabelWithString: "Tip: Place a custom screensaver.txt in ~/Library/Application Support/HematiScreensaver/ to change the ASCII art.")
        tip.font = NSFont.systemFont(ofSize: 11)
        tip.textColor = .secondaryLabelColor
        tip.frame = NSRect(x: 24, y: 48, width: 372, height: 32)
        root.addSubview(tip)

        let cancelBtn = NSButton(title: "Cancel", target: self, action: #selector(onCancel))
        cancelBtn.frame = NSRect(x: 218, y: 12, width: 86, height: 28)
        cancelBtn.keyEquivalent = "\u{1b}"
        root.addSubview(cancelBtn)

        let okBtn = NSButton(title: "OK", target: self, action: #selector(onOK))
        okBtn.frame = NSRect(x: 310, y: 12, width: 86, height: 28)
        okBtn.keyEquivalent = "\r"
        root.addSubview(okBtn)
    }

    func syncFromDefaults() {
        let cfg = HematiConfig.load()
        if let idx = effectKeys.firstIndex(of: cfg.effect) { effectPopup.selectItem(at: idx) }
        if let idx = allThemes.firstIndex(where: { $0.id == cfg.theme }) { themePopup.selectItem(at: idx) }
        var speedIdx = 1
        for (i, v) in speedValues.enumerated() where abs(v - cfg.speed) < 0.15 { speedIdx = i }
        speedPopup.selectItem(at: speedIdx)
        labelCheck.state = cfg.showLabel ? .on : .off
    }

    @objc private func onOK() {
        var cfg = HematiConfig()
        let eIdx = max(0, effectPopup.indexOfSelectedItem)
        let tIdx = max(0, themePopup.indexOfSelectedItem)
        let sIdx = max(0, speedPopup.indexOfSelectedItem)
        cfg.effect = effectKeys[min(eIdx, effectKeys.count - 1)]
        cfg.theme = allThemes[min(tIdx, allThemes.count - 1)].id
        cfg.speed = speedValues[min(sIdx, speedValues.count - 1)]
        cfg.showLabel = (labelCheck.state == .on)
        cfg.save()
        saverView?.reloadConfig(restartEffect: true)
        closeSheet()
    }

    @objc private func onCancel() {
        closeSheet()
    }

    private func closeSheet() {
        if let parent = window.sheetParent {
            parent.endSheet(window)
        } else {
            window.orderOut(nil)
        }
    }
}
