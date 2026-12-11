package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

// An app with no store image gets a cover and a hero drawn from its icon.
func TestIconArt(t *testing.T) {
	icon := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			dx, dy := x-128, y-128
			if dx*dx+dy*dy < 110*110 {
				icon.Set(x, y, color.NRGBA{uint8(x), 80, 230, 255})
			}
		}
	}
	if blankIcon(icon) || !blankIcon(image.NewNRGBA(image.Rect(0, 0, 32, 32))) {
		t.Fatal("blankIcon")
	}
	c := iconColor(icon)
	if c.B < 150 {
		t.Fatalf("colour %+v", c)
	}
	for _, k := range []string{"cover", "hero"} {
		img := iconArt(icon, k)
		w, h := img.Bounds().Dx(), img.Bounds().Dy()
		if (k == "cover" && (w != coverW || h != coverH)) || (k == "hero" && (w != heroGenW || h != heroGenH)) {
			t.Fatalf("%s size %dx%d", k, w, h)
		}
		if dir := os.Getenv("LUMEN_ART_OUT"); dir != "" {
			f, _ := os.Create(dir + "/icon-" + k + ".png")
			_ = png.Encode(f, img)
			f.Close()
		}
	}
	if iconArtFor(Game{Name: "x"}, "cover") != nil || iconArtFor(Game{Exe: "/nope.exe"}, "logo") != nil {
		t.Fatal("no icon should give no art")
	}
}
