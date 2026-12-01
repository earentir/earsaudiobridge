package panel

import (
	"context"
	"runtime"
	"sync"

	_ "github.com/gogpu/gg/gpu"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/systray"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/desktop"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

const (
	panelW = 480
	panelH = 640
)

// Run opens the tray icon and a normal OS window for the dashboard panel.
func Run(cfgPath string) error {
	runtime.LockOSThread()

	cfg, err := Load(cfgPath)
	if err != nil {
		return err
	}

	var icon *systray.SystemTray
	session := NewSession(cfg.Target, func(title, body string) {
		if icon != nil {
			icon.ShowNotification(title, body)
		}
	}, nil)

	gpu := gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle("Ears Audio Bridge").
		WithSize(panelW, panelH).
		WithResizable(true))
	session.updated = func() { gpu.RequestRedraw() }

	uiApp := app.New(
		app.WithWindowProvider(gpu),
		app.WithPlatformProvider(gpu),
		app.WithEventSource(gpu.EventSource()),
		app.WithTheme(look.ui),
	)

	errSig := state.NewSignal("")
	act := &actions{session: session, err: errSig}
	view := newStatsView()
	settingsSlot := newSlot()
	var settingsKey string

	settingsPage := primitives.VBox(
		dashboardRow(session, cfgPath, act),
		primitives.Text("").ContentSignal(errSig.AsReadonly()).FontSize(12).Color(look.cs().Error),
		settingsSlot,
	).Gap(8).Padding(12)
	settingsSlot.set(settingsBody(act, Snapshot{}))

	var ch *chrome
	var hide, quit, showSettings func()
	hide = func() { applyHide(gpu) }
	showSettings = func() {
		if ch == nil {
			return
		}
		if ch.settingsOn() {
			ch.showStats()
		} else {
			ch.showSettings()
		}
		gpu.RequestRedraw()
	}

	quitOnce := sync.Once{}
	quit = func() {
		quitOnce.Do(func() {
			if icon != nil {
				icon.Remove()
			}
			gpu.Quit()
		})
	}

	ch = newChrome(view, settingsPage, hide, quit, showSettings)
	uiApp.SetRoot(ch.root())

	gpu.OnUpdate(func(float64) {
		snap := session.Snapshot()
		if snap.PeakOnly {
			view.set(snap)
			return
		}
		applyWindowTitle(gpu, snap)
		view.set(snap)
		ch.set(snap)
		if key := snap.SettingsKey(); key != settingsKey {
			settingsKey = key
			settingsSlot.set(settingsBody(act, snap))
		}
	})

	go session.Run(context.Background())

	var trayOnce sync.Once
	gpu.OnSurfaceAvailable(func() {
		applySystemCaption(gpu)
		trayOnce.Do(func() {
			icon = systray.New()
			icon.SetAppName("Ears Audio Bridge")
			icon.SetIcon(iconPNG(false))
			icon.SetTemplateIcon(iconPNG(true))
			icon.SetTooltip("Ears Audio Bridge")
			trayMenu := systray.NewMenu()
			trayMenu.Add("Show panel", func() { applyShow(gpu) })
			trayMenu.Add("Hide panel", hide)
			trayMenu.Add("Quit", quit)
			icon.SetMenu(trayMenu)
			icon.OnClick(func() { applyShow(gpu) })
			icon.Show()
		})
	})

	err = desktop.Run(gpu, uiApp)
	if icon != nil {
		icon.Remove()
	}
	return err
}

func dashboardRow(session *Session, cfgPath string, act *actions) widget.Widget {
	url := state.NewSignal(session.Target())
	note := state.NewSignal("")
	s := look.cs()
	return primitives.VBox(
		primitives.Text("Dashboard").FontSize(11).Color(s.OnSurfaceSecond),
		look.field(textfield.InitialValue(session.Target()), textfield.ValueSignal(url)),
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
		primitives.Text("").ContentSignal(note.AsReadonly()).FontSize(11).Color(s.OnSurfaceSecond),
	).Gap(4)
}

func applyWindowTitle(gpu *gogpu.App, snap Snapshot) {
	name := "Ears Audio Bridge"
	if snap.Version != "" {
		name += " " + snap.Version
	}
	if gpu != nil {
		gpu.SetTitle(name)
	}
}

func applyShow(gpu *gogpu.App) {
	if gpu == nil {
		return
	}
	if win := gpu.PrimaryWindow(); win != nil {
		win.Show()
	}
	gpu.RequestRedraw()
}

func applyHide(gpu *gogpu.App) {
	if gpu == nil {
		return
	}
	if win := gpu.PrimaryWindow(); win != nil {
		win.Hide()
	}
}
