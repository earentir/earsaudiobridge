package panel

import (
	"fmt"

	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

var (
	colBG    = widget.Hex(0x14161A)
	colPanel = widget.Hex(0x1C1F25)
	colText  = widget.Hex(0xD7DAE0)
	colDim   = widget.Hex(0x7D838D)
	colVU    = widget.Hex(0xE8A13C)
	colHot   = widget.Hex(0xD0543A)
	colTrack = widget.Hex(0x0F1114)
	colLine  = widget.Hex(0x2B2F37)
)

// statsView paints the stat cards. Peak meters are drawn here because they are not input controls.
type statsView struct {
	widget.WidgetBase
	snap Snapshot
}

func newStatsView() *statsView {
	v := &statsView{}
	v.SetVisible(true)
	v.SetEnabled(true)
	return v
}

func (v *statsView) set(s Snapshot) {
	v.snap = s
	v.SetNeedsRedraw(true)
}

func (v *statsView) Layout(_ widget.Context, cons geometry.Constraints) geometry.Size {
	width := cons.MaxWidth
	if width <= 0 || width > 100000 {
		width = 920
	}
	h := v.contentHeight(width)
	return cons.Constrain(geometry.Sz(width, h))
}

func (v *statsView) Draw(_ widget.Context, canvas widget.Canvas) {
	b := v.Bounds()
	y := b.Min.Y
	if v.snap.Err != "" {
		canvas.DrawText(v.snap.Err, geometry.NewRect(b.Min.X, y, b.Width(), 18), 12, colHot, false, widget.TextAlignLeft)
		y += 20
	}
	if len(v.snap.Cards) == 0 && v.snap.Err == "" {
		canvas.DrawText("Waiting for the dashboard…", geometry.NewRect(b.Min.X, y, b.Width(), 18), 12, colDim, false, widget.TextAlignLeft)
		return
	}
	width := b.Width()
	cardW := width
	if len(v.snap.Cards) > 1 && width > 640 {
		cardW = (width - 8) / 2
	}
	rowY := y
	rowH := float32(0)
	for i, card := range v.snap.Cards {
		h := cardHeight(card)
		x := b.Min.X
		if cardW < width && i%2 == 1 {
			x = b.Min.X + cardW + 8
		} else if i > 0 {
			rowY += rowH + 8
			rowH = h
		} else {
			rowH = h
		}
		if h > rowH {
			rowH = h
		}
		drawCard(canvas, card, x, rowY, cardW, h)
	}
	y = rowY + rowH + 8
	if v.snap.FormatLine != "" {
		canvas.DrawText(v.snap.FormatLine, geometry.NewRect(b.Min.X, y, width, 16), 11, colDim, false, widget.TextAlignLeft)
	}
}

func (v *statsView) Event(widget.Context, event.Event) bool { return false }

func (v *statsView) contentHeight(width float32) float32 {
	h := float32(4)
	if v.snap.Err != "" {
		h += 20
	}
	if len(v.snap.Cards) == 0 {
		h += 24
	} else if width > 640 && len(v.snap.Cards) > 1 {
		for i := 0; i < len(v.snap.Cards); i += 2 {
			a := cardHeight(v.snap.Cards[i])
			b := float32(0)
			if i+1 < len(v.snap.Cards) {
				b = cardHeight(v.snap.Cards[i+1])
			}
			if b > a {
				a = b
			}
			h += a + 8
		}
	} else {
		for _, c := range v.snap.Cards {
			h += cardHeight(c) + 8
		}
	}
	if v.snap.FormatLine != "" {
		h += 18
	}
	if h < 40 {
		h = 40
	}
	return h
}

func cardHeight(c Card) float32 {
	return 12 + 16 + float32(len(c.Rows))*18 + 8
}

func drawCard(canvas widget.Canvas, card Card, x, y, w, h float32) {
	r := geometry.NewRect(x, y, w, h)
	canvas.DrawRect(r, colPanel)
	canvas.StrokeRect(r, colLine, 1)
	canvas.DrawText(card.Title, geometry.NewRect(x+8, y+6, w-16, 14), 11, colDim, true, widget.TextAlignLeft)
	yy := y + 24
	for _, row := range card.Rows {
		if row.Label == "Peak" {
			canvas.DrawText("PEAK", geometry.NewRect(x+8, yy, 48, 14), 11, colDim, false, widget.TextAlignLeft)
			pct := pctLevel(row.Peak)
			barX := x + 64
			barW := w - 120
			if barW < 20 {
				barW = 20
			}
			canvas.DrawRect(geometry.NewRect(barX, yy+4, barW, 6), colTrack)
			fill := barW * float32(pct) / 100
			col := colVU
			if pct >= 90 {
				col = colHot
			}
			if fill > 0 {
				canvas.DrawRect(geometry.NewRect(barX, yy+4, fill, 6), col)
			}
			canvas.DrawText(fmt.Sprintf("%d%%", pct), geometry.NewRect(x+w-48, yy, 40, 14), 11, colDim, false, widget.TextAlignRight)
		} else if row.Label == "" {
			canvas.DrawText(row.Value, geometry.NewRect(x+8, yy, w-16, 14), 11, colDim, false, widget.TextAlignLeft)
		} else {
			canvas.DrawText(row.Label, geometry.NewRect(x+8, yy, w/2, 14), 11, colDim, false, widget.TextAlignLeft)
			canvas.DrawText(row.Value, geometry.NewRect(x+w/2, yy, w/2-12, 14), 11, colText, false, widget.TextAlignRight)
		}
		yy += 18
	}
}
