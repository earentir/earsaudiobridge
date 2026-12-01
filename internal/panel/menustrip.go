package panel

import (
	"github.com/gogpu/ui/core/menu"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

const (
	barH     float32 = 32
	barItemW float32 = 72
)

// menuStrip is File (dropdown) + Settings (opens the page, no submenu).
type menuStrip struct {
	widget.WidgetBase
	file       *menu.ContextMenu
	onSettings func()
	hover      int
}

func newMenuStrip(hide, quit, onSettings func()) *menuStrip {
	s := &menuStrip{
		hover:      -1,
		onSettings: onSettings,
		file: menu.NewContextMenu(
			[]menu.MenuItem{
				menu.Item("Hide", "", hide),
				menu.Sep(),
				menu.Item("Exit", "", quit),
			},
			menu.ContextPainterOpt(menuPainter{}),
		),
	}
	s.SetVisible(true)
	s.SetEnabled(true)
	return s
}

func (s *menuStrip) Layout(_ widget.Context, cons geometry.Constraints) geometry.Size {
	w := cons.MaxWidth
	if w <= 0 || w > 100000 {
		w = panelW
	}
	return cons.Constrain(geometry.Sz(w, barH))
}

func (s *menuStrip) itemRect(i int) geometry.Rect {
	b := s.Bounds()
	x := b.Min.X + float32(i)*barItemW
	return geometry.Rect{Min: geometry.Pt(x, b.Min.Y), Max: geometry.Pt(x+barItemW, b.Max.Y)}
}

func (s *menuStrip) indexAt(p geometry.Point) int {
	for i := 0; i < 2; i++ {
		if s.itemRect(i).Contains(p) {
			return i
		}
	}
	return -1
}

func (s *menuStrip) Draw(_ widget.Context, canvas widget.Canvas) {
	cs := look.cs()
	b := s.Bounds()
	canvas.DrawRect(b, cs.SurfaceSecondary)
	canvas.DrawRect(geometry.Rect{Min: geometry.Pt(b.Min.X, b.Max.Y-1), Max: b.Max}, cs.StrokeDefault)
	labels := []string{"File", "Settings"}
	openFile := s.file != nil && s.file.IsOpen()
	for i, label := range labels {
		r := s.itemRect(i)
		if (i == 0 && openFile) || i == s.hover {
			canvas.DrawRect(r, cs.FillSecond)
		}
		canvas.DrawText(label, r, 13, cs.OnSurface, false, widget.TextAlignCenter)
	}
}

func (s *menuStrip) Event(ctx widget.Context, e event.Event) bool {
	ev, ok := e.(*event.MouseEvent)
	if !ok {
		return false
	}
	if !s.Bounds().Contains(ev.Position) {
		return false
	}
	switch ev.MouseType {
	case event.MouseMove:
		i := s.indexAt(ev.Position)
		if i != s.hover {
			s.hover = i
			s.SetNeedsRedraw(true)
		}
		return true
	case event.MouseLeave:
		s.hover = -1
		s.SetNeedsRedraw(true)
		return true
	case event.MousePress:
		if ev.Button != event.ButtonLeft {
			return false
		}
		switch s.indexAt(ev.Position) {
		case 0:
			if s.file.IsOpen() {
				s.file.Hide(ctx)
			} else {
				r := s.itemRect(0)
				s.file.Show(ctx, geometry.Pt(r.Min.X, r.Max.Y))
			}
			s.SetNeedsRedraw(true)
			return true
		case 1:
			if s.file.IsOpen() {
				s.file.Hide(ctx)
			}
			if s.onSettings != nil {
				s.onSettings()
			}
			s.SetNeedsRedraw(true)
			return true
		}
	}
	return false
}
