package main

import (
	"embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
)

//go:embed assets/*.png
var files embed.FS

type Art struct {
	layers map[string]*image.RGBA
	width  int
	frame  *image.RGBA
}

// Resample layers only when the physical size changes. Premultiplied samples
// keep the cream sticker outline clean on a dark desktop.
func scale(src image.Image, w, h int) *image.RGBA {
	b := src.Bounds()
	orig := image.NewRGBA(b)
	draw.Draw(orig, b, src, b.Min, draw.Src)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			fx := max(0, (float64(x)+0.5)*float64(b.Dx())/float64(w)-0.5)
			fy := max(0, (float64(y)+0.5)*float64(b.Dy())/float64(h)-0.5)
			ix, iy := int(fx), int(fy)
			tx, ty := fx-float64(ix), fy-float64(iy)
			i := iy*orig.Stride + ix*4
			j := iy*orig.Stride + min(ix+1, b.Dx()-1)*4
			d := (min(iy+1, b.Dy()-1) - iy) * orig.Stride
			for c := 0; c < 4; c++ {
				dst.Pix[y*dst.Stride+x*4+c] = byte((1-ty)*((1-tx)*float64(orig.Pix[i+c])+tx*float64(orig.Pix[j+c])) + ty*((1-tx)*float64(orig.Pix[i+d+c])+tx*float64(orig.Pix[j+d+c])) + 0.5)
			}
		}
	}
	return dst
}
func newArt(width int, pet string) (*Art, error) {
	a := &Art{width: width, layers: map[string]*image.RGBA{}}
	names := map[string]string{"base": pet, "eye": "eye", "blink": "blink"}
	for _, k := range []string{"left", "right", "click"} {
		for i := 0; i <= 6; i++ {
			key := fmt.Sprint(k, i)
			names[key] = pet + "-" + key
		}
	}
	for key, file := range names {
		f, e := files.Open("assets/" + file + ".png")
		if e != nil {
			return nil, e
		}
		im, e := png.Decode(f)
		f.Close()
		if e != nil {
			return nil, e
		}
		b := im.Bounds()
		a.layers[key] = scale(im, max(1, a.px(float64(b.Dx())/2)), max(1, a.px(float64(b.Dy())/2)))
	}
	a.frame = image.NewRGBA(a.layers["base"].Bounds())
	return a, nil
}
func (a *Art) px(n float64) int { return int(math.Round(n * float64(a.width) / 320)) }
func (a *Art) render(p Pose) *image.RGBA {
	copy(a.frame.Pix, a.layers["base"].Pix)
	place := func(k string, x, y int) {
		im := a.layers[k]
		at := image.Pt(a.px(float64(x)), a.px(float64(y)))
		draw.Draw(a.frame, im.Bounds().Add(at), im, image.Point{}, draw.Over)
	}
	eye := "eye"
	if p.Blink {
		eye = "blink"
		p.LookX = 0
		p.LookY = 0
	}
	for _, x := range []int{93, 150} {
		place(eye, x+p.LookX, 93+p.LookY)
	}
	place(fmt.Sprint("left", p.Left), 57, 144)
	if p.Click > 0 {
		place(fmt.Sprint("click", p.Click), 170, 144)
	} else {
		place(fmt.Sprint("right", p.Right), 170, 144)
	}
	return a.frame
}
