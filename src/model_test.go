package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestKeyboard(t *testing.T) {
	var m Motion
	n := time.Now()
	m.Tap(n)
	if p := m.pose(n.Add(35 * time.Millisecond)); p.Left != 6 || p.Right != 0 {
		t.Fatal(p)
	}
	n = n.Add(150 * time.Millisecond)
	m.Tap(n)
	if p := m.pose(n.Add(35 * time.Millisecond)); p.Right != 6 || p.Left != 0 {
		t.Fatal(p)
	}
	for i := 0; i < 10000; i++ {
		n = n.Add(time.Millisecond)
		m.Tap(n)
	}
	if p := m.pose(n.Add(125 * time.Millisecond)); p != (Pose{}) {
		t.Fatal("input backlog", p)
	}
}
func TestMouseOwnsRightPaw(t *testing.T) {
	var m Motion
	n := time.Now()
	m.Button(n, 1, true)
	m.Button(n, 2, true)
	m.Button(n, 1, false)
	for i := 0; i < 3; i++ {
		m.Tap(n)
		p := m.pose(n.Add(time.Second / 22))
		if p.Right != 0 || p.Left == 0 || p.Click == 0 {
			t.Fatal(p)
		}
	}
	if p := m.pose(n.Add(time.Minute)); p.Click != 6 {
		t.Fatal(p)
	}
	m.Button(n.Add(time.Minute), 2, false)
	if p := m.pose(n.Add(time.Minute + 100*time.Millisecond)); p.Click != 0 {
		t.Fatal(p)
	}
	m.Button(n, 1, true)
	m.Button(n.Add(time.Millisecond), 1, false)
	if p := m.pose(n.Add(60 * time.Millisecond)); p.Click != 6 {
		t.Fatal("short click", p)
	}
}
func TestSettings(t *testing.T) {
	file := filepath.Join(t.TempDir(), "pet", "settings.json")
	s := Settings{"dog", 352, -960, 130, true, true}
	if e := save(file, s); e != nil {
		t.Fatal(e)
	}
	if got := load(file); got != s {
		t.Fatal(got)
	}
	s.Size = 208
	if e := save(file, s); e != nil || load(file) != s {
		t.Fatal(e)
	}
	os.WriteFile(file, []byte("{"), 0600)
	if load(file) != defaults() {
		t.Fatal("corrupt settings")
	}
}
func TestArt(t *testing.T) {
	for _, pet := range []string{"cat", "dog"} {
		for _, w := range []int{208, 272, 352, 528} {
			a, e := newArt(w, pet)
			if e != nil {
				t.Fatal(e)
			}
			idle := append([]byte(nil), a.render(Pose{}).Pix...)
			for _, p := range []Pose{{Left: 6}, {Right: 6}, {Click: 6}} {
				frame := a.render(p)
				cut := a.px(143) * frame.Stride
				if !bytes.Equal(idle[:cut], frame.Pix[:cut]) || bytes.Equal(idle[cut:], frame.Pix[cut:]) {
					t.Fatal("unstable face or missing paw", pet, w, p)
				}
				if frame.RGBAAt(0, 0).A != 0 {
					t.Fatal("opaque canvas")
				}
				// Check that the moving paw covers its designated key or mouse hit point.
				x, y := 90, 189
				if p.Right != 0 {
					x = 196
				}
				if p.Click != 0 {
					x, y = 255, 193
				}
				i := frame.PixOffset(a.px(float64(x)), a.px(float64(y)))
				if bytes.Equal(idle[i:i+4], frame.Pix[i:i+4]) {
					t.Fatal("missed contact", pet, w, p)
				}
			}
		}
	}
}
func TestGaze(t *testing.T) {
	x, y := gaze(-2000, 0, 80)
	if x != -3 || y != 0 {
		t.Fatal(x, y)
	}
	x, y = gaze(0, 2000, 80)
	if x != 0 || y != 2 {
		t.Fatal(x, y)
	}
}
func TestExportPreview(t *testing.T) {
	dest := os.Getenv("PAW_PREVIEW")
	if dest == "" {
		t.Skip("optional contact sheet")
	}
	sheet := image.NewRGBA(image.Rect(0, 0, 816, 408))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{246, 241, 231, 255}), image.Point{}, draw.Src)
	for row, pet := range []string{"cat", "dog"} {
		a, e := newArt(272, pet)
		if e != nil {
			t.Fatal(e)
		}
		for col, p := range []Pose{{}, {Left: 6, LookX: -2}, {Click: 6, LookX: 3, Blink: row == 1}} {
			im := a.render(p)
			draw.Draw(sheet, im.Bounds().Add(image.Pt(col*272, row*204)), im, image.Point{}, draw.Over)
		}
	}
	f, e := os.Create(dest)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if e = png.Encode(f, sheet); e != nil {
		t.Fatal(e)
	}
}

func TestRawAdapter(t *testing.T) {
	var a, b Motion
	n := time.Now()
	key := make([]byte, 40)
	key[0] = 1
	key[30] = 65
	decodeInput(key, n, &a)
	key[30] = 90
	decodeInput(key, n, &b)
	if a != b || a.tapStart != n {
		t.Fatal("key identities should produce identical taps")
	}
	key[26] = 1
	decodeInput(key, n.Add(time.Second), &a)
	if a != b {
		t.Fatal("release counted as another tap")
	}
	mouse := make([]byte, 48)
	mouse[28] = 1
	decodeInput(mouse, n, &a)
	if a.buttons != 1 {
		t.Fatal(a.buttons)
	}
	mouse[28] = 2
	decodeInput(mouse, n, &a)
	if a.buttons != 0 {
		t.Fatal("button remains held")
	}
}

func TestBurstVisible(t *testing.T) {
	var m Motion
	n := time.Now()
	for i := 0; i < 1000; i++ {
		n = n.Add(time.Millisecond)
		m.Tap(n)
	}
	if p := m.pose(n); p.Left+p.Right != 6 {
		t.Fatal("fast taps collapsed to idle", p)
	}
}
