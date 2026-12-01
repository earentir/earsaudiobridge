package panel

import (
	"fmt"
	"strings"

	"github.com/gogpu/ui/core/progressbar"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

// statsView paints grouped stat panels with gogpu/ui signals so the
// scheduler wakes a redraw when values change (taskmanager / signals examples).
type statsView struct {
	*slot
	values []state.Signal[string]
	peaks  []state.Signal[float64]
	key    string
}

func newStatsView() *statsView {
	v := &statsView{slot: newSlot()}
	v.SetVisible(true)
	v.SetEnabled(true)
	return v
}

func (v *statsView) set(s Snapshot) {
	key := groupsKey(s)
	if key != v.key {
		v.key = key
		v.rebuild(s)
		return
	}
	v.apply(s, !s.PeakOnly)
}

func (v *statsView) apply(s Snapshot, values bool) {
	vi, pi := 0, 0
	for _, card := range s.Cards {
		for _, row := range card.Rows {
			if row.Label == "Peak" {
				if pi < len(v.peaks) {
					v.peaks[pi].Set(float64(pctLevel(row.Peak)) / 100)
				}
				pi++
				continue
			}
			if values && vi < len(v.values) {
				v.values[vi].Set(row.Value)
			}
			vi++
		}
	}
}

func (v *statsView) rebuild(s Snapshot) {
	v.values = nil
	v.peaks = nil
	groups := make([]widget.Widget, 0, len(s.Cards)+1)
	if s.Err != "" && s.Client == nil {
		groups = append(groups, primitives.Text(s.Err).FontSize(12).Color(look.cs().Error))
	}
	if len(s.Cards) == 0 {
		groups = append(groups, primitives.Text("Waiting for the dashboard…").FontSize(12).Color(look.cs().OnSurfaceSecond))
	}
	for _, card := range s.Cards {
		rows := make([]widget.Widget, 0, len(card.Rows))
		for _, row := range card.Rows {
			rows = append(rows, v.rowWidget(row))
		}
		groups = append(groups, look.group(card.Title, primitives.VBox(rows...).Gap(2).Padding(8)))
	}
	v.slot.set(primitives.VBox(groups...).Gap(8).Padding(12))
}

func (v *statsView) rowWidget(row Row) widget.Widget {
	cs := look.cs()
	if row.Label == "Peak" {
		peak := state.NewSignal(float64(pctLevel(row.Peak)) / 100)
		v.peaks = append(v.peaks, peak)
		bar := progressbar.New(
			progressbar.ValueSignal(peak),
			progressbar.ShowLabel(true),
			progressbar.Height(6),
			progressbar.Radius(2),
			progressbar.ColorSchemeOpt(look.peakBar()),
		).Padding(0)
		return primitives.HBox(
			primitives.Text("PEAK").FontSize(11).Color(cs.OnSurfaceSecond),
			primitives.Expanded(bar),
		).Gap(8).PaddingXY(8, 2).CrossAlign(primitives.CrossAxisCenter)
	}
	value := state.NewSignal(row.Value)
	v.values = append(v.values, value)
	valueText := primitives.Text("").ContentSignal(value.AsReadonly()).FontSize(11).Color(cs.OnSurface).Align(primitives.TextAlignEnd)
	if row.Label == "" {
		return primitives.HBox(valueText.Color(cs.OnSurfaceSecond)).PaddingXY(8, 2)
	}
	return primitives.HBox(
		primitives.Text(row.Label).FontSize(11).Color(cs.OnSurfaceSecond),
		primitives.Expanded(valueText),
	).Gap(8).PaddingXY(8, 2).CrossAlign(primitives.CrossAxisCenter)
}

func groupsKey(s Snapshot) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d|%v|", s.Face, s.Err != "" && s.Client == nil)
	for _, c := range s.Cards {
		b.WriteString(c.Title)
		b.WriteByte(',')
		fmt.Fprintf(&b, "%d;", len(c.Rows))
	}
	return b.String()
}
