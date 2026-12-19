package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestAllEffectsAndResolutions(t *testing.T) {
	art := ParseArt(embeddedArt)
	if art.Width != 73 || art.Height != 8 {
		t.Fatalf("unexpected art dimensions: got %dx%d, want 73x8", art.Width, art.Height)
	}

	sizes := [][2]int{
		{152, 112},  // Windows Screen Saver Settings /p preview
		{1280, 720}, // 720p windowed
		{1920, 1080},
		{3840, 2160},
	}

	for _, sz := range sizes {
		for _, effectName := range AllEffectNames {
			cfg := DefaultConfig()
			cfg.Effect = effectName
			eng := NewEngine(art, cfg, sz[0], sz[1], 42)
			pixels := make([]byte, sz[0]*sz[1]*4)

			// Step through full effect + hold + fade cycle.
			for frame := 0; frame < 360; frame++ {
				eng.Update(1.0 / 30.0)
				if frame == 30 || frame == 150 {
					RenderBufferToPixels(eng.Buffer, eng.Layout, eng.Theme.Background, pixels, sz[0], sz[1], false, false, nil)
				}
			}
		}
	}
}

func TestRenderVisualSnapshots(t *testing.T) {
	outDir := os.Getenv("HEMATI_SNAPSHOT_DIR")
	if outDir == "" {
		return
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	art := ParseArt(embeddedArt)
	shots := []struct {
		file   string
		theme  string
		effect string
		secs   float64
		w, h   int
	}{
		{"01_final_hackerman.png", "hackerman", "wipe", 3.6, 1280, 720},
		{"02_beams_mid.png", "hackerman", "beams", 1.2, 1280, 720},
		{"03_matrix_mid.png", "hackerman", "matrix", 1.7, 1280, 720},
		{"04_burn_mid.png", "classic", "burn", 1.6, 1280, 720},
		{"05_synthgrid_mid.png", "classic", "synthgrid", 1.8, 1280, 720},
		{"06_preview_box.png", "hackerman", "wipe", 3.6, 152, 112},
	}

	for _, s := range shots {
		cfg := DefaultConfig()
		cfg.Theme = s.theme
		cfg.Effect = s.effect
		eng := NewEngine(art, cfg, s.w, s.h, 1337)
		steps := int(s.secs * 60)
		for i := 0; i < steps; i++ {
			eng.Update(1.0 / 60.0)
		}
		img := image.NewRGBA(image.Rect(0, 0, s.w, s.h))
		RenderBufferToPixels(eng.Buffer, eng.Layout, eng.Theme.Background, img.Pix, s.w, s.h, false, false, nil)

		f, err := os.Create(filepath.Join(outDir, s.file))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
	}
}
