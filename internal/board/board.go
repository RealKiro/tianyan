// Package board renders shared-whiteboard strokes into JPEG frames that can
// be fed to the display window. It is pure Go (no cgo) so it works on every
// student platform, including the cross-compiled 信创 builds.
package board

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math"
	"strconv"
	"sync"

	"tianyan/internal/protocol"
)

const (
	width  = 1280
	height = 720
)

// Canvas accumulates strokes and produces a fresh JPEG after each update.
type Canvas struct {
	mu      sync.Mutex
	strokes []protocol.BoardStroke
}

// New returns an empty canvas.
func New() *Canvas { return &Canvas{} }

// Apply applies an incremental stroke. Clear wipes the whole board.
func (c *Canvas) Apply(s protocol.BoardStroke) {
	c.mu.Lock()
	if s.Clear {
		c.strokes = nil
	} else if len(s.Points) > 0 {
		c.strokes = append(c.strokes, s)
		if len(c.strokes) > 4096 {
			c.strokes = c.strokes[len(c.strokes)-4096:]
		}
	}
	c.mu.Unlock()
}

// Empty reports whether the canvas currently has any strokes.
func (c *Canvas) Empty() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.strokes) == 0
}

// Render draws all strokes onto a white canvas and returns a JPEG frame.
func (c *Canvas) Render() ([]byte, error) {
	c.mu.Lock()
	strokes := append([]protocol.BoardStroke(nil), c.strokes...)
	c.mu.Unlock()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)

	for _, s := range strokes {
		col := parseColor(s.Color)
		lineWidth := s.Width
		if lineWidth <= 0 {
			lineWidth = 4
		}
		drawStroke(img, s.Points, col, lineWidth)
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func parseColor(s string) color.RGBA {
	switch s {
	case "red", "红":
		return color.RGBA{220, 40, 40, 255}
	case "green", "绿":
		return color.RGBA{40, 170, 70, 255}
	case "blue", "蓝":
		return color.RGBA{40, 100, 220, 255}
	}
	if len(s) == 7 && s[0] == '#' {
		r, e1 := strconv.ParseUint(s[1:3], 16, 8)
		g, e2 := strconv.ParseUint(s[3:5], 16, 8)
		b, e3 := strconv.ParseUint(s[5:7], 16, 8)
		if e1 == nil && e2 == nil && e3 == nil {
			return color.RGBA{uint8(r), uint8(g), uint8(b), 255}
		}
	}
	return color.RGBA{30, 30, 30, 255}
}

// drawStroke rasterizes a polyline as a sequence of filled discs along each
// segment. Round caps and joins make it visually equivalent to a pen stroke.
func drawStroke(img *image.RGBA, pts [][2]float64, col color.RGBA, lineWidth int) {
	if len(pts) == 0 {
		return
	}
	radius := float64(lineWidth) / 2
	if len(pts) == 1 {
		x, y := toPixel(pts[0])
		disc(img, x, y, radius, col)
		return
	}
	for i := 1; i < len(pts); i++ {
		x0, y0 := toPixel(pts[i-1])
		x1, y1 := toPixel(pts[i])
		steps := int(math.Hypot(float64(x1-x0), float64(y1-y0)) / math.Max(radius, 1))
		if steps < 1 {
			steps = 1
		}
		for s := 0; s <= steps; s++ {
			t := float64(s) / float64(steps)
			x := int(float64(x0) + float64(x1-x0)*t)
			y := int(float64(y0) + float64(y1-y0)*t)
			disc(img, x, y, radius, col)
		}
	}
}

func disc(img *image.RGBA, cx, cy int, radius float64, col color.RGBA) {
	r := int(math.Ceil(radius))
	r2 := radius * radius
	for dy := -r; dy <= r; dy++ {
		y := cy + dy
		if y < 0 || y >= height {
			continue
		}
		for dx := -r; dx <= r; dx++ {
			x := cx + dx
			if x < 0 || x >= width {
				continue
			}
			if float64(dx*dx+dy*dy) <= r2 {
				img.SetRGBA(x, y, col)
			}
		}
	}
}

func toPixel(p [2]float64) (int, int) {
	x, y := p[0], p[1]
	if x >= 0 && x <= 1 {
		x *= width
	}
	if y >= 0 && y <= 1 {
		y *= height
	}
	return int(x), int(y)
}
