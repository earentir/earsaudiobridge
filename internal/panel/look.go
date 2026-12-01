package panel

import (
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/collapsible"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/menu"
	"github.com/gogpu/ui/core/progressbar"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/theme"
	"github.com/gogpu/ui/theme/fluent"
	"github.com/gogpu/ui/widget"
)

// look is Fluent light/dark from the OS preference (fluent.NewTheme / NewDarkTheme).
var look = newLook(osPrefersDark())

type fluentLook struct {
	theme *fluent.Theme
	ui    *theme.Theme
}

func newLook(dark bool) *fluentLook {
	var ft *fluent.Theme
	if dark {
		ft = fluent.NewDarkTheme()
	} else {
		ft = fluent.NewTheme()
	}
	return &fluentLook{theme: ft, ui: ft.AsTheme()}
}

func (l *fluentLook) cs() fluent.ColorScheme { return l.theme.Colors }

func (l *fluentLook) button(opts ...button.Option) *button.Widget {
	opts = append([]button.Option{button.PainterOpt(fluent.ButtonPainter{Theme: l.theme})}, opts...)
	return button.New(opts...)
}

func (l *fluentLook) checkbox(opts ...checkbox.Option) *checkbox.Widget {
	opts = append([]checkbox.Option{checkbox.PainterOpt(fluent.CheckboxPainter{Theme: l.theme})}, opts...)
	return checkbox.New(opts...)
}

func (l *fluentLook) dropdown(opts ...dropdown.Option) *dropdown.Widget {
	opts = append([]dropdown.Option{dropdown.PainterOpt(fluent.DropdownPainter{Theme: l.theme})}, opts...)
	return dropdown.New(opts...)
}

func (l *fluentLook) slider(opts ...slider.Option) *slider.Widget {
	opts = append([]slider.Option{slider.PainterOpt(fluent.SliderPainter{Theme: l.theme})}, opts...)
	return slider.New(opts...)
}

func (l *fluentLook) field(opts ...textfield.Option) *textfield.Widget {
	opts = append([]textfield.Option{textfield.PainterOpt(fluent.TextFieldPainter{Theme: l.theme})}, opts...)
	return textfield.New(opts...)
}

func (l *fluentLook) scroll(content widget.Widget) widget.Widget {
	return scrollview.New(content, scrollview.DirectionOpt(scrollview.Vertical), scrollview.PainterOpt(fluent.ScrollbarPainter{Theme: l.theme}))
}

func (l *fluentLook) group(title string, content widget.Widget) widget.Widget {
	return collapsible.New(
		collapsible.Title(title),
		collapsible.Content(content),
		collapsible.Expanded(true),
		collapsible.Animated(false),
		collapsible.HeaderHeight(32),
		collapsible.PainterOpt(fluentCollapsible{theme: l.theme}),
	)
}

func (l *fluentLook) peakBar() progressbar.ProgressBarColorScheme {
	cs := l.cs()
	return progressbar.ProgressBarColorScheme{
		Bar:   cs.Accent,
		Track: cs.FillTertiary,
		Label: cs.OnSurfaceSecond,
	}
}

// fluentCollapsible paints section headers with Fluent ColorScheme tokens.
// fluent.Theme has no CollapsiblePainter (gallery falls back to DefaultPainter,
// whose title is hardcoded near-black).
type fluentCollapsible struct {
	theme *fluent.Theme
}

func (p fluentCollapsible) PaintHeader(canvas widget.Canvas, s collapsible.HeaderState) {
	if s.Bounds.IsEmpty() || p.theme == nil {
		return
	}
	cs := p.theme.Colors
	bg := cs.SurfaceSecondary
	if s.Pressed {
		bg = cs.FillTertiary
	} else if s.Hovered {
		bg = cs.FillSecond
	}
	canvas.DrawRect(s.Bounds, bg)

	arrow := cs.OnSurfaceSecond
	h := s.Bounds.Height()
	iconSize := h * 0.7
	if iconSize > 16 {
		iconSize = 16
	}
	x := s.Bounds.Min.X + 8
	y := s.Bounds.Min.Y + (h-iconSize)/2
	data := icon.ChevronRight
	if s.ArrowProgress > 0.5 {
		data = icon.ChevronDown
	}
	icon.Draw(canvas, data, geometry.NewRect(x, y, iconSize, iconSize), arrow)

	if s.Title != "" {
		titleBounds := geometry.NewRect(s.Bounds.Min.X+32, s.Bounds.Min.Y, s.Bounds.Width()-40, h)
		canvas.DrawText(s.Title, titleBounds, 14, cs.OnSurface, true, widget.TextAlignLeft)
	}
	if s.Focused {
		canvas.StrokeRect(s.Bounds, cs.StrokeFocus, 2)
	}
}

type menuPainter struct{}

func (menuPainter) PaintMenuBar(canvas widget.Canvas, st *menu.MenuBarPaintState) {
	if st.Bounds.IsEmpty() {
		return
	}
	cs := look.cs()
	canvas.DrawRect(st.Bounds, cs.SurfaceSecondary)
	canvas.DrawRect(geometry.Rect{Min: geometry.Pt(st.Bounds.Min.X, st.Bounds.Max.Y-1), Max: st.Bounds.Max}, cs.StrokeDefault)
	for i, m := range st.Menus {
		if i >= len(st.MenuRects) {
			break
		}
		r := st.MenuRects[i]
		switch i {
		case st.OpenIndex, st.HoveredIndex:
			canvas.DrawRect(r, cs.FillSecond)
		}
		canvas.DrawText(m.Label, r, 13, cs.OnSurface, false, widget.TextAlignCenter)
	}
}

func (menuPainter) PaintMenu(canvas widget.Canvas, st *menu.MenuPaintState) {
	if st.Bounds.IsEmpty() {
		return
	}
	cs := look.cs()
	shadow := geometry.Rect{
		Min: geometry.Pt(st.Bounds.Min.X+2, st.Bounds.Min.Y+2),
		Max: geometry.Pt(st.Bounds.Max.X+2, st.Bounds.Max.Y+2),
	}
	canvas.DrawRoundRect(shadow, cs.Shadow, 4)
	canvas.DrawRoundRect(st.Bounds, cs.SurfaceSecondary, 4)
	canvas.StrokeRoundRect(st.Bounds, cs.StrokeDefault, 4, 1)
	canvas.PushClip(st.Bounds)
	defer canvas.PopClip()
	y := st.Bounds.Min.Y + 4
	for i, item := range st.Items {
		if item.IsSeparator() {
			mid := y + st.SeparatorHeight/2
			canvas.DrawLine(geometry.Pt(st.Bounds.Min.X+12, mid), geometry.Pt(st.Bounds.Max.X-12, mid), cs.StrokeDefault, 1)
			y += st.SeparatorHeight
			continue
		}
		itemRect := geometry.Rect{Min: geometry.Pt(st.Bounds.Min.X, y), Max: geometry.Pt(st.Bounds.Max.X, y+st.ItemHeight)}
		if i == st.HighlightedIndex && !item.Disabled {
			canvas.DrawRect(itemRect, cs.FillSecond)
		}
		col := cs.OnSurface
		if item.Disabled {
			col = cs.OnSurfaceSecond
		}
		label := geometry.Rect{
			Min: geometry.Pt(itemRect.Min.X+16, itemRect.Min.Y),
			Max: geometry.Pt(itemRect.Max.X-16, itemRect.Max.Y),
		}
		canvas.DrawText(item.Label, label, 13, col, false, widget.TextAlignLeft)
		y += st.ItemHeight
	}
}
