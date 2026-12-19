package main

// TextCell records a non-block glyph to be rendered by a platform font renderer (e.g. GDI).
type TextCell struct {
	X, Y   int
	W, H   int
	Char   rune
	Color  Color
}

// RenderBufferToPixels renders the CellBuffer into a 32-bit pixel slice (4 bytes per pixel).
// If bgra is true, bytes are stored B, G, R, A (Win32 top-down DIBSection format).
// If bgra is false, bytes are stored R, G, B, A (Go image.RGBA format).
// Non-block ASCII glyphs are either appended to deferredText (when deferASCII is true and cellW >= 6)
// or rendered directly via the built-in crisp bitmap font.
func RenderBufferToPixels(
	buf *CellBuffer,
	layout GridLayout,
	bg Color,
	pixels []byte,
	pixW, pixH int,
	bgra bool,
	deferASCII bool,
	deferredText *[]TextCell,
) {
	if len(pixels) < pixW*pixH*4 {
		return
	}

	// Fast fill background.
	var b0, b1, b2, b3 byte
	if bgra {
		b0, b1, b2, b3 = bg.B, bg.G, bg.R, 255
	} else {
		b0, b1, b2, b3 = bg.R, bg.G, bg.B, 255
	}
	for i := 0; i < pixW*pixH*4; i += 4 {
		pixels[i] = b0
		pixels[i+1] = b1
		pixels[i+2] = b2
		pixels[i+3] = b3
	}

	if deferredText != nil {
		*deferredText = (*deferredText)[:0]
	}

	cw := layout.CellW
	ch := layout.CellH
	for r := 0; r < buf.Rows; r++ {
		y0 := layout.OffsetY + r*ch
		if y0 >= pixH {
			break
		}
		rowOff := r * buf.Cols
		for c := 0; c < buf.Cols; c++ {
			cell := buf.Cells[rowOff+c]
			if !cell.Set {
				continue
			}
			x0 := layout.OffsetX + c*cw
			if x0 >= pixW {
				break
			}
			if drawBlockGlyph(pixels, pixW, pixH, bgra, x0, y0, cw, ch, cell.Char, cell.FG, bg) {
				continue
			}
			if deferASCII && deferredText != nil && cw >= 6 {
				*deferredText = append(*deferredText, TextCell{
					X: x0, Y: y0, W: cw, H: ch, Char: cell.Char, Color: cell.FG,
				})
			} else {
				drawMiniASCII(pixels, pixW, pixH, bgra, x0, y0, cw, ch, cell.Char, cell.FG)
			}
		}
	}
}

func fillRect(pixels []byte, pixW, pixH int, bgra bool, x0, y0, w, h int, c Color) {
	if w <= 0 || h <= 0 {
		return
	}
	x1 := x0 + w
	y1 := y0 + h
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > pixW {
		x1 = pixW
	}
	if y1 > pixH {
		y1 = pixH
	}
	if x0 >= x1 || y0 >= y1 {
		return
	}
	var b0, b1, b2 byte
	if bgra {
		b0, b1, b2 = c.B, c.G, c.R
	} else {
		b0, b1, b2 = c.R, c.G, c.B
	}
	stride := pixW * 4
	for y := y0; y < y1; y++ {
		row := y * stride
		for x := x0; x < x1; x++ {
			idx := row + x*4
			pixels[idx] = b0
			pixels[idx+1] = b1
			pixels[idx+2] = b2
			pixels[idx+3] = 255
		}
	}
}

func drawBlockGlyph(pixels []byte, pixW, pixH int, bgra bool, x0, y0, cw, ch int, r rune, fg, bg Color) bool {
	halfH := ch / 2
	if halfH < 1 {
		halfH = 1
	}
	halfW := cw / 2
	if halfW < 1 {
		halfW = 1
	}

	switch r {
	case '█':
		fillRect(pixels, pixW, pixH, bgra, x0, y0, cw, ch, fg)
		return true
	case '▀':
		fillRect(pixels, pixW, pixH, bgra, x0, y0, cw, halfH, fg)
		return true
	case '▄':
		fillRect(pixels, pixW, pixH, bgra, x0, y0+halfH, cw, ch-halfH, fg)
		return true
	case '▌':
		fillRect(pixels, pixW, pixH, bgra, x0, y0, halfW, ch, fg)
		return true
	case '▐':
		fillRect(pixels, pixW, pixH, bgra, x0+halfW, y0, cw-halfW, ch, fg)
		return true
	case '░':
		fillRect(pixels, pixW, pixH, bgra, x0, y0, cw, ch, LerpColor(bg, fg, 0.28))
		return true
	case '▒':
		fillRect(pixels, pixW, pixH, bgra, x0, y0, cw, ch, LerpColor(bg, fg, 0.55))
		return true
	case '▓':
		fillRect(pixels, pixW, pixH, bgra, x0, y0, cw, ch, LerpColor(bg, fg, 0.80))
		return true
	case '─':
		th := maxInt(1, ch/10)
		fillRect(pixels, pixW, pixH, bgra, x0, y0+(ch-th)/2, cw, th, fg)
		return true
	case '━':
		th := maxInt(2, ch/5)
		fillRect(pixels, pixW, pixH, bgra, x0, y0+(ch-th)/2, cw, th, fg)
		return true
	case '│':
		th := maxInt(1, cw/6)
		fillRect(pixels, pixW, pixH, bgra, x0+(cw-th)/2, y0, th, ch, fg)
		return true
	case '┃':
		th := maxInt(2, cw/3)
		fillRect(pixels, pixW, pixH, bgra, x0+(cw-th)/2, y0, th, ch, fg)
		return true
	case '┼':
		thH := maxInt(1, ch/10)
		thV := maxInt(1, cw/6)
		fillRect(pixels, pixW, pixH, bgra, x0, y0+(ch-thH)/2, cw, thH, fg)
		fillRect(pixels, pixW, pixH, bgra, x0+(cw-thV)/2, y0, thV, ch, fg)
		return true
	}
	return false
}

// Compact 5x7 fallback font for tiny preview windows and headless test renders.
var miniFont = map[rune][7]uint8{
	'0': {0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E},
	'1': {0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'2': {0x0E, 0x11, 0x01, 0x06, 0x08, 0x10, 0x1F},
	'3': {0x1E, 0x01, 0x01, 0x0E, 0x01, 0x01, 0x1E},
	'4': {0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02},
	'5': {0x1F, 0x10, 0x1E, 0x01, 0x01, 0x11, 0x0E},
	'6': {0x06, 0x08, 0x10, 0x1E, 0x11, 0x11, 0x0E},
	'7': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E},
	'9': {0x0E, 0x11, 0x11, 0x0F, 0x01, 0x02, 0x0C},
	'A': {0x0E, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'B': {0x1E, 0x11, 0x11, 0x1E, 0x11, 0x11, 0x1E},
	'C': {0x0E, 0x11, 0x10, 0x10, 0x10, 0x11, 0x0E},
	'D': {0x1C, 0x12, 0x11, 0x11, 0x11, 0x12, 0x1C},
	'E': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x1F},
	'F': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x10},
	'*': {0x00, 0x04, 0x15, 0x0E, 0x15, 0x04, 0x00},
	'+': {0x00, 0x04, 0x04, 0x1F, 0x04, 0x04, 0x00},
	'-': {0x00, 0x00, 0x00, 0x1F, 0x00, 0x00, 0x00},
	'=': {0x00, 0x00, 0x1F, 0x00, 0x1F, 0x00, 0x00},
	'.': {0x00, 0x00, 0x00, 0x00, 0x00, 0x0C, 0x0C},
	',': {0x00, 0x00, 0x00, 0x00, 0x04, 0x04, 0x08},
	':': {0x00, 0x00, 0x04, 0x00, 0x00, 0x04, 0x00},
	'o': {0x00, 0x00, 0x0E, 0x11, 0x11, 0x11, 0x0E},
	'|': {0x04, 0x04, 0x04, 0x04, 0x04, 0x04, 0x04},
	'/': {0x01, 0x01, 0x02, 0x04, 0x08, 0x10, 0x10},
	'\\': {0x10, 0x10, 0x08, 0x04, 0x02, 0x01, 0x01},
	'@': {0x0E, 0x11, 0x17, 0x15, 0x17, 0x10, 0x0E},
	'#': {0x0A, 0x0A, 0x1F, 0x0A, 0x1F, 0x0A, 0x0A},
	'$': {0x04, 0x0F, 0x14, 0x0E, 0x05, 0x1E, 0x04},
	'%': {0x18, 0x19, 0x02, 0x04, 0x08, 0x13, 0x03},
	'&': {0x0C, 0x12, 0x14, 0x08, 0x15, 0x12, 0x0D},
	'<': {0x02, 0x04, 0x08, 0x10, 0x08, 0x04, 0x02},
	'>': {0x08, 0x04, 0x02, 0x01, 0x02, 0x04, 0x08},
	'?': {0x0E, 0x11, 0x01, 0x02, 0x04, 0x00, 0x04},
	'^': {0x04, 0x0A, 0x11, 0x00, 0x00, 0x00, 0x00},
}

func drawMiniASCII(pixels []byte, pixW, pixH int, bgra bool, x0, y0, cw, ch int, r rune, fg Color) {
	if cw <= 2 || ch <= 4 {
		fillRect(pixels, pixW, pixH, bgra, x0, y0+ch/4, maxInt(1, cw), maxInt(1, ch/2), fg)
		return
	}
	if r >= 'a' && r <= 'z' && r != 'o' {
		r = r - 'a' + 'A'
	}
	bmp, ok := miniFont[r]
	if !ok {
		fillRect(pixels, pixW, pixH, bgra, x0+cw/4, y0+ch/3, maxInt(1, cw/2), maxInt(1, ch/3), fg)
		return
	}
	padX := cw / 6
	padY := ch / 6
	innerW := maxInt(1, cw-padX*2)
	innerH := maxInt(1, ch-padY*2)
	for row := 0; row < 7; row++ {
		bits := bmp[row]
		if bits == 0 {
			continue
		}
		py0 := y0 + padY + row*innerH/7
		py1 := y0 + padY + (row+1)*innerH/7
		if py1 <= py0 {
			py1 = py0 + 1
		}
		for col := 0; col < 5; col++ {
			if (bits & (1 << uint(4-col))) == 0 {
				continue
			}
			px0 := x0 + padX + col*innerW/5
			px1 := x0 + padX + (col+1)*innerW/5
			if px1 <= px0 {
				px1 = px0 + 1
			}
			fillRect(pixels, pixW, pixH, bgra, px0, py0, px1-px0, py1-py0, fg)
		}
	}
}
