package panel

import (
	"strings"

	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

type chrome struct {
	menus    *slot
	page     *slot
	footer   *slot
	stats    widget.Widget
	settings widget.Widget
	on       bool
	footKey  string
}

func newChrome(stats *statsView, settings widget.Widget, hide, quit, showSettings func()) *chrome {
	c := &chrome{
		menus:    newSlot(),
		page:     newSlot(),
		footer:   newSlot(),
		stats:    look.scroll(stats),
		settings: look.scroll(settings),
	}
	c.menus.set(newMenuStrip(hide, quit, showSettings))
	c.page.set(c.stats)
	c.footer.set(buildFooter(Snapshot{}))
	return c
}

func (c *chrome) root() widget.Widget {
	cs := look.cs()
	return primitives.VBox(
		c.menus,
		primitives.Expanded(c.page),
		c.footer,
	).Background(cs.Surface)
}

func (c *chrome) settingsOn() bool { return c.on }

func (c *chrome) showStats() {
	c.on = false
	c.page.set(c.stats)
}

func (c *chrome) showSettings() {
	c.on = true
	c.page.set(c.settings)
}

func (c *chrome) set(snap Snapshot) {
	key := footerKey(snap)
	if key == c.footKey {
		return
	}
	c.footKey = key
	c.footer.set(buildFooter(snap))
}

func footerKey(snap Snapshot) string {
	on, label := connState(snap)
	return strings.Join([]string{label, boolText(on), snap.StreamFmt, snap.MicFmt}, "|")
}

func boolText(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

func connState(snap Snapshot) (on bool, label string) {
	switch {
	case snap.Client != nil:
		on = strings.EqualFold(snap.Client.Status, "connected")
	case snap.Server != nil && snap.Err == "":
		on = true
	}
	if on {
		return true, "Connected"
	}
	return false, "Disconnected"
}

func formatTip(kind, fmtStr string) string {
	if strings.TrimSpace(fmtStr) == "" {
		return kind + ": none"
	}
	return kind + ": " + fmtStr
}

func buildFooter(snap Snapshot) widget.Widget {
	cs := look.cs()
	on, label := connState(snap)
	conn := primitives.Text(label).FontSize(12)
	if on {
		conn = conn.Color(cs.Success)
	} else {
		conn = conn.Color(cs.OnSurfaceSecond)
	}
	return primitives.HBox(
		primitives.Text(formatTip("Stream", snap.StreamFmt)).FontSize(12).Color(cs.OnSurfaceSecond),
		primitives.Text(formatTip("Mic", snap.MicFmt)).FontSize(12).Color(cs.OnSurfaceSecond),
		primitives.Expanded(primitives.Box()),
		conn,
	).PaddingXY(12, 4).Gap(16).Height(28).Background(cs.SurfaceSecondary).CrossAlign(primitives.CrossAxisCenter)
}
