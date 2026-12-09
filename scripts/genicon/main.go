// Command genicon renders the TianYan classroom icon (matching
// assets/icons/tianyan-classroom.svg) into a multi-size Windows .ico and a
// PNG for app bundles. Pure Go standard library: no cgo, no external tools.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

var (
	blue  = color.NRGBA{R: 22, G: 119, B: 232, A: 255}
	white = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
)

func main() {
	out := "."
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		fatal(err)
	}

	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	// PNG images for ICO (Vista+ supports PNG-compressed icons).
	var pngs [][]byte
	for _, s := range sizes {
		img := render(s)
		b, err := encodePNG(img)
		if err != nil {
			fatal(err)
		}
		pngs = append(pngs, b)
	}

	// ICO header: reserved=0, type=1, count=n
	ico := make([]byte, 6+16*len(sizes))
	binary.LittleEndian.PutUint16(ico[0:2], 0)
	binary.LittleEndian.PutUint16(ico[2:4], 1)
	binary.LittleEndian.PutUint16(ico[4:6], uint16(len(sizes)))
	offset := 6 + 16*len(sizes)
	for i, s := range sizes {
		e := ico[6+i*16 : 6+(i+1)*16]
		dim := byte(s)
		if s == 256 {
			dim = 0
		}
		e[0], e[1], e[2], e[3] = dim, dim, 0, 0
		binary.LittleEndian.PutUint16(e[4:6], 1)  // planes
		binary.LittleEndian.PutUint16(e[6:8], 32) // bpp
		binary.LittleEndian.PutUint32(e[8:12], uint32(len(pngs[i])))
		binary.LittleEndian.PutUint32(e[12:16], uint32(offset))
		offset += len(pngs[i])
	}
	for _, b := range pngs {
		ico = append(ico, b...)
	}

	icoPath := filepath.Join(out, "tianyan.ico")
	if err := os.WriteFile(icoPath, ico, 0644); err != nil {
		fatal(err)
	}

	// Also write a 512px PNG (app bundles, Gio appicon, NSIS).
	big := render(512)
	bigPNG, err := encodePNG(big)
	if err != nil {
		fatal(err)
	}
	pngPath := filepath.Join(out, "tianyan.png")
	if err := os.WriteFile(pngPath, bigPNG, 0644); err != nil {
		fatal(err)
	}
	fmt.Printf("generated %s (%d bytes) and %s (%d bytes)\n", icoPath, len(ico), pngPath, len(bigPNG))
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// render draws: blue rounded square, white eye outline + pupil, projector
// stand (matches assets/icons/tianyan-classroom.svg).
func render(n int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	draw.Draw(img, img.Bounds(), image.Transparent, image.Point{}, draw.Src)

	// rounded square background
	radius := int(math.Round(float64(n) * 0.19))
	roundRect(img, 0, 0, n, n, radius, blue, true)

	// eye almond: two arcs approximated by a lens shape
	stroke := int(math.Round(float64(n) * 0.045))
	// white eye lens (ellipse-ish), center at (0.5n, 0.48n)
	fillEllipseOutline(img, int(float64(n)*0.5), int(float64(n)*0.46),
		int(float64(n)*0.34), int(float64(n)*0.19), stroke, white)
	// pupil: blue ring + white center
	fillDisc(img, int(float64(n)*0.5), int(float64(n)*0.46), int(float64(n)*0.10), white)
	fillDisc(img, int(float64(n)*0.5), int(float64(n)*0.46), int(float64(n)*0.045), blue)

	// projector / stand lines near bottom
	lineW := int(math.Round(float64(n) * 0.03))
	y1 := int(float64(n) * 0.72)
	lineH(img, int(float64(n)*0.27), int(float64(n)*0.73), y1, lineW, white)
	// base
	lineH(img, int(float64(n)*0.24), int(float64(n)*0.76), int(float64(n)*0.80), lineW, white)
	// small feet
	lineV(img, int(float64(n)*0.30), int(float64(n)*0.78), int(float64(n)*0.85), lineW, white)
	lineV(img, int(float64(n)*0.70), int(float64(n)*0.78), int(float64(n)*0.85), lineW, white)
	return img
}

func setPx(img *image.NRGBA, x, y int, c color.NRGBA) {
	if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
		return
	}
	img.SetNRGBA(x, y, c)
}

func roundRect(img *image.NRGBA, x0, y0, x1, y1, r int, c color.NRGBA, fill bool) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			in := true
			cx, cy := 0, 0
			if x < x0+r {
				cx = x0 + r
			} else if x >= x1-r {
				cx = x1 - r
			} else {
				cx = x
			}
			if y < y0+r {
				cy = y0 + r
			} else if y >= y1-r {
				cy = y1 - r
			} else {
				cy = y
			}
			if (x < x0+r || x >= x1-r) && (y < y0+r || y >= y1-r) {
				dx, dy := x-cx, y-cy
				if dx*dx+dy*dy > r*r {
					in = false
				}
			}
			if in && fill {
				setPx(img, x, y, c)
			}
		}
	}
}

func fillDisc(img *image.NRGBA, cx, cy, r int, c color.NRGBA) {
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= r*r {
				setPx(img, x, y, c)
			}
		}
	}
}

func fillEllipseOutline(img *image.NRGBA, cx, cy, rx, ry, stroke int, c color.NRGBA) {
	for y := cy - ry - stroke; y <= cy+ry+stroke; y++ {
		for x := cx - rx - stroke; x <= cx+rx+stroke; x++ {
			dx := float64(x-cx) / float64(rx)
			dy := float64(y-cy) / float64(ry)
			d := dx*dx + dy*dy
			if d <= 1.0 && d >= 0.72 {
				setPx(img, x, y, c)
			}
		}
	}
}

func lineH(img *image.NRGBA, x0, x1, y, w int, c color.NRGBA) {
	for yy := y - w/2; yy <= y+w/2; yy++ {
		for x := x0; x <= x1; x++ {
			setPx(img, x, yy, c)
		}
	}
}

func lineV(img *image.NRGBA, x, y0, y1, w int, c color.NRGBA) {
	for yy := y0; yy <= y1; yy++ {
		for xx := x - w/2; xx <= x+w/2; xx++ {
			setPx(img, xx, yy, c)
		}
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "genicon:", err)
	os.Exit(1)
}
