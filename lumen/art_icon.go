package main

import (
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

// Art drawn from an app's own icon, for everything that has no store image
// (launchers, tools, your own apps, games outside Steam).

const heroGenW, heroGenH = 1920, 620

// iconSource picks the file whose icon represents the entry.
func iconSource(g Game) string {
	cands := []string{g.Icon}
	switch strings.ToLower(filepath.Ext(g.Exe)) {
	case ".exe", ".ico":
		cands = append(cands, g.Exe)
	case ".lnk":
		cands = append(cands, lnkTarget(g.Exe))
	}
	for _, c := range cands {
		if c == "" {
			continue
		}
		ext := strings.ToLower(filepath.Ext(c))
		if (ext == ".exe" || ext == ".ico" || ext == ".dll") && exists(c) {
			return c
		}
	}
	return ""
}

func blankIcon(img image.Image) bool {
	b := img.Bounds()
	seen := 0
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x2000 {
				seen++
				if seen > 8 {
					return false
				}
			}
		}
	}
	return true
}

// iconColor: the icon's most vivid colour (weighted by saturation), for the background.
func iconColor(img image.Image) color.RGBA {
	b := img.Bounds()
	var r, g, bl, w float64
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.A < 128 {
				continue
			}
			mx := math.Max(float64(c.R), math.Max(float64(c.G), float64(c.B)))
			mn := math.Min(float64(c.R), math.Min(float64(c.G), float64(c.B)))
			sat := 0.08
			if mx > 0 {
				sat += (mx - mn) / mx
			}
			if mx < 40 { // near black: little weight
				sat *= .2
			}
			r += float64(c.R) * sat
			g += float64(c.G) * sat
			bl += float64(c.B) * sat
			w += sat
		}
	}
	if w == 0 {
		return color.RGBA{90, 90, 120, 255}
	}
	return color.RGBA{uint8(r / w), uint8(g / w), uint8(bl / w), 255}
}

func shade(c color.RGBA, f float64) color.RGBA {
	m := func(v uint8) uint8 { return uint8(math.Min(255, float64(v)*f)) }
	return color.RGBA{m(c.R), m(c.G), m(c.B), 255}
}

// iconArt draws a cover (portrait) or hero (wide) image from an icon.
func iconArt(icon image.Image, kind string) image.Image {
	w, h := coverW, coverH
	if kind == "hero" {
		w, h = heroGenW, heroGenH
	}
	col := iconColor(icon)
	top, bottom := shade(col, .62), shade(col, .12)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		t := float64(y) / float64(h-1)
		row := color.RGBA{
			uint8(float64(top.R)*(1-t) + float64(bottom.R)*t),
			uint8(float64(top.G)*(1-t) + float64(bottom.G)*t),
			uint8(float64(top.B)*(1-t) + float64(bottom.B)*t), 255}
		for x := 0; x < w; x++ {
			i := y*dst.Stride + x*4
			dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] = row.R, row.G, row.B, 255
		}
	}
	// huge blurred copy of the icon for colour and depth
	cx, cy, size := w/2, int(float64(h)*.43), 176
	if kind == "hero" {
		cx, cy, size = int(float64(w)*.7), h/2, 330
	}
	glowW := size * 3
	gs := glowW / 10
	small := image.NewRGBA(image.Rect(0, 0, gs, gs))
	draw.ApproxBiLinear.Scale(small, image.Rect(gs/4, gs/4, gs*3/4, gs*3/4), icon, icon.Bounds(), draw.Over, nil)
	for i := 0; i < 3; i++ {
		blurAlpha(small, 3)
	}
	glowW *= 2 // the small canvas has a 25 % margin on each side
	glow := image.Rect(cx-glowW/2, cy-glowW/2, cx+glowW/2, cy+glowW/2)
	draw.BiLinear.Scale(dst, glow, small, small.Bounds(), draw.Over, &draw.Options{SrcMask: image.NewUniform(color.Alpha{150})})
	// soft light behind the icon
	R := float64(size) * 1.25
	for y := max(0, cy-int(R)); y < min(h, cy+int(R)); y++ {
		for x := max(0, cx-int(R)); x < min(w, cx+int(R)); x++ {
			d := math.Hypot(float64(x-cx), float64(y-cy)) / R
			if d >= 1 {
				continue
			}
			a := (1 - d) * (1 - d) * .22
			i := y*dst.Stride + x*4
			for k := 0; k < 3; k++ {
				dst.Pix[i+k] = uint8(math.Min(255, float64(dst.Pix[i+k])+255*a))
			}
		}
	}
	// drop shadow, then the icon itself
	ss := size / 3
	sh := image.NewRGBA(image.Rect(0, 0, ss, ss))
	draw.ApproxBiLinear.Scale(sh, image.Rect(ss/6, ss/6, ss*5/6, ss*5/6), icon, icon.Bounds(), draw.Over, nil)
	for i := range sh.Pix {
		if i%4 != 3 {
			sh.Pix[i] = 0
		}
	}
	blurAlpha(sh, 3)
	blurAlpha(sh, 3)
	off, big := size/12, size*3/2 // the shadow canvas has a margin: draw it 1.5x bigger, centred
	draw.BiLinear.Scale(dst, image.Rect(cx-big/2, cy-big/2+off, cx+big/2, cy+big/2+off), sh, sh.Bounds(), draw.Over,
		&draw.Options{SrcMask: image.NewUniform(color.Alpha{190})})
	draw.CatmullRom.Scale(dst, image.Rect(cx-size/2, cy-size/2, cx+size/2, cy+size/2), icon, icon.Bounds(), draw.Over, nil)
	// darken the bottom so the name under the cover stays readable
	for y := h * 2 / 3; y < h; y++ {
		f := 1 - .35*float64(y-h*2/3)/float64(h/3)
		for x := 0; x < w; x++ {
			i := y*dst.Stride + x*4
			for k := 0; k < 3; k++ {
				dst.Pix[i+k] = uint8(float64(dst.Pix[i+k]) * f)
			}
		}
	}
	return dst
}

// iconArtFor builds the image for one entry, or nil when it has no usable icon.
func iconArtFor(g Game, kind string) image.Image {
	if kind != "cover" && kind != "hero" {
		return nil
	}
	src := iconSource(g)
	if src == "" {
		return nil
	}
	var icon image.Image
	if strings.EqualFold(filepath.Ext(src), ".ico") {
		icon = loadIcoFile(src)
	}
	if icon == nil {
		icon = loadIcon(src)
	}
	if icon == nil {
		return nil
	}
	return iconArt(icon, kind)
}

// loadIcoFile reads the biggest PNG-compressed image of an .ico file (Windows loads the rest).
func loadIcoFile(p string) image.Image {
	b, err := os.ReadFile(p)
	if err != nil || len(b) < 6 {
		return nil
	}
	n := int(b[4]) | int(b[5])<<8
	var best image.Image
	bestW := 0
	for i := 0; i < n && 6+i*16+16 <= len(b); i++ {
		e := b[6+i*16:]
		size := int(e[8]) | int(e[9])<<8 | int(e[10])<<16 | int(e[11])<<24
		off := int(e[12]) | int(e[13])<<8 | int(e[14])<<16 | int(e[15])<<24
		if off <= 0 || off+size > len(b) || size < 8 || string(b[off+1:off+4]) != "PNG" {
			continue
		}
		img, _, err := image.Decode(strings.NewReader(string(b[off : off+size])))
		if err == nil && img.Bounds().Dx() > bestW {
			best, bestW = img, img.Bounds().Dx()
		}
	}
	return best
}

// blurAlpha: box blur of all four channels (premultiplied), so transparent edges stay transparent.
func blurAlpha(img *image.RGBA, r int) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	tmp := make([]uint8, len(img.Pix))
	pass := func(src, dst []uint8, horiz bool) {
		n, lines := w, h
		if !horiz {
			n, lines = h, w
		}
		for l := 0; l < lines; l++ {
			idx := func(i int) int {
				if horiz {
					return l*img.Stride + i*4
				}
				return i*img.Stride + l*4
			}
			for c := 0; c < 4; c++ {
				for i := 0; i < n; i++ {
					sum, cnt := 0, 2*r+1
					for k := i - r; k <= i+r; k++ {
						if k >= 0 && k < n {
							sum += int(src[idx(k)+c])
						}
					}
					dst[idx(i)+c] = uint8(sum / cnt)
				}
			}
		}
	}
	pass(img.Pix, tmp, true)
	pass(tmp, img.Pix, false)
}
