package main

import (
	_ "embed"
	"os"
	"path/filepath"
	"strings"
)

//go:embed screensaver.txt
var embeddedArt string

// Art represents the parsed ASCII/Unicode block wordmark.
type Art struct {
	Lines  []string
	Width  int
	Height int
}

// TargetGlyph is one non-space glyph of the Hemati wordmark positioned in the canvas.
type TargetGlyph struct {
	Char     rune
	ArtCol   int
	ArtRow   int
	Col      int // centered target column on the canvas
	Row      int // centered target row on the canvas
	NormX    float64
	NormY    float64
	FinalCol Color
}

// LoadArt loads screensaver.txt from next to the executable if present,
// otherwise falls back to the embedded Hemati ASCII art.
func LoadArt() Art {
	raw := embeddedArt
	if exe, err := os.Executable(); err == nil {
		customPath := filepath.Join(filepath.Dir(exe), "screensaver.txt")
		if b, err := os.ReadFile(customPath); err == nil && len(strings.TrimSpace(string(b))) > 0 {
			raw = string(b)
		}
	}
	return ParseArt(raw)
}

func ParseArt(raw string) Art {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.TrimRight(raw, "\n")
	lines := strings.Split(raw, "\n")
	maxW := 0
	for _, line := range lines {
		w := len([]rune(line))
		if w > maxW {
			maxW = w
		}
	}
	return Art{
		Lines:  lines,
		Width:  maxW,
		Height: len(lines),
	}
}
