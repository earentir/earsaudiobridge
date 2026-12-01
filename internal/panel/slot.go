package panel

import (
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// slot swaps one child when the settings structure changes.
type slot struct {
	widget.WidgetBase
	child widget.Widget
	ctx   widget.Context
}

func newSlot() *slot {
	s := &slot{}
	s.SetVisible(true)
	s.SetEnabled(true)
	return s
}

func (s *slot) set(w widget.Widget) {
	if s.child != nil {
		widget.UnmountTree(s.child)
	}
	s.child = w
	if w != nil {
		if ps, ok := w.(interface{ SetParent(widget.Widget) }); ok {
			ps.SetParent(s)
		}
		if s.IsMounted() && s.ctx != nil {
			widget.MountTree(w, s.ctx)
		}
	}
	s.MarkNeedsLayout()
	s.SetNeedsRedraw(true)
}

func (s *slot) Mount(ctx widget.Context) {
	s.ctx = ctx
	if s.child != nil {
		if ps, ok := s.child.(interface{ SetParent(widget.Widget) }); ok {
			ps.SetParent(s)
		}
		widget.MountTree(s.child, ctx)
	}
}

func (s *slot) Unmount() {}

func (s *slot) Layout(ctx widget.Context, cons geometry.Constraints) geometry.Size {
	if s.child == nil {
		return cons.Constrain(geometry.Sz(cons.MaxWidth, 0))
	}
	return widget.LayoutChild(s.child, ctx, cons)
}

func (s *slot) syncChildBounds() {
	if s.child == nil {
		return
	}
	if setter, ok := s.child.(interface{ SetBounds(geometry.Rect) }); ok {
		setter.SetBounds(s.Bounds())
	}
}

func (s *slot) Draw(ctx widget.Context, canvas widget.Canvas) {
	if s.child == nil {
		return
	}
	s.syncChildBounds()
	s.child.Draw(ctx, canvas)
}

func (s *slot) Event(ctx widget.Context, e event.Event) bool {
	if s.child == nil {
		return false
	}
	s.syncChildBounds()
	return s.child.Event(ctx, e)
}

func (s *slot) Children() []widget.Widget {
	if s.child == nil {
		return nil
	}
	return []widget.Widget{s.child}
}
