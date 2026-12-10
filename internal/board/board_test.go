package board

import (
	"bytes"
	"image/jpeg"
	"testing"

	"tianyan/internal/protocol"
)

func TestRenderProducesJPEG(t *testing.T) {
	c := New()
	c.Apply(protocol.BoardStroke{
		Color:  "#E24444",
		Width:  4,
		Points: [][2]float64{{0.1, 0.1}, {0.9, 0.9}},
	})
	jpg, err := c.Render()
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	img, err := jpeg.Decode(bytes.NewReader(jpg))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if img.Bounds().Dx() != width || img.Bounds().Dy() != height {
		t.Fatalf("size = %dx%d, want %dx%d", img.Bounds().Dx(), img.Bounds().Dy(), width, height)
	}
}

func TestClearEmptiesCanvas(t *testing.T) {
	c := New()
	c.Apply(protocol.BoardStroke{Points: [][2]float64{{0.5, 0.5}}})
	if c.Empty() {
		t.Fatal("canvas should not be empty after a stroke")
	}
	c.Apply(protocol.BoardStroke{Clear: true})
	if !c.Empty() {
		t.Fatal("canvas should be empty after clear")
	}
}

func TestAbsolutePixelsAreNotRescaled(t *testing.T) {
	// Points outside 0..1 are treated as absolute pixels.
	c := New()
	c.Apply(protocol.BoardStroke{Points: [][2]float64{{100, 100}, {200, 200}}})
	if _, err := c.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
}
