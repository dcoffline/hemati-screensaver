package main

// Config stores user-configurable screensaver settings (persisted in Windows Registry).
type Config struct {
	Effect    string  // "random" or one of AllEffectNames
	Theme     string  // one of ThemeIDs
	Speed     float64 // 0.65 (Slow), 1.0 (Normal), 1.45 (Fast)
	ShowLabel bool    // subtly show current effect name in bottom-right corner
}

func DefaultConfig() Config {
	return Config{
		Effect:    "random",
		Theme:     "hackerman",
		Speed:     1.0,
		ShowLabel: false,
	}
}

type Theme struct {
	ID         string
	Name       string
	Background Color
	DimText    Color
	Primary    []Color // Main final gradient across HEMATI
	Accent     Color
	Highlight  Color
	UseEffectPalettes bool // If true, let each effect use its signature ttfx palette
}

var Themes = []Theme{
	{
		ID:         "hackerman",
		Name:       "Hackerman (Omarchy Theme)",
		Background: Hex("#0B0C16"),
		DimText:    Hex("#2D3450"),
		Primary:    []Color{Hex("#82FB9C"), Hex("#50F7D4"), Hex("#7CF8F7"), Hex("#829DD4")},
		Accent:     Hex("#82FB9C"),
		Highlight:  Hex("#DDF7FF"),
	},
	{
		ID:                "classic",
		Name:              "Omarchy Classic (Per-Effect Colors)",
		Background:        Hex("#000000"),
		DimText:           Hex("#262A36"),
		Primary:           []Color{Hex("#8A008A"), Hex("#00D1FF"), Hex("#FFFFFF")},
		Accent:            Hex("#00D1FF"),
		Highlight:         Hex("#FFFFFF"),
		UseEffectPalettes: true,
	},
	{
		ID:         "oled-hackerman",
		Name:       "OLED Black + Hackerman",
		Background: Hex("#000000"),
		DimText:    Hex("#1D2630"),
		Primary:    []Color{Hex("#50F872"), Hex("#50F7D4"), Hex("#7CF8F7"), Hex("#DDF7FF")},
		Accent:     Hex("#82FB9C"),
		Highlight:  Hex("#FFFFFF"),
	},
	{
		ID:         "amber",
		Name:       "Amber Phosphor",
		Background: Hex("#080604"),
		DimText:    Hex("#3A2510"),
		Primary:    []Color{Hex("#FF7B00"), Hex("#FFB000"), Hex("#FFE082")},
		Accent:     Hex("#FFB000"),
		Highlight:  Hex("#FFF4CC"),
	},
	{
		ID:         "monochrome",
		Name:       "Monochrome Ice",
		Background: Hex("#000000"),
		DimText:    Hex("#2E3440"),
		Primary:    []Color{Hex("#8FA3BF"), Hex("#D8E4F2"), Hex("#FFFFFF")},
		Accent:     Hex("#D8E4F2"),
		Highlight:  Hex("#FFFFFF"),
	},
}

func GetTheme(id string) Theme {
	for _, t := range Themes {
		if t.ID == id {
			return t
		}
	}
	return Themes[0]
}

var AllEffectNames = []string{
	"beams",
	"matrix",
	"decrypt",
	"rain",
	"fireworks",
	"waves",
	"burn",
	"slide",
	"wipe",
	"blackhole",
	"spotlights",
	"scattered",
	"synthgrid",
	"rings",
}

var EffectDisplayNames = map[string]string{
	"random":     "Random (All Effects)",
	"beams":      "Beams",
	"matrix":     "Matrix",
	"decrypt":    "Decrypt",
	"rain":       "Rain",
	"fireworks":  "Fireworks",
	"waves":      "Waves",
	"burn":       "Burn",
	"slide":      "Slide",
	"wipe":       "Wipe",
	"blackhole":  "Blackhole",
	"spotlights": "Spotlights",
	"scattered":  "Scattered",
	"synthgrid":  "Synthgrid",
	"rings":      "Rings",
}
