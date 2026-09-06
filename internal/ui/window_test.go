package ui

import (
	"d2grail/internal/config"
	"fyne.io/fyne/v2/test"
	"image/png"
	"os"
	"testing"
)

func TestWindow(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	w := NewWindow(a, config.Default(), nil)
	defer w.Close()
	if w.Content() == nil {
		t.Fatal("missing content")
	}
	img := w.Canvas().Capture()
	if path := os.Getenv("D2GRAIL_SCREENSHOT"); path != "" {
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		if e = png.Encode(f, img); e != nil {
			t.Fatal(e)
		}
	}
}
