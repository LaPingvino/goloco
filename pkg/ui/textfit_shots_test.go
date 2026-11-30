package ui

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LaPingvino/goloco/pkg/i18n"
	"github.com/hajimehoshi/ebiten/v2"
)

// TestTextFitShots saves every harness window in some languages as PNGs, to
// look at (GOLOCO_TEXTFIT_SHOTS=dir; GOLOCO_TEXTFIT_LANGS=de-DE,az-AZ …;
// GOLOCO_TEXTFIT_PHONETIC=1 with the phonetic small text on).
func TestTextFitShots(t *testing.T) {
	dir := os.Getenv("GOLOCO_TEXTFIT_SHOTS")
	if dir == "" {
		t.Skip("GOLOCO_TEXTFIT_SHOTS not set")
	}
	loadTestFont(t)
	langs := strings.Split(os.Getenv("GOLOCO_TEXTFIT_LANGS"), ",")
	if langs[0] == "" {
		langs = []string{"en-GB", "de-DE", "az-AZ", "fr-FR", "cs-CZ", "pl-PL"}
	}
	defer i18n.Load("en-GB")
	if os.Getenv("GOLOCO_TEXTFIT_PHONETIC") != "" { // the phonetic small text (phonetic.go)
		SetPhoneticText(true)
		defer SetPhoneticText(false)
	}
	inGame(t, func() {
		for _, lang := range langs {
			if err := i18n.Load(lang); err != nil {
				t.Fatal(err)
			}
			os.MkdirAll(filepath.Join(dir, lang), 0o755)
			for _, fw := range fitWindows() {
				screen := ebiten.NewImage(800, 600)
				w := openSafe(t, fw)
				if w == nil {
					continue
				}
				screen.Clear()
				w.Draw(screen)
				b := w.Base()
				img := image.NewRGBA(image.Rect(0, 0, 800, 600))
				screen.ReadPixels(img.Pix)
				sub := img.SubImage(image.Rect(max(b.X, 0), max(b.Y, 0), min(b.X+b.W, 800), min(b.Y+b.H, 600)))
				f, err := os.Create(filepath.Join(dir, lang, strings.ReplaceAll(fw.name, "/", "_")+".png"))
				if err != nil {
					t.Fatal(err)
				}
				png.Encode(f, sub)
				f.Close()
			}
		}
	})
}
