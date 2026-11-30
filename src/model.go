// Package main implements the shared animation engine and the native Windows shell.
package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"time"
)

type Settings struct {
	Pet            string
	Size           int   // logical width in device-independent pixels
	X, Y           int32 // physical desktop coordinates can be negative
	Placed, Locked bool
}

func defaults() Settings { return Settings{Pet: "cat", Size: 272} }
func load(path string) Settings {
	s := defaults()
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &s) != nil {
		return defaults()
	}
	if s.Pet != "dog" {
		s.Pet = "cat"
	}
	if s.Size != 208 && s.Size != 352 && s.Size != 272 {
		s.Size = 272
	}
	return s
}
func save(path string, s Settings) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	tmp, e := os.CreateTemp(filepath.Dir(path), ".settings-*")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	_, e = tmp.Write(b)
	ce := tmp.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(tmp.Name(), path)
}

type Motion struct {
	tapStart, timeDown, released time.Time
	right, nextRight             bool
	buttons                      uint16 // currently held mouse buttons only
}

func (m *Motion) Tap(now time.Time) {
	rapid := !m.tapStart.IsZero() && now.Sub(m.tapStart) < 60*time.Millisecond
	m.right = m.nextRight && !m.clickActive(now)
	m.nextRight = !m.nextRight
	m.tapStart = now
	// Closely spaced strokes start at contact so even a burst between two
	// monitor refreshes leaves a visible most-recent paw.
	if rapid {
		m.tapStart = now.Add(-30 * time.Millisecond)
	}
}
func (m *Motion) Button(now time.Time, mask uint16, down bool) {
	if down {
		if m.buttons == 0 {
			m.timeDown = now
			m.released = time.Time{}
			if m.right {
				m.tapStart = time.Time{}
			}
		}
		m.buttons |= mask
	} else {
		m.buttons &^= mask
		if m.buttons == 0 && !m.timeDown.IsZero() && m.released.IsZero() {
			m.released = now
		}
	}
}
func ramp(d time.Duration, ms float64) float64 {
	return min(1, max(0, float64(d)/float64(time.Millisecond)/ms))
}
func (m *Motion) click(now time.Time) float64 {
	if m.timeDown.IsZero() {
		return 0
	}
	press := ramp(now.Sub(m.timeDown), 50)
	if m.buttons != 0 {
		return press
	}
	release := m.released
	if earliest := m.timeDown.Add(66 * time.Millisecond); release.Before(earliest) {
		release = earliest
	}
	return press * (1 - ramp(now.Sub(release), 75))
}
func (m *Motion) clickActive(now time.Time) bool { return m.buttons != 0 || m.click(now) > 0 }

type Pose struct {
	Left, Right, Click, LookX, LookY int
	Blink                            bool
}

func (m *Motion) pose(now time.Time) Pose {
	var p Pose
	age := now.Sub(m.tapStart)
	if !m.tapStart.IsZero() && age >= 0 && age < 124*time.Millisecond {
		depth := ramp(age, 30) * (1 - ramp(age-48*time.Millisecond, 76))
		level := int(math.Round(6 * depth))
		if m.right {
			p.Right = level
		} else {
			p.Left = level
		}
	}
	p.Click = int(math.Round(6 * m.click(now)))
	return p
}
func gaze(dx, dy, unit float64) (int, int) {
	length := math.Max(1, math.Hypot(dx, dy)/unit)
	return int(math.Round(3 * dx / unit / length)), int(math.Round(2 * dy / unit / length))
}
