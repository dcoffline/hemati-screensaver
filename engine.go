package main

import (
	"math"
	"math/rand"
	"strings"
	"time"
)

type Cell struct {
	Char rune
	FG   Color
	Set  bool
}

type CellBuffer struct {
	Cols  int
	Rows  int
	Cells []Cell
}

func NewCellBuffer(cols, rows int) *CellBuffer {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	return &CellBuffer{
		Cols:  cols,
		Rows:  rows,
		Cells: make([]Cell, cols*rows),
	}
}

func (b *CellBuffer) Clear() {
	for i := range b.Cells {
		b.Cells[i] = Cell{}
	}
}

func (b *CellBuffer) Set(col, row int, ch rune, fg Color) {
	if col < 0 || col >= b.Cols || row < 0 || row >= b.Rows {
		return
	}
	if ch == 0 || ch == ' ' {
		return
	}
	b.Cells[row*b.Cols+col] = Cell{
		Char: ch,
		FG:   fg,
		Set:  true,
	}
}

func (b *CellBuffer) Fade(bg Color, alpha float64) {
	alpha = clamp01(alpha)
	for i := range b.Cells {
		if b.Cells[i].Set {
			b.Cells[i].FG = LerpColor(bg, b.Cells[i].FG, alpha)
		}
	}
}

type GridLayout struct {
	Cols    int
	Rows    int
	CellW   int
	CellH   int
	OffsetX int
	OffsetY int
}

// ComputeGridLayout picks crisp integer cell dimensions so the Hemati art is
// bold, proportional (1:2 monospace ratio), centered, and never clipped.
func ComputeGridLayout(pixW, pixH, artW, artH int) GridLayout {
	if pixW < 16 {
		pixW = 16
	}
	if pixH < 16 {
		pixH = 16
	}
	if artW < 10 {
		artW = 73
	}
	if artH < 4 {
		artH = 8
	}

	// Target art width ~62% of screen width, capped so height fits comfortably too.
	targetCols := int(math.Round(float64(artW) / 0.62))
	if pixW < 320 {
		// In tiny Windows /p preview window, maximize logo visibility.
		targetCols = artW + 4
	}

	cellW := pixW / targetCols
	if cellW < 1 {
		cellW = 1
	}
	cellH := cellW * 2

	// Ensure art fits vertically with breathing room.
	minRows := artH + 4
	if pixW < 320 {
		minRows = artH + 2
	}
	for cellW > 1 && pixH/cellH < minRows {
		cellW--
		cellH = cellW * 2
	}
	// Ensure art fits horizontally.
	for cellW > 1 && pixW/cellW < artW+2 {
		cellW--
		cellH = cellW * 2
	}

	cols := pixW / cellW
	rows := pixH / cellH
	if cols < artW {
		cols = artW
	}
	if rows < artH {
		rows = artH
	}

	usedW := cols * cellW
	usedH := rows * cellH
	offX := (pixW - usedW) / 2
	offY := (pixH - usedH) / 2
	if offX < 0 {
		offX = 0
	}
	if offY < 0 {
		offY = 0
	}

	return GridLayout{
		Cols:    cols,
		Rows:    rows,
		CellW:   cellW,
		CellH:   cellH,
		OffsetX: offX,
		OffsetY: offY,
	}
}

type phase int

const (
	phaseActive phase = iota
	phaseHold
	phaseFadeOut
)

// Engine drives the Hemati ASCII screensaver lifecycle on a single display/window.
type Engine struct {
	Art     Art
	Config  Config
	Theme   Theme
	Layout  GridLayout
	Buffer  *CellBuffer
	Glyphs  []TargetGlyph
	Current Effect

	rng       *rand.Rand
	phase     phase
	phaseTime float64
	lastIdx   int
	holdSecs  float64
	fadeSecs  float64
	artStartX int
	artStartY int
}

func NewEngine(art Art, cfg Config, pixW, pixH int, seed int64) *Engine {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	if cfg.Speed <= 0.1 {
		cfg.Speed = 1.0
	}
	e := &Engine{
		Art:      art,
		Config:   cfg,
		Theme:    GetTheme(cfg.Theme),
		rng:      rand.New(rand.NewSource(seed)),
		lastIdx:  -1,
		holdSecs: 3.2,
		fadeSecs: 0.65,
	}
	e.Resize(pixW, pixH)
	e.StartNextEffect()
	return e
}

func (e *Engine) Resize(pixW, pixH int) {
	e.Layout = ComputeGridLayout(pixW, pixH, e.Art.Width, e.Art.Height)
	e.Buffer = NewCellBuffer(e.Layout.Cols, e.Layout.Rows)
	e.artStartX = (e.Layout.Cols - e.Art.Width) / 2
	e.artStartY = (e.Layout.Rows - e.Art.Height) / 2
	if e.artStartX < 0 {
		e.artStartX = 0
	}
	if e.artStartY < 0 {
		e.artStartY = 0
	}
	e.buildGlyphs(e.Theme.Primary)
	if e.Current != nil {
		e.reinitCurrent()
	}
}

func (e *Engine) buildGlyphs(stops []Color) {
	e.Glyphs = e.Glyphs[:0]
	for r, line := range e.Art.Lines {
		runes := []rune(line)
		for c, ch := range runes {
			if ch == ' ' || ch == '\t' || ch == 0 {
				continue
			}
			nx := 0.0
			if e.Art.Width > 1 {
				nx = float64(c) / float64(e.Art.Width-1)
			}
			ny := 0.0
			if e.Art.Height > 1 {
				ny = float64(r) / float64(e.Art.Height-1)
			}
			// Diagonal gradient across HEMATI matching Omarchy's sleek look.
			t := clamp01(nx*0.78 + ny*0.22)
			e.Glyphs = append(e.Glyphs, TargetGlyph{
				Char:     ch,
				ArtCol:   c,
				ArtRow:   r,
				Col:      e.artStartX + c,
				Row:      e.artStartY + r,
				NormX:    nx,
				NormY:    ny,
				FinalCol: Gradient(stops, t),
			})
		}
	}
}

func (e *Engine) pickEffectName() string {
	want := strings.ToLower(strings.TrimSpace(e.Config.Effect))
	if want != "" && want != "random" {
		for _, name := range AllEffectNames {
			if name == want {
				return name
			}
		}
	}
	idx := e.rng.Intn(len(AllEffectNames))
	if len(AllEffectNames) > 1 && idx == e.lastIdx {
		idx = (idx + 1 + e.rng.Intn(len(AllEffectNames)-1)) % len(AllEffectNames)
	}
	e.lastIdx = idx
	return AllEffectNames[idx]
}

func (e *Engine) StartNextEffect() {
	name := e.pickEffectName()
	e.Current = NewEffectByName(name)
	e.reinitCurrent()
	e.phase = phaseActive
	e.phaseTime = 0
}

func (e *Engine) reinitCurrent() {
	stops := e.Theme.Primary
	if e.Theme.UseEffectPalettes {
		stops = effectFinalGradient(e.Current.Name())
	}
	e.buildGlyphs(stops)
	ctx := EffectContext{
		Cols:      e.Layout.Cols,
		Rows:      e.Layout.Rows,
		ArtStartX: e.artStartX,
		ArtStartY: e.artStartY,
		ArtW:      e.Art.Width,
		ArtH:      e.Art.Height,
		Glyphs:    e.Glyphs,
		Theme:     e.Theme,
		Rng:       e.rng,
	}
	e.Current.Init(ctx)
}

func (e *Engine) Update(dt float64) {
	if dt < 0 {
		dt = 0
	}
	if dt > 0.1 {
		dt = 0.1
	}
	scaledDT := dt * e.Config.Speed

	e.Buffer.Clear()

	switch e.phase {
	case phaseActive:
		done := e.Current.Update(scaledDT)
		e.Current.Render(e.Buffer)
		if done {
			e.phase = phaseHold
			e.phaseTime = 0
		}
	case phaseHold:
		e.phaseTime += dt
		// Subtle gentle breathing shimmer on the completed HEMATI logo during hold.
		e.renderCompletedShimmer(e.phaseTime)
		if e.phaseTime >= e.holdSecs {
			e.phase = phaseFadeOut
			e.phaseTime = 0
		}
	case phaseFadeOut:
		e.phaseTime += dt
		alpha := 1.0 - easeInOutCubic(e.phaseTime/e.fadeSecs)
		e.renderCompletedShimmer(e.holdSecs + e.phaseTime)
		e.Buffer.Fade(e.Theme.Background, alpha)
		if e.phaseTime >= e.fadeSecs {
			e.StartNextEffect()
		}
	}

	// Optional subtle effect label in bottom-right corner.
	if e.Config.ShowLabel && e.Layout.Cols >= 40 && e.Layout.Rows >= 16 && e.Current != nil {
		label := e.Current.Name()
		col := e.Layout.Cols - len(label) - 2
		row := e.Layout.Rows - 2
		fg := LerpColor(e.Theme.Background, e.Theme.DimText, 0.9)
		for i, ch := range label {
			e.Buffer.Set(col+i, row, ch, fg)
		}
	}
}

func (e *Engine) renderCompletedShimmer(t float64) {
	wavePos := math.Mod(t*0.55, 1.8) - 0.4
	for _, g := range e.Glyphs {
		d := math.Abs(g.NormX - wavePos)
		fg := g.FinalCol
		if d < 0.14 {
			boost := (1.0 - d/0.14) * 0.28
			fg = LerpColor(fg, e.Theme.Highlight, boost)
		}
		e.Buffer.Set(g.Col, g.Row, g.Char, fg)
	}
}
