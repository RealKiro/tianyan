//go:build windows || cgo

package gui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// iconBtn is a large toolbar button: colored icon tile above a label.
type iconBtn struct {
	Clickable widget.Clickable
	Glyph     string
	Label     string
	Color     color.NRGBA
	Active    bool
}

func (b *iconBtn) Layout(gtx layout.Context) layout.Dimensions {
	const w, h = 66, 58
	return b.Clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		bg := cTransparent
		if b.Active {
			bg = cBlueSoft
		} else if b.Clickable.Hovered() {
			bg = color.NRGBA{R: 238, G: 242, B: 248, A: 255}
		}
		fillBox(gtx, bg, w, h, 6)
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return fixed(26, 26, func(gtx layout.Context) layout.Dimensions {
					fillBox(gtx, b.Color, 26, 26, 7)
					return centerLabel(gtx, b.Glyph, cWhite, 15, font.Bold, 26, 26)
				})(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return fixed(w, 20, func(gtx layout.Context) layout.Dimensions {
					return centerLabel(gtx, b.Label, cText, 10, font.Normal, w, 20)
				})(gtx)
			}),
		)
	})
}

// smallBtn is a compact text button.
type smallBtn struct {
	Clickable widget.Clickable
	Label     string
	Primary   bool
	Active    bool
}

func (b *smallBtn) Layout(gtx layout.Context) layout.Dimensions {
	fg, bg := cText, color.NRGBA{R: 244, G: 246, B: 250, A: 255}
	switch {
	case b.Primary:
		fg, bg = cWhite, cBlue
	case b.Active:
		fg, bg = cBlue, cBlueSoft
	}
	if b.Clickable.Hovered() && !b.Primary {
		bg = color.NRGBA{R: 230, G: 235, B: 242, A: 255}
	}
	return b.Clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		w := len([]rune(b.Label))*11 + 20
		if w < 32 {
			w = 32
		}
		h := 26
		fillBox(gtx, bg, w, h, 6)
		centerLabel(gtx, b.Label, fg, 11, font.Medium, w, h)
		return layout.Dimensions{Size: image.Pt(w, h)}
	})
}

// sideBtn is the left vertical icon button.
type sideBtn struct {
	Clickable widget.Clickable
	Glyph     string
	Label     string
	Active    bool
}

func (b *sideBtn) Layout(gtx layout.Context) layout.Dimensions {
	const w, h = 52, 50
	return b.Clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		bg := cTransparent
		fg := cTextSub
		if b.Active {
			bg, fg = cBlueSoft, cBlue
		} else if b.Clickable.Hovered() {
			bg = color.NRGBA{R: 236, G: 240, B: 246, A: 255}
		}
		fillBox(gtx, bg, w, h, 6)
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return fixed(w, 28, func(gtx layout.Context) layout.Dimensions {
					return centerLabel(gtx, b.Glyph, fg, 17, font.Normal, w, 28)
				})(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return fixed(w, 16, func(gtx layout.Context) layout.Dimensions {
					return centerLabel(gtx, b.Label, fg, 9, font.Normal, w, 16)
				})(gtx)
			}),
		)
	})
}

// toggleRow is one control-center row with allow/deny mini buttons.
type toggleRow struct {
	Label   string
	Allow   widget.Clickable
	Deny    widget.Clickable
	Allowed bool
	Denied  bool
}

func (r *toggleRow) Layout(gtx layout.Context) layout.Dimensions {
	const h = 40
	fillRect(gtx, cCardBg, 7)
	inner := layout.Inset{Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(10), Right: unit.Dp(10)}
	return inner.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return label(gtx, r.Label, cText, 12, font.Medium)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return miniToggle(gtx, &r.Allow, "✓", cGreen, r.Allowed) }),
					layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return miniToggle(gtx, &r.Deny, "✕", cRed, r.Denied) }),
				)
			}),
		)
	})
}

func miniToggle(gtx layout.Context, b *widget.Clickable, glyph string, col color.NRGBA, active bool) layout.Dimensions {
	const sz = 26
	bg := color.NRGBA{R: 244, G: 246, B: 249, A: 255}
	if active {
		bg = col
	}
	return b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fillBox(gtx, bg, sz, sz, 13)
		fg := col
		if active {
			fg = cWhite
		}
		centerLabel(gtx, glyph, fg, 12, font.Bold, sz, sz)
		return layout.Dimensions{Size: image.Pt(sz, sz)}
	})
}

// label renders text at current origin.
func label(gtx layout.Context, text string, col color.NRGBA, sp float32, weight font.Weight) layout.Dimensions {
	ls := material.Label(materialTheme(), unit.Sp(sp), text)
	ls.Color = col
	ls.Font.Weight = weight
	return ls.Layout(gtx)
}

// centerLabel draws text centered inside a w×h box; returns the box size so
// rigid flex children report stable dimensions.
func centerLabel(gtx layout.Context, text string, col color.NRGBA, sp float32, weight font.Weight, w, h int) layout.Dimensions {
	layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return label(gtx, text, col, sp, weight)
	})
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// materialTheme returns the single shared theme (NewTheme loads fonts).
func materialTheme() *material.Theme { return labelTheme }
