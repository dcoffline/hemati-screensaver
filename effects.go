package main

import (
	"math"
	"math/rand"
)

type EffectContext struct {
	Cols      int
	Rows      int
	ArtStartX int
	ArtStartY int
	ArtW      int
	ArtH      int
	Glyphs    []TargetGlyph
	Theme     Theme
	Rng       *rand.Rand
}

type Effect interface {
	Name() string
	Init(ctx EffectContext)
	Update(dt float64) bool // returns true when animation reaches final completed state
	Render(buf *CellBuffer)
}

func NewEffectByName(name string) Effect {
	switch name {
	case "beams":
		return &beamsEffect{}
	case "matrix":
		return &matrixEffect{}
	case "decrypt":
		return &decryptEffect{}
	case "rain":
		return &rainEffect{}
	case "fireworks":
		return &fireworksEffect{}
	case "waves":
		return &wavesEffect{}
	case "burn":
		return &burnEffect{}
	case "slide":
		return &slideEffect{}
	case "wipe":
		return &wipeEffect{}
	case "blackhole":
		return &blackholeEffect{}
	case "spotlights":
		return &spotlightsEffect{}
	case "scattered":
		return &scatteredEffect{}
	case "synthgrid":
		return &synthgridEffect{}
	case "rings":
		return &ringsEffect{}
	default:
		return &beamsEffect{}
	}
}

func effectFinalGradient(name string) []Color {
	switch name {
	case "beams":
		return []Color{Hex("#8A008A"), Hex("#00D1FF"), Hex("#FFFFFF")}
	case "matrix":
		return []Color{Hex("#008F11"), Hex("#00FF41"), Hex("#C8FFCE")}
	case "decrypt":
		return []Color{Hex("#376CFF"), Hex("#00D1FF"), Hex("#92F2E8")}
	case "rain":
		return []Color{Hex("#488BFF"), Hex("#57EAF7"), Hex("#B2E7DE")}
	case "fireworks":
		return []Color{Hex("#FFA15C"), Hex("#FF5E7E"), Hex("#44D492")}
	case "waves":
		return []Color{Hex("#0077FF"), Hex("#00E5FF"), Hex("#82FB9C")}
	case "burn":
		return []Color{Hex("#FF650D"), Hex("#FFB000"), Hex("#FFF75D")}
	case "slide":
		return []Color{Hex("#833AB4"), Hex("#FD1D1D"), Hex("#FCB045")}
	case "wipe":
		return []Color{Hex("#833AB4"), Hex("#FD1D1D"), Hex("#FCB045")}
	case "blackhole":
		return []Color{Hex("#9B5DE5"), Hex("#F15BB5"), Hex("#00F5D4")}
	case "spotlights":
		return []Color{Hex("#AB48FF"), Hex("#E7B2B2"), Hex("#FFFEBD")}
	case "scattered":
		return []Color{Hex("#F8FFAE"), Hex("#43C6AC"), Hex("#50F7D4")}
	case "synthgrid":
		return []Color{Hex("#FF007F"), Hex("#B967FF"), Hex("#05FFA1")}
	case "rings":
		return []Color{Hex("#00D1FF"), Hex("#82FB9C"), Hex("#FFE066")}
	default:
		return []Color{Hex("#82FB9C"), Hex("#50F7D4"), Hex("#7CF8F7")}
	}
}

// ============================================================================
// 1. BEAMS — Sweeping horizontal & vertical light beams ignite the wordmark
// ============================================================================

type beamLine struct {
	horiz bool
	index int     // row or col
	pos   float64 // current head coordinate
	dir   float64 // +1 or -1
	speed float64
	delay float64
}

type beamsEffect struct {
	ctx      EffectContext
	t        float64
	beams    []beamLine
	litAt    []float64 // time each glyph was first struck
	duration float64
}

func (e *beamsEffect) Name() string { return "beams" }

func (e *beamsEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	e.litAt = make([]float64, len(ctx.Glyphs))
	for i := range e.litAt {
		e.litAt[i] = -1
	}
	e.beams = e.beams[:0]

	// Create sweeping horizontal beams across art rows + a few vertical accent beams.
	for r := 0; r < ctx.ArtH; r++ {
		dir := 1.0
		start := -6.0
		if r%2 == 1 {
			dir = -1.0
			start = float64(ctx.Cols) + 6.0
		}
		e.beams = append(e.beams, beamLine{
			horiz: true,
			index: ctx.ArtStartY + r,
			pos:   start,
			dir:   dir,
			speed: float64(ctx.Cols) * (0.72 + ctx.Rng.Float64()*0.35),
			delay: float64(r) * 0.14,
		})
	}
	numVert := 10
	for i := 0; i < numVert; i++ {
		c := ctx.ArtStartX + int(float64(i)/float64(numVert-1)*float64(ctx.ArtW-1))
		dir := 1.0
		start := -3.0
		if i%2 == 1 {
			dir = -1.0
			start = float64(ctx.Rows) + 3.0
		}
		e.beams = append(e.beams, beamLine{
			horiz: false,
			index: c,
			pos:   start,
			dir:   dir,
			speed: float64(ctx.Rows) * (0.95 + ctx.Rng.Float64()*0.4),
			delay: 0.45 + float64(i)*0.11,
		})
	}
	e.duration = 4.1
}

func (e *beamsEffect) Update(dt float64) bool {
	e.t += dt
	for i := range e.beams {
		b := &e.beams[i]
		if e.t < b.delay {
			continue
		}
		prev := b.pos
		b.pos += b.dir * b.speed * dt
		lo, hi := prev, b.pos
		if lo > hi {
			lo, hi = hi, lo
		}
		for gi, g := range e.ctx.Glyphs {
			if e.litAt[gi] >= 0 {
				continue
			}
			if b.horiz && g.Row == b.index && float64(g.Col) >= lo-1.5 && float64(g.Col) <= hi+1.5 {
				e.litAt[gi] = e.t
			} else if !b.horiz && absInt(g.Col-b.index) <= 2 && float64(g.Row) >= lo-1.5 && float64(g.Row) <= hi+1.5 {
				e.litAt[gi] = e.t
			}
		}
	}
	// Safety sweep so every glyph is illuminated well before end.
	if e.t > 2.8 {
		for gi := range e.litAt {
			if e.litAt[gi] < 0 {
				e.litAt[gi] = e.t
			}
		}
	}
	return e.t >= e.duration
}

func (e *beamsEffect) Render(buf *CellBuffer) {
	beamTrail := []Color{e.ctx.Theme.Highlight, e.ctx.Theme.Accent, Hex("#376CFF"), e.ctx.Theme.Background}
	if e.ctx.Theme.UseEffectPalettes {
		beamTrail = []Color{Hex("#FFFFFF"), Hex("#00D1FF"), Hex("#8A008A"), e.ctx.Theme.Background}
	}

	// Render dim unlit base ghost slightly for depth.
	for gi, g := range e.ctx.Glyphs {
		if e.litAt[gi] < 0 {
			buf.Set(g.Col, g.Row, g.Char, LerpColor(e.ctx.Theme.Background, e.ctx.Theme.DimText, 0.25))
		} else {
			age := e.t - e.litAt[gi]
			var fg Color
			if age < 0.22 {
				fg = LerpColor(e.ctx.Theme.Highlight, e.ctx.Theme.Accent, age/0.22)
			} else if age < 0.85 {
				fg = LerpColor(e.ctx.Theme.Accent, g.FinalCol, (age-0.22)/0.63)
			} else {
				fg = g.FinalCol
			}
			buf.Set(g.Col, g.Row, g.Char, fg)
		}
	}

	// Render active beams on top.
	const tailLen = 14
	for _, b := range e.beams {
		if e.t < b.delay {
			continue
		}
		for s := 0; s < tailLen; s++ {
			coord := int(math.Round(b.pos - b.dir*float64(s)))
			frac := float64(s) / float64(tailLen-1)
			c := Gradient(beamTrail, frac)
			if b.horiz {
				if coord >= 0 && coord < buf.Cols {
					ch := '─'
					if s == 0 {
						ch = '━'
					} else if s < 3 {
						ch = '━'
					}
					buf.Set(coord, b.index, ch, c)
				}
			} else {
				if coord >= 0 && coord < buf.Rows {
					ch := '│'
					if s < 3 {
						ch = '┃'
					}
					buf.Set(b.index, coord, ch, c)
				}
			}
		}
	}
}

// ============================================================================
// 2. MATRIX — Digital rain cascading down and locking into HEMATI
// ============================================================================

type matrixCol struct {
	y       float64
	speed   float64
	length  int
	delay   float64
	glyphs  []int // indices into ctx.Glyphs in this column
	seedOff int
}

type matrixEffect struct {
	ctx      EffectContext
	t        float64
	cols     []matrixCol
	lockedAt []float64
	duration float64
}

var matrixChars = []rune("0123456789ABCDEF@#$%&*+-=<>?/|\\")

func (e *matrixEffect) Name() string { return "matrix" }

func (e *matrixEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	e.cols = make([]matrixCol, ctx.Cols)
	e.lockedAt = make([]float64, len(ctx.Glyphs))
	for i := range e.lockedAt {
		e.lockedAt[i] = -1
	}
	for c := 0; c < ctx.Cols; c++ {
		e.cols[c] = matrixCol{
			y:       -float64(ctx.Rng.Intn(maxInt(4, ctx.Rows/2))),
			speed:   float64(ctx.Rows) * (0.48 + ctx.Rng.Float64()*0.52),
			length:  5 + ctx.Rng.Intn(maxInt(6, ctx.Rows/2)),
			delay:   ctx.Rng.Float64() * 0.9,
			seedOff: ctx.Rng.Intn(10000),
		}
	}
	for gi, g := range ctx.Glyphs {
		if g.Col >= 0 && g.Col < ctx.Cols {
			e.cols[g.Col].glyphs = append(e.cols[g.Col].glyphs, gi)
		}
	}
	e.duration = 4.6
}

func (e *matrixEffect) Update(dt float64) bool {
	e.t += dt
	for c := range e.cols {
		mc := &e.cols[c]
		if e.t < mc.delay {
			continue
		}
		mc.y += mc.speed * dt
		if e.t < 2.3 && mc.y-float64(mc.length) > float64(e.ctx.Rows) {
			mc.y = -float64(e.ctx.Rng.Intn(5))
		}
		if e.t >= 0.95 {
			for _, gi := range mc.glyphs {
				if e.lockedAt[gi] < 0 && mc.y >= float64(e.ctx.Glyphs[gi].Row) {
					e.lockedAt[gi] = e.t
				}
			}
		}
	}
	if e.t > 3.2 {
		for gi := range e.lockedAt {
			if e.lockedAt[gi] < 0 {
				e.lockedAt[gi] = e.t
			}
		}
	}
	return e.t >= e.duration
}

func (e *matrixEffect) Render(buf *CellBuffer) {
	headCol := Hex("#E0FFE8")
	midCol := Hex("#50F872")
	tailCol := Hex("#114D24")
	if !e.ctx.Theme.UseEffectPalettes && e.ctx.Theme.ID != "hackerman" && e.ctx.Theme.ID != "oled-hackerman" {
		headCol = e.ctx.Theme.Highlight
		midCol = e.ctx.Theme.Accent
		tailCol = LerpColor(e.ctx.Theme.Background, e.ctx.Theme.Accent, 0.25)
	}

	rainFade := 1.0
	if e.t > 2.9 {
		rainFade = 1.0 - clamp01((e.t-2.9)/1.2)
	}
	tick := int(e.t * 14)

	if rainFade > 0.01 {
		for c, mc := range e.cols {
			if e.t < mc.delay {
				continue
			}
			head := int(math.Floor(mc.y))
			for s := 0; s < mc.length; s++ {
				r := head - s
				if r < 0 || r >= buf.Rows {
					continue
				}
				frac := float64(s) / float64(maxInt(1, mc.length-1))
				var col Color
				if s == 0 {
					col = headCol
				} else {
					col = LerpColor(midCol, tailCol, frac)
				}
				col = LerpColor(e.ctx.Theme.Background, col, rainFade)
				ch := matrixChars[(mc.seedOff+r*7+tick/(1+(c%3)))%len(matrixChars)]
				buf.Set(c, r, ch, col)
			}
		}
	}

	// Render locked HEMATI blocks on top.
	for gi, g := range e.ctx.Glyphs {
		if e.lockedAt[gi] < 0 {
			continue
		}
		age := e.t - e.lockedAt[gi]
		fg := g.FinalCol
		if age < 0.55 {
			fg = LerpColor(headCol, g.FinalCol, easeOutCubic(age/0.55))
		}
		buf.Set(g.Col, g.Row, g.Char, fg)
	}
}

// ============================================================================
// 3. DECRYPT — Rapid cipher scrambling that locks into crisp HEMATI blocks
// ============================================================================

type decryptEffect struct {
	ctx        EffectContext
	t          float64
	lockTimes  []float64
	charSeeds  []int
	duration   float64
}

var cipherRunes = []rune("░▒▓█▄▀0123456789ABCDEF#$%&@*+=-<>?/")

func (e *decryptEffect) Name() string { return "decrypt" }

func (e *decryptEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	n := len(ctx.Glyphs)
	e.lockTimes = make([]float64, n)
	e.charSeeds = make([]int, n)
	for i, g := range ctx.Glyphs {
		// Slight left-to-right bias with heavy randomness so it feels cryptographic.
		e.lockTimes[i] = 1.0 + g.NormX*0.7 + ctx.Rng.Float64()*1.9
		e.charSeeds[i] = ctx.Rng.Intn(10000)
	}
	e.duration = 4.3
}

func (e *decryptEffect) Update(dt float64) bool {
	e.t += dt
	return e.t >= e.duration
}

func (e *decryptEffect) Render(buf *CellBuffer) {
	cipherCol := Hex("#6A6E95")
	flashCol := e.ctx.Theme.Highlight
	if e.ctx.Theme.UseEffectPalettes {
		cipherCol = Hex("#7E8799")
	}

	step := int(e.t * 22)
	for i, g := range e.ctx.Glyphs {
		lt := e.lockTimes[i]
		if e.t < 0.45 {
			// Typing in initial encrypted blocks.
			appearAt := float64(i) / float64(maxInt(1, len(e.ctx.Glyphs))) * 0.42
			if e.t < appearAt {
				continue
			}
		}
		if e.t < lt {
			ch := cipherRunes[(e.charSeeds[i]+step)%len(cipherRunes)]
			fg := cipherCol
			if lt-e.t < 0.16 {
				fg = LerpColor(cipherCol, e.ctx.Theme.Accent, 1.0-(lt-e.t)/0.16)
			}
			buf.Set(g.Col, g.Row, ch, fg)
		} else {
			age := e.t - lt
			fg := g.FinalCol
			if age < 0.45 {
				fg = LerpColor(flashCol, g.FinalCol, easeOutCubic(age/0.45))
			}
			buf.Set(g.Col, g.Row, g.Char, fg)
		}
	}
}

// ============================================================================
// 4. RAIN — Glowing droplets fall from the sky and form each HEMATI glyph
// ============================================================================

type rainDrop struct {
	delay    float64
	speed    float64
	y        float64
	landedAt float64
	sym      rune
	col      Color
}

type rainEffect struct {
	ctx      EffectContext
	t        float64
	drops    []rainDrop
	duration float64
}

func (e *rainEffect) Name() string { return "rain" }

func (e *rainEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	syms := []rune{'o', '.', ',', '|', ':', '*'}
	palette := []Color{Hex("#0075DB"), Hex("#3F91D9"), Hex("#57EAF7"), Hex("#82FB9C"), Hex("#DDF7FF")}
	if !ctx.Theme.UseEffectPalettes && ctx.Theme.ID == "amber" {
		palette = []Color{Hex("#FF7B00"), Hex("#FFB000"), Hex("#FFE082")}
	}
	e.drops = make([]rainDrop, len(ctx.Glyphs))
	maxEnd := 0.0
	for i, g := range ctx.Glyphs {
		// Bottom rows drop slightly earlier so the wordmark builds upward cleanly.
		rowBias := float64(ctx.ArtH-1-g.ArtRow) * 0.14
		delay := rowBias + ctx.Rng.Float64()*1.35
		speed := float64(ctx.Rows) * (0.55 + ctx.Rng.Float64()*0.45)
		travel := float64(g.Row+2) / speed
		if delay+travel > maxEnd {
			maxEnd = delay + travel
		}
		e.drops[i] = rainDrop{
			delay:    delay,
			speed:    speed,
			y:        -2,
			landedAt: -1,
			sym:      syms[ctx.Rng.Intn(len(syms))],
			col:      palette[ctx.Rng.Intn(len(palette))],
		}
	}
	e.duration = maxEnd + 0.7
}

func (e *rainEffect) Update(dt float64) bool {
	e.t += dt
	for i := range e.drops {
		d := &e.drops[i]
		if e.t < d.delay || d.landedAt >= 0 {
			continue
		}
		d.y += d.speed * dt
		targetY := float64(e.ctx.Glyphs[i].Row)
		if d.y >= targetY {
			d.y = targetY
			d.landedAt = e.t
		}
	}
	return e.t >= e.duration
}

func (e *rainEffect) Render(buf *CellBuffer) {
	for i, d := range e.drops {
		g := e.ctx.Glyphs[i]
		if e.t < d.delay {
			continue
		}
		if d.landedAt < 0 {
			r := int(math.Round(d.y))
			buf.Set(g.Col, r, d.sym, d.col)
			if r-1 >= 0 {
				buf.Set(g.Col, r-1, '|', LerpColor(e.ctx.Theme.Background, d.col, 0.35))
			}
		} else {
			age := e.t - d.landedAt
			fg := g.FinalCol
			if age < 0.4 {
				fg = LerpColor(e.ctx.Theme.Highlight, g.FinalCol, easeOutCubic(age/0.4))
			}
			buf.Set(g.Col, g.Row, g.Char, fg)
		}
	}
}

// ============================================================================
// 5. FIREWORKS — Shells launch, explode into sparks, and settle into HEMATI
// ============================================================================

type fwShell struct {
	launchAt float64
	burstAt  float64
	originX  float64
	burstX   float64
	burstY   float64
	color    Color
	glyphs   []int
	spreadX  []float64
	spreadY  []float64
}

type fireworksEffect struct {
	ctx      EffectContext
	t        float64
	shells   []fwShell
	duration float64
}

func (e *fireworksEffect) Name() string { return "fireworks" }

func (e *fireworksEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	numShells := 6
	colors := []Color{Hex("#82FB9C"), Hex("#7CF8F7"), Hex("#FFA15C"), Hex("#FF5E7E"), Hex("#A4FFEC"), Hex("#86A7DF")}
	if ctx.Theme.ID == "amber" {
		colors = []Color{Hex("#FF7B00"), Hex("#FFB000"), Hex("#FFE082"), Hex("#FFF4CC")}
	}

	e.shells = make([]fwShell, numShells)
	for s := 0; s < numShells; s++ {
		frac := (float64(s) + 0.5) / float64(numShells)
		bx := float64(ctx.ArtStartX) + frac*float64(ctx.ArtW)
		by := float64(ctx.ArtStartY) + float64(ctx.ArtH)*(0.2+ctx.Rng.Float64()*0.55)
		launch := float64(s) * 0.34
		e.shells[s] = fwShell{
			launchAt: launch,
			burstAt:  launch + 0.55,
			originX:  bx + (ctx.Rng.Float64()-0.5)*10,
			burstX:   bx,
			burstY:   by,
			color:    colors[s%len(colors)],
		}
	}

	// Assign each HEMATI glyph to its nearest shell horizontally.
	for gi, g := range ctx.Glyphs {
		s := int(g.NormX * float64(numShells))
		if s >= numShells {
			s = numShells - 1
		}
		sh := &e.shells[s]
		sh.glyphs = append(sh.glyphs, gi)
		angle := ctx.Rng.Float64() * 2 * math.Pi
		rad := 4.0 + ctx.Rng.Float64()*10.0
		sh.spreadX = append(sh.spreadX, math.Cos(angle)*rad)
		sh.spreadY = append(sh.spreadY, math.Sin(angle)*rad*0.55)
	}
	e.duration = float64(numShells-1)*0.34 + 0.55 + 1.85
}

func (e *fireworksEffect) Update(dt float64) bool {
	e.t += dt
	return e.t >= e.duration
}

func (e *fireworksEffect) Render(buf *CellBuffer) {
	sparkChars := []rune{'*', '+', '.', 'o', '░', '▒'}
	for _, sh := range e.shells {
		if e.t < sh.launchAt {
			continue
		}
		if e.t < sh.burstAt {
			p := easeOutCubic((e.t - sh.launchAt) / (sh.burstAt - sh.launchAt))
			x := sh.originX + (sh.burstX-sh.originX)*p
			y := float64(buf.Rows-1) + (sh.burstY-float64(buf.Rows-1))*p
			buf.Set(int(math.Round(x)), int(math.Round(y)), '█', e.ctx.Theme.Highlight)
			buf.Set(int(math.Round(x)), int(math.Round(y))+1, '│', sh.color)
			buf.Set(int(math.Round(x)), int(math.Round(y))+2, ':', LerpColor(e.ctx.Theme.Background, sh.color, 0.45))
			continue
		}

		after := e.t - sh.burstAt
		const burstDur = 0.52
		const settleDur = 1.15
		for k, gi := range sh.glyphs {
			g := e.ctx.Glyphs[gi]
			if after < burstDur {
				p := easeOutCubic(after / burstDur)
				x := sh.burstX + sh.spreadX[k]*p
				y := sh.burstY + sh.spreadY[k]*p
				c := LerpColor(e.ctx.Theme.Highlight, sh.color, p)
				ch := sparkChars[(gi+int(after*16))%len(sparkChars)]
				buf.Set(int(math.Round(x)), int(math.Round(y)), ch, c)
			} else if after < burstDur+settleDur {
				p := easeInOutCubic((after - burstDur) / settleDur)
				sx := sh.burstX + sh.spreadX[k]
				sy := sh.burstY + sh.spreadY[k]
				x := sx + (float64(g.Col)-sx)*p
				y := sy + (float64(g.Row)-sy)*p
				c := LerpColor(sh.color, g.FinalCol, p)
				ch := g.Char
				if p < 0.45 {
					ch = sparkChars[gi%len(sparkChars)]
				}
				buf.Set(int(math.Round(x)), int(math.Round(y)), ch, c)
			} else {
				buf.Set(g.Col, g.Row, g.Char, g.FinalCol)
			}
		}
	}
}

// ============================================================================
// 6. WAVES — Rolling sine-wave ripples dance across the Hemati wordmark
// ============================================================================

type wavesEffect struct {
	ctx      EffectContext
	t        float64
	duration float64
}

func (e *wavesEffect) Name() string { return "waves" }

func (e *wavesEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	e.duration = 4.2
}

func (e *wavesEffect) Update(dt float64) bool {
	e.t += dt
	return e.t >= e.duration
}

func (e *wavesEffect) Render(buf *CellBuffer) {
	waveCols := []Color{Hex("#376CFF"), Hex("#00D1FF"), Hex("#82FB9C"), Hex("#DDF7FF")}
	if !e.ctx.Theme.UseEffectPalettes && e.ctx.Theme.ID == "amber" {
		waveCols = e.ctx.Theme.Primary
	}
	amp := 3.6 * (1.0 - easeInOutCubic(clamp01((e.t-1.4)/2.4)))
	appear := clamp01(e.t / 0.9)
	for _, g := range e.ctx.Glyphs {
		if g.NormX > appear*1.15 {
			continue
		}
		phase := g.NormX*11.0 - e.t*6.8 + g.NormY*1.4
		dy := math.Sin(phase) * amp
		row := int(math.Round(float64(g.Row) + dy))
		waveIntensity := (math.Sin(phase) + 1.0) * 0.5
		cWave := Gradient(waveCols, waveIntensity)
		settle := easeInOutCubic(clamp01((e.t - 2.2) / 1.8))
		fg := LerpColor(cWave, g.FinalCol, settle)
		buf.Set(g.Col, row, g.Char, fg)
	}
}

// ============================================================================
// 7. BURN — Fiery embers consume and reforge the HEMATI wordmark
// ============================================================================

type burnEffect struct {
	ctx      EffectContext
	t        float64
	igniteAt []float64
	duration float64
}

func (e *burnEffect) Name() string { return "burn" }

func (e *burnEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	e.igniteAt = make([]float64, len(ctx.Glyphs))
	cx := 0.5
	cy := 0.5
	for i, g := range ctx.Glyphs {
		dx := (g.NormX - cx) * 1.4
		dy := (g.NormY - cy) * 0.6
		dist := math.Sqrt(dx*dx + dy*dy)
		e.igniteAt[i] = 0.25 + dist*1.35 + ctx.Rng.Float64()*0.45
	}
	e.duration = 4.4
}

func (e *burnEffect) Update(dt float64) bool {
	e.t += dt
	return e.t >= e.duration
}

func (e *burnEffect) Render(buf *CellBuffer) {
	burnGrad := []Color{Hex("#FFF75D"), Hex("#FE650D"), Hex("#B81D13"), Hex("#510100")}
	smokeChars := []rune{'░', '▒', '.', '^'}
	for i, g := range e.ctx.Glyphs {
		ig := e.igniteAt[i]
		if e.t < ig {
			buf.Set(g.Col, g.Row, g.Char, LerpColor(e.ctx.Theme.Background, e.ctx.Theme.DimText, 0.7))
			continue
		}
		age := e.t - ig
		if age < 1.15 {
			p := age / 1.15
			fg := Gradient(burnGrad, p)
			buf.Set(g.Col, g.Row, g.Char, fg)
			// Rising ember/smoke particle above burning blocks.
			if age < 0.75 && i%3 == 0 {
				sy := g.Row - 1 - int(age*4.5)
				sx := g.Col + int(math.Sin(e.t*8+float64(i))*1.2)
				sc := LerpColor(Hex("#FE650D"), e.ctx.Theme.Background, age/0.75)
				buf.Set(sx, sy, smokeChars[(i+int(e.t*12))%len(smokeChars)], sc)
			}
		} else if age < 2.1 {
			p := easeOutCubic((age - 1.15) / 0.95)
			fg := LerpColor(Hex("#FE650D"), g.FinalCol, p)
			buf.Set(g.Col, g.Row, g.Char, fg)
		} else {
			buf.Set(g.Col, g.Row, g.Char, g.FinalCol)
		}
	}
}

// ============================================================================
// 8. SLIDE — Alternating rows glide in smoothly from opposite screen edges
// ============================================================================

type slideEffect struct {
	ctx      EffectContext
	t        float64
	duration float64
}

func (e *slideEffect) Name() string { return "slide" }

func (e *slideEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	e.duration = 3.2
}

func (e *slideEffect) Update(dt float64) bool {
	e.t += dt
	return e.t >= e.duration
}

func (e *slideEffect) Render(buf *CellBuffer) {
	for _, g := range e.ctx.Glyphs {
		delay := float64(g.ArtRow) * 0.14
		p := easeOutCubic((e.t - delay) / 1.45)
		if e.t < delay {
			continue
		}
		startX := float64(-e.ctx.ArtW)
		if g.ArtRow%2 == 1 {
			startX = float64(buf.Cols + e.ctx.ArtW)
		}
		// Offset relative to art row start.
		startCol := startX + float64(g.ArtCol)
		col := int(math.Round(startCol + (float64(g.Col)-startCol)*p))
		fg := LerpColor(e.ctx.Theme.Accent, g.FinalCol, p)
		buf.Set(col, g.Row, g.Char, fg)
	}
}

// ============================================================================
// 9. WIPE — Sleek diagonal color gradient sweep across the wordmark
// ============================================================================

type wipeEffect struct {
	ctx      EffectContext
	t        float64
	duration float64
}

func (e *wipeEffect) Name() string { return "wipe" }

func (e *wipeEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	e.duration = 3.4
}

func (e *wipeEffect) Update(dt float64) bool {
	e.t += dt
	return e.t >= e.duration
}

func (e *wipeEffect) Render(buf *CellBuffer) {
	wipeGrad := []Color{e.ctx.Theme.Highlight, e.ctx.Theme.Accent, Hex("#833AB4"), Hex("#FD1D1D"), Hex("#FCB045")}
	if !e.ctx.Theme.UseEffectPalettes {
		wipeGrad = append([]Color{e.ctx.Theme.Highlight}, e.ctx.Theme.Primary...)
	}
	front := easeInOutCubic(clamp01(e.t/2.4)) * 1.45
	for _, g := range e.ctx.Glyphs {
		diag := g.NormX*0.8 + g.NormY*0.2
		delta := front - diag
		if delta <= 0 {
			continue
		}
		if delta < 0.35 {
			p := delta / 0.35
			fg := Gradient(wipeGrad, p)
			buf.Set(g.Col, g.Row, g.Char, fg)
		} else {
			p := clamp01((delta - 0.35) / 0.35)
			fg := LerpColor(wipeGrad[len(wipeGrad)-1], g.FinalCol, p)
			buf.Set(g.Col, g.Row, g.Char, fg)
		}
	}
}

// ============================================================================
// 10. BLACKHOLE — Vortex pull into center, then radiant supernova expansion
// ============================================================================

type bhParticle struct {
	angle     float64
	startDist float64
	spinRate  float64
}

type blackholeEffect struct {
	ctx       EffectContext
	t         float64
	particles []bhParticle
	cx, cy    float64
	duration  float64
}

func (e *blackholeEffect) Name() string { return "blackhole" }

func (e *blackholeEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	e.cx = float64(ctx.Cols) / 2.0
	e.cy = float64(ctx.Rows) / 2.0
	e.particles = make([]bhParticle, len(ctx.Glyphs))
	maxR := math.Min(float64(ctx.Cols)*0.42, float64(ctx.Rows)*0.85)
	for i := range ctx.Glyphs {
		e.particles[i] = bhParticle{
			angle:     ctx.Rng.Float64() * 2 * math.Pi,
			startDist: maxR * (0.45 + ctx.Rng.Float64()*0.55),
			spinRate:  2.4 + ctx.Rng.Float64()*2.0,
		}
	}
	e.duration = 4.3
}

func (e *blackholeEffect) Update(dt float64) bool {
	e.t += dt
	return e.t >= e.duration
}

func (e *blackholeEffect) Render(buf *CellBuffer) {
	const collapseDur = 1.9
	const expandDur = 1.9
	vortexCol := Hex("#9B5DE5")
	coreCol := e.ctx.Theme.Highlight
	if !e.ctx.Theme.UseEffectPalettes {
		vortexCol = e.ctx.Theme.Accent
	}

	// Render subtle swirling event horizon ring during collapse.
	if e.t < collapseDur+0.25 {
		ringAlpha := 1.0 - clamp01((e.t-collapseDur+0.2)/0.45)
		ringR := 2.8 + math.Sin(e.t*10)*0.4
		for a := 0; a < 24; a++ {
			th := float64(a)/24.0*2*math.Pi + e.t*4.0
			rx := int(math.Round(e.cx + math.Cos(th)*ringR*2.0))
			ry := int(math.Round(e.cy + math.Sin(th)*ringR))
			buf.Set(rx, ry, '░', LerpColor(e.ctx.Theme.Background, vortexCol, ringAlpha*0.7))
		}
	}

	for i, g := range e.ctx.Glyphs {
		pt := e.particles[i]
		if e.t < collapseDur {
			p := easeInOutCubic(e.t / collapseDur)
			r := pt.startDist * (1.0 - p*0.92)
			ang := pt.angle + pt.spinRate*e.t*(1.0+p*1.4)
			x := e.cx + math.Cos(ang)*r
			y := e.cy + math.Sin(ang)*r*0.48
			fg := LerpColor(vortexCol, coreCol, p)
			ch := '▓'
			if p < 0.4 {
				ch = '░'
			} else if p < 0.75 {
				ch = '▒'
			}
			buf.Set(int(math.Round(x)), int(math.Round(y)), ch, fg)
		} else {
			p := easeOutBack(clamp01((e.t - collapseDur) / expandDur))
			// Clamp overshoot gently for crisp finish.
			if e.t-collapseDur >= expandDur {
				p = 1.0
			}
			x := e.cx + (float64(g.Col)-e.cx)*p
			y := e.cy + (float64(g.Row)-e.cy)*p
			cp := clamp01((e.t - collapseDur) / expandDur)
			fg := LerpColor(coreCol, g.FinalCol, easeOutCubic(cp))
			buf.Set(int(math.Round(x)), int(math.Round(y)), g.Char, fg)
		}
	}
}

// ============================================================================
// 11. SPOTLIGHTS — Roaming beams illuminate the wordmark before converging
// ============================================================================

type spotlight struct {
	freqX, freqY   float64
	phaseX, phaseY float64
}

type spotlightsEffect struct {
	ctx      EffectContext
	t        float64
	lights   []spotlight
	duration float64
}

func (e *spotlightsEffect) Name() string { return "spotlights" }

func (e *spotlightsEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	e.lights = []spotlight{
		{freqX: 1.4, freqY: 1.9, phaseX: ctx.Rng.Float64() * 6.28, phaseY: ctx.Rng.Float64() * 6.28},
		{freqX: 1.8, freqY: 1.3, phaseX: ctx.Rng.Float64() * 6.28, phaseY: ctx.Rng.Float64() * 6.28},
		{freqX: 1.1, freqY: 2.2, phaseX: ctx.Rng.Float64() * 6.28, phaseY: ctx.Rng.Float64() * 6.28},
	}
	e.duration = 4.6
}

func (e *spotlightsEffect) Update(dt float64) bool {
	e.t += dt
	return e.t >= e.duration
}

func (e *spotlightsEffect) Render(buf *CellBuffer) {
	searchDur := 3.1
	expandP := easeInOutCubic(clamp01((e.t - searchDur) / 1.1))
	cx := float64(e.ctx.ArtStartX) + float64(e.ctx.ArtW)/2.0
	cy := float64(e.ctx.ArtStartY) + float64(e.ctx.ArtH)/2.0

	lx := make([]float64, len(e.lights))
	ly := make([]float64, len(e.lights))
	for i, l := range e.lights {
		sx := cx + math.Sin(e.t*l.freqX+l.phaseX)*float64(e.ctx.ArtW)*0.44
		sy := cy + math.Cos(e.t*l.freqY+l.phaseY)*float64(e.ctx.ArtH)*0.55
		lx[i] = sx + (cx-sx)*expandP
		ly[i] = sy + (cy-sy)*expandP
	}

	radius := 8.5 + expandP*float64(e.ctx.ArtW)
	for _, g := range e.ctx.Glyphs {
		best := 0.0
		for i := range e.lights {
			dx := (float64(g.Col) - lx[i]) * 0.55
			dy := (float64(g.Row) - ly[i]) * 1.15
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist < radius {
				b := 1.0 - dist/radius
				if b > best {
					best = b
				}
			}
		}
		// Faint ambient outline so dark unlit areas stay atmospheric.
		lit := math.Max(0.14, easeOutCubic(best))
		lit = math.Max(lit, expandP)
		fg := LerpColor(e.ctx.Theme.Background, g.FinalCol, lit)
		if best > 0.72 && expandP < 0.85 {
			fg = LerpColor(fg, e.ctx.Theme.Highlight, (best-0.72)*0.7*(1-expandP))
		}
		buf.Set(g.Col, g.Row, g.Char, fg)
	}
}

// ============================================================================
// 12. SCATTERED — Blocks begin scattered across the canvas and glide home
// ============================================================================

type scatterPt struct {
	sx, sy float64
	cx, cy float64 // quadratic bezier control point
	delay  float64
	dur    float64
}

type scatteredEffect struct {
	ctx      EffectContext
	t        float64
	pts      []scatterPt
	duration float64
}

func (e *scatteredEffect) Name() string { return "scattered" }

func (e *scatteredEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	e.pts = make([]scatterPt, len(ctx.Glyphs))
	maxEnd := 0.0
	for i, g := range ctx.Glyphs {
		sx := ctx.Rng.Float64() * float64(maxInt(1, ctx.Cols-1))
		sy := ctx.Rng.Float64() * float64(maxInt(1, ctx.Rows-1))
		midX := (sx+float64(g.Col))/2 + (ctx.Rng.Float64()-0.5)*16
		midY := (sy+float64(g.Row))/2 + (ctx.Rng.Float64()-0.5)*8
		delay := ctx.Rng.Float64() * 0.85
		dur := 1.45 + ctx.Rng.Float64()*0.95
		if delay+dur > maxEnd {
			maxEnd = delay + dur
		}
		e.pts[i] = scatterPt{sx: sx, sy: sy, cx: midX, cy: midY, delay: delay, dur: dur}
	}
	e.duration = maxEnd + 0.55
}

func (e *scatteredEffect) Update(dt float64) bool {
	e.t += dt
	return e.t >= e.duration
}

func (e *scatteredEffect) Render(buf *CellBuffer) {
	for i, g := range e.ctx.Glyphs {
		pt := e.pts[i]
		p := easeInOutCubic(clamp01((e.t - pt.delay) / pt.dur))
		u := 1.0 - p
		// Quadratic Bezier interpolation for graceful sweeping arcs.
		x := u*u*pt.sx + 2*u*p*pt.cx + p*p*float64(g.Col)
		y := u*u*pt.sy + 2*u*p*pt.cy + p*p*float64(g.Row)
		fg := LerpColor(e.ctx.Theme.DimText, g.FinalCol, easeOutCubic(p))
		buf.Set(int(math.Round(x)), int(math.Round(y)), g.Char, fg)
	}
}

// ============================================================================
// 13. SYNTHGRID — Retro neon grid draws across screen then melts into HEMATI
// ============================================================================

type synthgridEffect struct {
	ctx       EffectContext
	t         float64
	revealAt  []float64
	duration  float64
}

func (e *synthgridEffect) Name() string { return "synthgrid" }

func (e *synthgridEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	e.revealAt = make([]float64, len(ctx.Glyphs))
	for i := range ctx.Glyphs {
		e.revealAt[i] = 1.0 + ctx.Rng.Float64()*1.85
	}
	e.duration = 4.2
}

func (e *synthgridEffect) Update(dt float64) bool {
	e.t += dt
	return e.t >= e.duration
}

func (e *synthgridEffect) Render(buf *CellBuffer) {
	gridCol := Hex("#FF007F")
	gridCol2 := Hex("#05FFA1")
	if !e.ctx.Theme.UseEffectPalettes {
		gridCol = e.ctx.Theme.Accent
		gridCol2 = e.ctx.Theme.DimText
	}

	// Draw retro grid lines expanding from edges, then dissolving.
	drawP := easeOutCubic(clamp01(e.t / 1.1))
	fadeP := 1.0 - easeInOutCubic(clamp01((e.t-2.4)/1.25))
	if fadeP > 0.01 {
		stepX := maxInt(6, buf.Cols/10)
		stepY := maxInt(3, buf.Rows/6)
		maxCol := int(float64(buf.Cols) * drawP)
		maxRow := int(float64(buf.Rows) * drawP)
		for r := 0; r < buf.Rows; r += stepY {
			cLine := LerpColor(e.ctx.Theme.Background, LerpColor(gridCol, gridCol2, float64(r)/float64(maxInt(1, buf.Rows))), fadeP*0.55)
			for c := 0; c < maxCol; c++ {
				buf.Set(c, r, '─', cLine)
			}
		}
		for c := 0; c < buf.Cols; c += stepX {
			cLine := LerpColor(e.ctx.Theme.Background, LerpColor(gridCol2, gridCol, float64(c)/float64(maxInt(1, buf.Cols))), fadeP*0.55)
			for r := 0; r < maxRow; r++ {
				ch := '│'
				if r%stepY == 0 {
					ch = '┼'
				}
				buf.Set(c, r, ch, cLine)
			}
		}
	}

	// Materialize HEMATI glyphs out of the grid.
	for i, g := range e.ctx.Glyphs {
		ra := e.revealAt[i]
		if e.t < ra {
			continue
		}
		age := e.t - ra
		fg := g.FinalCol
		if age < 0.45 {
			fg = LerpColor(e.ctx.Theme.Highlight, g.FinalCol, easeOutCubic(age/0.45))
		}
		buf.Set(g.Col, g.Row, g.Char, fg)
	}
}

// ============================================================================
// 14. RINGS — Concentric expanding energy rings reveal HEMATI from the center
// ============================================================================

type ringsEffect struct {
	ctx      EffectContext
	t        float64
	cx, cy   float64
	maxDist  float64
	duration float64
}

func (e *ringsEffect) Name() string { return "rings" }

func (e *ringsEffect) Init(ctx EffectContext) {
	e.ctx = ctx
	e.t = 0
	e.cx = float64(ctx.ArtStartX) + float64(ctx.ArtW)/2.0
	e.cy = float64(ctx.ArtStartY) + float64(ctx.ArtH)/2.0
	e.maxDist = math.Sqrt(math.Pow(float64(ctx.ArtW)*0.55, 2) + math.Pow(float64(ctx.ArtH)*1.2, 2))
	e.duration = 4.0
}

func (e *ringsEffect) Update(dt float64) bool {
	e.t += dt
	return e.t >= e.duration
}

func (e *ringsEffect) Render(buf *CellBuffer) {
	ringCols := []Color{e.ctx.Theme.Highlight, e.ctx.Theme.Accent, Hex("#7CF8F7"), Hex("#829DD4")}
	if e.ctx.Theme.ID == "amber" {
		ringCols = []Color{Hex("#FFF4CC"), Hex("#FFB000"), Hex("#FF7B00")}
	}
	// Draw 3 pulsing concentric rings across the canvas.
	for k := 0; k < 3; k++ {
		rt := e.t - float64(k)*0.55
		if rt < 0 || rt > 2.4 {
			continue
		}
		rad := easeOutCubic(rt/2.4) * (e.maxDist * 1.25)
		alpha := (1.0 - rt/2.4) * 0.65
		col := LerpColor(e.ctx.Theme.Background, ringCols[k%len(ringCols)], alpha)
		steps := maxInt(48, int(rad*6))
		for s := 0; s < steps; s++ {
			th := float64(s) / float64(steps) * 2 * math.Pi
			x := int(math.Round(e.cx + math.Cos(th)*rad))
			y := int(math.Round(e.cy + math.Sin(th)*rad*0.48))
			buf.Set(x, y, '░', col)
		}
	}

	waveR := easeOutCubic(clamp01(e.t/2.6)) * (e.maxDist * 1.15)
	for _, g := range e.ctx.Glyphs {
		dx := float64(g.Col) - e.cx
		dy := (float64(g.Row) - e.cy) * 2.08
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist > waveR {
			continue
		}
		edge := waveR - dist
		fg := g.FinalCol
		if edge < 7.0 {
			fg = LerpColor(e.ctx.Theme.Highlight, g.FinalCol, edge/7.0)
		}
		buf.Set(g.Col, g.Row, g.Char, fg)
	}
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
