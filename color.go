package main

import (
	"math"
	"strconv"
	"strings"
)

// Color is an 8-bit sRGB color.
type Color struct {
	R, G, B uint8
}

func RGB(r, g, b uint8) Color {
	return Color{R: r, G: g, B: b}
}

func Hex(s string) Color {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return Color{255, 255, 255}
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return Color{255, 255, 255}
	}
	return Color{
		R: uint8((v >> 16) & 0xFF),
		G: uint8((v >> 8) & 0xFF),
		B: uint8(v & 0xFF),
	}
}

func LerpColor(a, b Color, t float64) Color {
	t = clamp01(t)
	return Color{
		R: uint8(math.Round(float64(a.R) + (float64(b.R)-float64(a.R))*t)),
		G: uint8(math.Round(float64(a.G) + (float64(b.G)-float64(a.G))*t)),
		B: uint8(math.Round(float64(a.B) + (float64(b.B)-float64(a.B))*t)),
	}
}

func Gradient(stops []Color, t float64) Color {
	if len(stops) == 0 {
		return Color{255, 255, 255}
	}
	if len(stops) == 1 {
		return stops[0]
	}
	t = clamp01(t)
	pos := t * float64(len(stops)-1)
	i := int(math.Floor(pos))
	if i >= len(stops)-1 {
		return stops[len(stops)-1]
	}
	return LerpColor(stops[i], stops[i+1], pos-float64(i))
}

func ScaleColor(c Color, factor float64) Color {
	if factor <= 0 {
		return Color{}
	}
	r := math.Min(255, math.Round(float64(c.R)*factor))
	g := math.Min(255, math.Round(float64(c.G)*factor))
	b := math.Min(255, math.Round(float64(c.B)*factor))
	return Color{R: uint8(r), G: uint8(g), B: uint8(b)}
}

func BlendOver(bg, fg Color, alpha float64) Color {
	return LerpColor(bg, fg, clamp01(alpha))
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func easeOutCubic(t float64) float64 {
	t = clamp01(t)
	u := 1 - t
	return 1 - u*u*u
}

func easeInOutCubic(t float64) float64 {
	t = clamp01(t)
	if t < 0.5 {
		return 4 * t * t * t
	}
	u := -2*t + 2
	return 1 - (u*u*u)/2
}

func easeOutBack(t float64) float64 {
	t = clamp01(t)
	const c1 = 1.70158
	const c3 = c1 + 1
	u := t - 1
	return 1 + c3*u*u*u + c1*u*u
}
