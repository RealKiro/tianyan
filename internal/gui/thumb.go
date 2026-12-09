//go:build windows || cgo

package gui

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"sync"

	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/widget"
)

// thumbCache decodes JPEG frames once per id+generation to avoid decoding on
// every 60fps frame.
type thumbCache struct {
	mu sync.Mutex
	m  map[string]cachedThumb
}

type cachedThumb struct {
	raw []byte
	img widget.Image
}

var thumbs = &thumbCache{m: map[string]cachedThumb{}}

func drawThumb(gtx layout.Context, id string, jpg []byte) layout.Dimensions {
	c := gtx.Constraints.Min
	if c.X <= 0 {
		c.X = gtx.Dp(120)
	}
	if c.Y <= 0 {
		c.Y = gtx.Dp(80)
	}
	if len(jpg) == 0 {
		fillBox(gtx, color.NRGBA{R: 238, G: 242, B: 247, A: 255}, c.X, c.Y, 4)
		return layout.Dimensions{Size: c}
	}

	im := thumbs.get(id, jpg)
	if im == nil {
		fillBox(gtx, color.NRGBA{R: 238, G: 242, B: 247, A: 255}, c.X, c.Y, 4)
		return layout.Dimensions{Size: c}
	}
	im.Fit = widget.Cover
	return im.Layout(gtx)
}

func (tc *thumbCache) get(id string, raw []byte) *widget.Image {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if v, ok := tc.m[id]; ok && bytes.Equal(v.raw, raw) {
		return &v.img
	}
	img, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	rgba := image.NewRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
	v := cachedThumb{
		raw: append([]byte(nil), raw...),
		img: widget.Image{Src: paint.NewImageOp(rgba), Fit: widget.Cover},
	}
	tc.m[id] = v
	return &v.img
}
