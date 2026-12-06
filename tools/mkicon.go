//go:build ignore

// mkicon draws app/icon.png: a 74x74 Miyoo tile featuring the Amulet of Yendor
// composited from the Shattered Pixel Dungeon sprite sheet onto a dungeon slate badge.
//
//	go run tools/mkicon.go > app/icon.png
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func main() {
	const S = 74
	img := image.NewRGBA(image.Rect(0, 0, S, S))
	bgTop := color.RGBA{0x2b, 0x22, 0x3b, 0xff}
	bgBot := color.RGBA{0x15, 0x11, 0x22, 0xff}
	border := color.RGBA{0x8e, 0x76, 0x52, 0xff}
	inner := color.RGBA{0x47, 0x38, 0x58, 0xff}

	for y := 0; y < S; y++ {
		t := float64(y) / float64(S-1)
		bg := color.RGBA{
			R: uint8(float64(bgTop.R)*(1-t) + float64(bgBot.R)*t),
			G: uint8(float64(bgTop.G)*(1-t) + float64(bgBot.G)*t),
			B: uint8(float64(bgTop.B)*(1-t) + float64(bgBot.B)*t),
			A: 255,
		}
		for x := 0; x < S; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			dx := math.Max(math.Max(16-fx, fx-(S-16)), 0)
			dy := math.Max(math.Max(16-fy, fy-(S-16)), 0)
			d := math.Hypot(dx, dy)
			if d > 16 {
				continue
			}
			c := bg
			if d > 13.8 {
				c = border
			} else if d > 12.2 {
				c = inner
			}
			// subtle warm glow behind the amulet
			gd := math.Hypot(fx-37, fy-37) / 28.0
			if gd < 1 {
				g := (1 - gd) * (1 - gd) * 0.45
				c.R = uint8(math.Min(255, float64(c.R)+240*g))
				c.G = uint8(math.Min(255, float64(c.G)+120*g))
				c.B = uint8(math.Min(255, float64(c.B)+60*g))
			}
			img.SetRGBA(x, y, c)
		}
	}

	// Composite the 32x32 Amulet sprite at 2x scale (64x64) centered, or fallback gem.
	if f, err := os.Open("cmd/pixeldungeon/assets/sprites/amulet.png"); err == nil {
		defer f.Close()
		if src, err := png.Decode(f); err == nil {
			b := src.Bounds()
			scale := 2
			ox := (S - b.Dx()*scale) / 2
			oy := (S - b.Dy()*scale) / 2
			for sy := b.Min.Y; sy < b.Max.Y; sy++ {
				for sx := b.Min.X; sx < b.Max.X; sx++ {
					r, g, bl, a := src.At(sx, sy).RGBA()
					if a == 0 {
						continue
					}
					ca := float64(a) / 65535.0
					sr, sg, sb := float64(r>>8), float64(g>>8), float64(bl>>8)
					for dy := 0; dy < scale; dy++ {
						for dx := 0; dx < scale; dx++ {
							px, py := ox+(sx-b.Min.X)*scale+dx, oy+(sy-b.Min.Y)*scale+dy
							if px < 0 || py < 0 || px >= S || py >= S {
								continue
							}
							dst := img.RGBAAt(px, py)
							dst.R = uint8(float64(dst.R)*(1-ca) + sr*ca)
							dst.G = uint8(float64(dst.G)*(1-ca) + sg*ca)
							dst.B = uint8(float64(dst.B)*(1-ca) + sb*ca)
							img.SetRGBA(px, py, dst)
						}
					}
				}
			}
		}
	}

	_ = png.Encode(os.Stdout, img)
}
