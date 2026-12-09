//go:build windows || cgo

package gui

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget/material"
)

// 极域风格配色：浅灰白底 + 品牌蓝 + 紧凑控件。
var (
	cBlue        = color.NRGBA{R: 22, G: 119, B: 232, A: 255}
	cBlueSoft    = color.NRGBA{R: 228, G: 240, B: 252, A: 255}
	cWhite       = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	cTitleBg     = color.NRGBA{R: 240, G: 243, B: 247, A: 255}
	cPanelBg     = color.NRGBA{R: 246, G: 248, B: 251, A: 255}
	cCardBg      = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	cLine        = color.NRGBA{R: 214, G: 220, B: 228, A: 255}
	cText        = color.NRGBA{R: 32, G: 38, B: 48, A: 255}
	cTextSub     = color.NRGBA{R: 110, G: 118, B: 130, A: 255}
	cGreen       = color.NRGBA{R: 38, G: 176, B: 92, A: 255}
	cRed         = color.NRGBA{R: 226, G: 68, B: 68, A: 255}
	cTransparent = color.NRGBA{}
)

// fillRect fills the current constraints min box with a rounded rectangle.
func fillRect(gtx layout.Context, col color.NRGBA, r int) layout.Dimensions {
	w, h := gtx.Constraints.Min.X, gtx.Constraints.Min.Y
	fillBox(gtx, col, w, h, r)
	return layout.Dimensions{Size: gtx.Constraints.Min}
}

// fillBox fills a w×h rounded rectangle at current origin.
func fillBox(gtx layout.Context, col color.NRGBA, w, h, r int) {
	if w <= 0 || h <= 0 {
		return
	}
	rect := image.Rect(0, 0, w, h)
	paint.FillShape(gtx.Ops, col, clip.UniformRRect(rect, r).Op(gtx.Ops))
}

// line draws a 1px horizontal separator of width w.
func line(gtx layout.Context, col color.NRGBA, w int) {
	if w <= 0 {
		return
	}
	paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(0, 0, w, 1)).Op())
}

// fixed forces a widget to report exactly w×h dimensions. Gio's Flex needs
// this for rigid children that would otherwise report content-based sizes.
func fixed(w, h int, wgt layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Exact(image.Pt(w, h))
		wgt(gtx)
		return layout.Dimensions{Size: image.Pt(w, h)}
	}
}

// labelTheme is a shared Material theme used for text labels.
var labelTheme = newLabelTheme()

func newLabelTheme() *material.Theme {
	t := material.NewTheme()
	t.Fg = cText
	t.Bg = cCardBg
	t.ContrastFg = cWhite
	t.ContrastBg = cBlue
	t.TextSize = 13
	return t
}
