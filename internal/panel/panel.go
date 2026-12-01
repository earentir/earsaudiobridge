package panel

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gogpu/gg"
	_ "github.com/gogpu/gg/gpu"
	"github.com/gogpu/gg/integration/ggcanvas"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/gpucontext"
	"github.com/gogpu/systray"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/tabview"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/render"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

const (
	panelW = 960
	panelH = 640
)

// Run opens the tray icon and the frameless dashboard panel.
func Run(cfgPath string) error {
	cfg, err := Load(cfgPath)
	if err != nil {
		return err
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		log.Print("ears gui: Wayland Hide and Show are no-ops in gogpu 0.54, so click-outside cannot unmap the panel on this session")
	}

	var tray atomic.Pointer[systray.SystemTray]
	session := NewSession(cfg.Target, func(title, body string) {
		if t := tray.Load(); t != nil {
			t.ShowNotification(title, body)
		}
	}, nil)

	gpu := gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle("Ears Audio Bridge").
		WithSize(panelW, panelH).
		WithResizable(false).
		WithFrameless(true))
	gpu.SetQuitOnLastWindowClosed(false)
	session.updated = func() { gpu.RequestRedraw() }

	theme := material3.NewDark(widget.Hex(0xE8A13C)).AsTheme()
	uiApp := app.New(
		app.WithWindowProvider(gpu),
		app.WithPlatformProvider(gpu),
		app.WithEventSource(gpu.EventSource()),
		app.WithTheme(theme),
	)

	title := state.NewSignal("Ears Audio Bridge")
	mid := state.NewSignal("")
	right := state.NewSignal("")
	status := state.NewSignal("")
	errSig := state.NewSignal("")
	act := &actions{session: session, err: errSig}

	view := newStatsView()
	settings := newSlot()
	var settingsKey string
	var minimized atomic.Bool
	var minimizedAt atomic.Int64
	var shownAt atomic.Int64
	var visible atomic.Bool
	visible.Store(true)
	shownAt.Store(time.Now().UnixNano())

	uiApp.SetRoot(buildRoot(gpu, session, cfgPath, act, view, settings, title, mid, right, status, errSig, &minimized, &minimizedAt, &visible))

	var canvas *ggcanvas.Canvas
	var closeOnce sync.Once
	gpu.OnDraw(func(dc *gogpu.Context) {
		w, h := dc.Width(), dc.Height()
		if w <= 0 || h <= 0 {
			return
		}
		closeOnce.Do(func() {
			if win := gpu.PrimaryWindow(); win != nil {
				win.SetOnClose(func() bool {
					hide(gpu, &visible)
					return false
				})
			}
		})
		snap := session.Snapshot()
		applyHeader(snap, title, mid, right, status)
		view.set(snap)
		if key := snap.SettingsKey(); key != settingsKey {
			settingsKey = key
			settings.set(settingsBody(act, snap))
		}
		if canvas == nil {
			provider := gpu.GPUContextProvider()
			if provider == nil {
				return
			}
			var err error
			canvas, err = ggcanvas.New(provider, w, h)
			if err != nil {
				log.Printf("ggcanvas: %v", err)
				return
			}
		}
		uiApp.Frame()
		cw, ch := canvas.Size()
		if cw != w || ch != h {
			if err := canvas.Resize(w, h); err != nil {
				log.Printf("resize: %v", err)
			}
			cw, ch = w, h
		}
		canvas.Draw(func(cc *gg.Context) {
			cc.SetRGBA(20.0/255, 22.0/255, 26.0/255, 1)
			cc.DrawRectangle(0, 0, float64(cw), float64(ch))
			_ = cc.Fill()
			uiApp.Window().DrawTo(render.NewCanvas(cc, cw, ch))
		})
		sw, sh := dc.SurfaceSize()
		if err := canvas.RenderDirect(dc.RenderTarget().SurfaceView(), sw, sh); err != nil {
			log.Printf("render: %v", err)
		}
	})
	gpu.SetHitTestCallback(func(x, y float64) gpucontext.HitTestResult {
		if y < 28 && x < float64(panelW-96) {
			return gpucontext.HitTestCaption
		}
		return gpucontext.HitTestClient
	})
	gpu.OnFocus(func(focused bool) {
		if focused {
			if time.Since(time.Unix(0, minimizedAt.Load())) > 300*time.Millisecond {
				minimized.Store(false)
			}
			return
		}
		if minimized.Load() {
			return
		}
		if time.Since(time.Unix(0, shownAt.Load())) < 200*time.Millisecond {
			return
		}
		hide(gpu, &visible)
	})
	gpu.OnClose(func() { gg.CloseAccelerator() })

	go func() {
		icon := systray.New()
		tray.Store(icon)
		icon.SetAppName("Ears Audio Bridge")
		icon.SetIcon(iconPNG(false))
		icon.SetTemplateIcon(iconPNG(true))
		icon.SetTooltip("Ears Audio Bridge")
		menu := systray.NewMenu()
		menu.Add("Show panel", func() { show(gpu, icon, &minimized, &shownAt, &visible) })
		menu.Add("Quit", func() {
			gg.CloseAccelerator()
			os.Exit(0)
		})
		icon.SetMenu(menu)
		icon.OnClick(func() {
			if visible.Load() && !minimized.Load() {
				hide(gpu, &visible)
				return
			}
			show(gpu, icon, &minimized, &shownAt, &visible)
		})
		icon.Show()
		if err := icon.Run(); err != nil {
			log.Printf("tray: %v", err)
		}
	}()

	go session.Run(context.Background())
	return gpu.Run()
}

func buildRoot(gpu *gogpu.App, session *Session, cfgPath string, act *actions, view *statsView, settings *slot, title, mid, right, status, errSig state.Signal[string], minimized *atomic.Bool, minimizedAt *atomic.Int64, visible *atomic.Bool) widget.Widget {
	chrome := primitives.HBox(
		primitives.Expanded(primitives.Box()),
		button.New(button.TextOpt("—"), button.SizeOpt(button.Small), button.VariantOpt(button.TextOnly), button.OnClick(func() {
			minimized.Store(true)
			minimizedAt.Store(time.Now().UnixNano())
			gpu.Minimize()
		})),
		button.New(button.TextOpt("×"), button.SizeOpt(button.Small), button.VariantOpt(button.TextOnly), button.OnClick(func() {
			hide(gpu, visible)
		})),
	).Height(28).PaddingXY(4, 0)

	header := primitives.VBox(
		primitives.Text("").ContentSignal(title.AsReadonly()).FontSize(16).Bold().Color(colText),
		primitives.HBox(
			primitives.Text("").ContentSignal(mid.AsReadonly()).FontSize(12).Color(colDim),
			primitives.Text("").ContentSignal(right.AsReadonly()).FontSize(12).Color(colText),
		).Gap(16),
		primitives.Text("").ContentSignal(status.AsReadonly()).FontSize(12).Color(colVU),
	).Gap(2)

	statsTab := primitives.VBox(
		pollRow(session),
		primitives.Expanded(scrollview.New(view, scrollview.DirectionOpt(scrollview.Vertical))),
	).Gap(8)
	settingsTab := primitives.VBox(
		dashboardRow(session, cfgPath, act),
		primitives.Text("").ContentSignal(errSig.AsReadonly()).FontSize(12).Color(colHot),
		primitives.Expanded(scrollview.New(settings, scrollview.DirectionOpt(scrollview.Vertical))),
	).Gap(8)
	tabs := tabview.New([]tabview.Tab{
		{Label: "Stats", Content: statsTab},
		{Label: "Settings", Content: settingsTab},
	})
	return primitives.VBox(
		chrome,
		primitives.Expanded(primitives.VBox(header, primitives.Expanded(tabs)).Padding(12).Gap(8)),
	).Background(colBG)
}

func pollRow(session *Session) widget.Widget {
	statsLabels := []string{"1s", "500ms", "250ms", "150ms"}
	statsValues := []time.Duration{time.Second, 500 * time.Millisecond, 250 * time.Millisecond, 150 * time.Millisecond}
	peakLabels := []string{"1s", "500ms", "250ms", "100ms", "50ms", "10ms", "5ms"}
	peakValues := []time.Duration{
		time.Second, 500 * time.Millisecond, 250 * time.Millisecond, 100 * time.Millisecond,
		50 * time.Millisecond, 10 * time.Millisecond, 5 * time.Millisecond,
	}
	statsEvery := 250 * time.Millisecond
	peakEvery := 100 * time.Millisecond
	apply := func() { session.SetIntervals(statsEvery, peakEvery) }
	return primitives.HBox(
		primitives.Text("Stats").FontSize(12).Color(colDim),
		dropdown.New(dropdown.Items(statsLabels...), dropdown.Selected(2), dropdown.OnChange(func(i int, _ string) {
			if i >= 0 && i < len(statsValues) {
				statsEvery = statsValues[i]
				apply()
			}
		})),
		primitives.Text("Peaks").FontSize(12).Color(colDim),
		dropdown.New(dropdown.Items(peakLabels...), dropdown.Selected(3), dropdown.OnChange(func(i int, _ string) {
			if i >= 0 && i < len(peakValues) {
				peakEvery = peakValues[i]
				apply()
			}
		})),
	).Gap(8)
}

func dashboardRow(session *Session, cfgPath string, act *actions) widget.Widget {
	url := state.NewSignal(session.Target())
	note := state.NewSignal("")
	return primitives.VBox(
		primitives.Text("Dashboard").FontSize(11).Color(colDim),
		textfield.New(textfield.InitialValue(session.Target()), textfield.ValueSignal(url)),
		primitives.HBox(
			smallButton("Test", func() {
				target := url.Get()
				note.Set("testing…")
				go func() {
					msg, err := TestDashboard(target)
					if err != nil {
						note.Set(err.Error())
						return
					}
					note.Set(msg)
				}()
			}),
			smallButton("Set", func() {
				target := NormalizeTarget(url.Get())
				if err := Save(cfgPath, Config{Target: target}); err != nil {
					note.Set(err.Error())
					return
				}
				session.SetTarget(target)
				note.Set("saved " + target)
			}),
		).Gap(8),
		primitives.Text("").ContentSignal(note.AsReadonly()).FontSize(11).Color(colDim),
	).Gap(4)
}

func applyHeader(snap Snapshot, title, mid, right, status state.Signal[string]) {
	name := "Ears Audio Bridge"
	if snap.Version != "" {
		name += " " + snap.Version
	}
	title.Set(name)
	line := snap.Backend
	if snap.RSS != "" || snap.CPU != 0 || snap.Backend != "" {
		line = fmt.Sprintf("%s  CPU %s  RAM %s", snap.Backend, formatCPU(snap.CPU), snap.RSS)
	}
	mid.Set(line)
	right.Set(snap.HeaderMid + "   " + snap.HeaderRight)
	if snap.Client != nil {
		text := snap.Client.Status
		if snap.Client.LastError != "" && snap.Client.Status != "connected" {
			text += "  " + snap.Client.LastError
		}
		status.Set(text)
		return
	}
	status.Set(snap.Err)
}

func show(gpu *gogpu.App, tray *systray.SystemTray, minimized *atomic.Bool, shownAt *atomic.Int64, visible *atomic.Bool) {
	win := gpu.PrimaryWindow()
	if win == nil {
		return
	}
	minimized.Store(false)
	shownAt.Store(time.Now().UnixNano())
	visible.Store(true)
	if tray != nil {
		x, y, _, h := tray.Bounds()
		if h != 0 {
			win.SetPosition(x, y+h)
		}
	}
	win.Show()
	gpu.RequestRedraw()
}

func hide(gpu *gogpu.App, visible *atomic.Bool) {
	win := gpu.PrimaryWindow()
	if win == nil {
		return
	}
	visible.Store(false)
	win.Hide()
}
