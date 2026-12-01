package panel

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/earentir/audiobridge/internal/audio"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

type actions struct {
	session *Session
	err     state.Signal[string]
	mu      sync.Mutex
	timers  map[string]*time.Timer
}

func (a *actions) note(err error) {
	if err == nil {
		a.err.Set("")
		return
	}
	a.err.Set(err.Error())
}

func (a *actions) post(path string, body any) {
	go func() {
		a.note(a.session.PostJSON(path, body))
	}()
}

func (a *actions) later(key string, fn func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.timers == nil {
		a.timers = map[string]*time.Timer{}
	}
	if t := a.timers[key]; t != nil {
		t.Stop()
	}
	a.timers[key] = time.AfterFunc(40*time.Millisecond, fn)
}

func section(title string, children ...widget.Widget) widget.Widget {
	rows := []widget.Widget{
		primitives.Text(title).FontSize(13).Bold(),
	}
	rows = append(rows, children...)
	return primitives.VBox(rows...).Gap(8).Padding(8).Background(look.cs().SurfaceSecondary)
}

func fieldLabel(text string) widget.Widget {
	return primitives.Text(text).FontSize(11).Color(look.cs().OnSurfaceSecond)
}

func smallButton(label string, fn func()) widget.Widget {
	return look.button(
		button.TextOpt(label),
		button.OnClick(fn),
		button.SizeOpt(button.Small),
		button.VariantOpt(button.Outlined),
	)
}

func muteWord(muted bool) string {
	if muted {
		return "Unmute"
	}
	return "Mute"
}

func levelRow(a *actions, label string, value int, muted bool, push func(percent int, muted bool)) widget.Widget {
	pct := state.NewSignal(fmt.Sprintf("%d%%", value))
	muteLabel := state.NewSignal(muteWord(muted))
	sig := state.NewSignal(float32(value))
	mutedNow := muted
	send := func(v float32, m bool) {
		n := int(v + 0.5)
		if n < 0 {
			n = 0
		}
		if n > 150 {
			n = 150
		}
		pct.Set(fmt.Sprintf("%d%%", n))
		push(n, m)
	}
	step := func(delta float32) {
		v := sig.Get() + delta
		if v < 0 {
			v = 0
		}
		if v > 150 {
			v = 150
		}
		sig.Set(v)
		send(v, mutedNow)
	}
	sl := look.slider(
		slider.Min(0), slider.Max(150), slider.Step(1),
		slider.ValueSignal(sig),
		slider.OnChange(func(v float32) { send(v, mutedNow) }),
	)
	return primitives.VBox(
		fieldLabel(label),
		primitives.HBox(
			primitives.Box(sl).Height(28),
			primitives.Text("").ContentSignal(pct.AsReadonly()).FontSize(12),
			smallButton("−", func() { step(-1) }),
			smallButton("+", func() { step(1) }),
			look.button(
				button.TextSignal(muteLabel),
				button.OnClick(func() {
					mutedNow = !mutedNow
					muteLabel.Set(muteWord(mutedNow))
					send(sig.Get(), mutedNow)
				}),
				button.SizeOpt(button.Small),
				button.VariantOpt(button.TextOnly),
			),
		).Gap(8),
	).Gap(4)
}

func deviceNames(devices []audio.Device, current string) (labels []string, names []string, selected int) {
	labels = []string{"System default"}
	names = []string{""}
	for _, d := range devices {
		label := d.Description
		if label == "" {
			label = d.Name
		}
		labels = append(labels, label)
		names = append(names, d.Name)
		if d.Name == current {
			selected = len(names) - 1
		}
	}
	return labels, names, selected
}

func choiceDropdown(labels []string, selected int, on func(int)) widget.Widget {
	if len(labels) == 0 {
		labels = []string{"—"}
	}
	if selected < 0 || selected >= len(labels) {
		selected = 0
	}
	return look.dropdown(
		dropdown.Items(labels...),
		dropdown.Selected(selected),
		dropdown.OnChange(func(i int, _ string) { on(i) }),
	)
}

func clientSettings(a *actions, snap Snapshot) widget.Widget {
	c := snap.Client
	if c == nil {
		return primitives.Text("Waiting for the client dashboard.").FontSize(12).Color(look.cs().OnSurfaceSecond)
	}
	form := &clientFace{
		Server:          c.Server,
		PlaybackEnabled: c.PlaybackEnabled,
		MicEnabled:      c.MicEnabled,
		PlaybackDevice:  c.PlaybackDevice,
		MicDevice:       c.MicDevice,
		LatencyMS:       c.LatencyMS,
	}
	if form.LatencyMS <= 0 {
		form.LatencyMS = 60
	}
	postSettings := func(server *string) {
		body := map[string]any{
			"playback_enabled": form.PlaybackEnabled,
			"mic_enabled":      form.MicEnabled,
			"playback_device":  form.PlaybackDevice,
			"mic_device":       form.MicDevice,
			"latency_ms":       form.LatencyMS,
		}
		if server != nil {
			body["server"] = *server
		}
		a.post("/api/settings", body)
	}
	rows := []widget.Widget{section("Playback",
		look.checkbox(checkbox.LabelOpt("Playback"), checkbox.Checked(form.PlaybackEnabled), checkbox.OnToggle(func(on bool) {
			form.PlaybackEnabled = on
		})),
		look.checkbox(checkbox.LabelOpt("Mic return"), checkbox.Checked(form.MicEnabled), checkbox.OnToggle(func(on bool) {
			form.MicEnabled = on
		})),
	)}
	if c.PlaybackEnabled {
		rows = append(rows, levelRow(a, "Playback level", c.PlaybackGain, c.PlaybackMuted, func(percent int, muted bool) {
			a.later("playback-gain", func() {
				a.post("/api/playback-gain", map[string]any{"percent": percent, "mute": muted})
			})
		}))
		if c.VolumeSupported {
			rows = append(rows, levelRow(a, "Output device", c.PlaybackDeviceVolume, c.PlaybackDeviceMuted, func(percent int, muted bool) {
				a.later("playback-dev", func() {
					a.post("/api/device-volume", map[string]any{"role": "playback", "percent": percent})
					a.post("/api/device-mute", map[string]any{"role": "playback", "mute": muted})
				})
			}))
		}
	}
	if c.MicEnabled {
		rows = append(rows, levelRow(a, "Mic level", c.MicGain, c.MicMuted, func(percent int, muted bool) {
			a.later("mic-gain", func() {
				a.post("/api/mic-gain", map[string]any{"percent": percent, "mute": muted})
			})
		}))
		if c.VolumeSupported {
			rows = append(rows, levelRow(a, "Input device", c.MicDeviceVolume, c.MicDeviceMuted, func(percent int, muted bool) {
				a.later("mic-dev", func() {
					a.post("/api/device-volume", map[string]any{"role": "mic", "percent": percent})
					a.post("/api/device-mute", map[string]any{"role": "mic", "mute": muted})
				})
			}))
		}
	}
	outLabels, outNames, outSel := deviceNames(c.Outputs, c.PlaybackDevice)
	inLabels, inNames, inSel := deviceNames(c.Inputs, c.MicDevice)
	latency := state.NewSignal(strconv.Itoa(form.LatencyMS))
	server := state.NewSignal(form.Server)
	probe := state.NewSignal("")
	rows = append(rows, section("Devices",
		fieldLabel("Playback device"),
		choiceDropdown(outLabels, outSel, func(i int) {
			if i >= 0 && i < len(outNames) {
				form.PlaybackDevice = outNames[i]
			}
		}),
		fieldLabel("Mic device"),
		choiceDropdown(inLabels, inSel, func(i int) {
			if i >= 0 && i < len(inNames) {
				form.MicDevice = inNames[i]
			}
		}),
		fieldLabel("Latency (ms)"),
		look.field(textfield.InitialValue(strconv.Itoa(form.LatencyMS)), textfield.ValueSignal(latency)),
		primitives.HBox(
			smallButton("Apply & reconnect", func() {
				if n, err := strconv.Atoi(latency.Get()); err == nil && n > 0 {
					form.LatencyMS = n
				}
				postSettings(nil)
			}),
			smallButton("Reconnect", func() {
				if n, err := strconv.Atoi(latency.Get()); err == nil && n > 0 {
					form.LatencyMS = n
				}
				postSettings(nil)
			}),
		).Gap(8),
	))
	rows = append(rows, section("Audio server",
		fieldLabel("host:port"),
		look.field(textfield.InitialValue(form.Server), textfield.ValueSignal(server)),
		primitives.HBox(
			smallButton("Test", func() {
				addr := server.Get()
				probe.Set("testing " + addr + "…")
				go func() {
					res, err := ProbeAudio(addr, 3*time.Second)
					if err != nil {
						probe.Set(err.Error())
						return
					}
					probe.Set(res.String())
				}()
			}),
			smallButton("Set", func() {
				addr := server.Get()
				form.Server = addr
				if n, err := strconv.Atoi(latency.Get()); err == nil && n > 0 {
					form.LatencyMS = n
				}
				postSettings(&addr)
			}),
		).Gap(8),
		primitives.Text("").ContentSignal(probe.AsReadonly()).FontSize(11).Color(look.cs().OnSurfaceSecond),
	))
	return primitives.VBox(rows...).Gap(10)
}

func serverSettings(a *actions, snap Snapshot) widget.Widget {
	sv := snap.Server
	if sv == nil {
		return primitives.Text("Waiting for the server dashboard.").FontSize(12).Color(look.cs().OnSurfaceSecond)
	}
	rows := []widget.Widget{
		levelRow(a, "Stream gain", sv.StreamGain, sv.StreamMuted, func(percent int, muted bool) {
			a.later("stream-gain", func() {
				a.post("/api/stream-gain", map[string]any{"percent": percent, "mute": muted})
			})
		}),
	}
	labels := sv.CaptureTargets
	if len(labels) == 0 {
		labels = []string{sv.CaptureSource}
	}
	sel := 0
	for i, name := range labels {
		if name == sv.CaptureSource {
			sel = i
		}
	}
	source := sv.CaptureSource
	rows = append(rows, section("Capture",
		fieldLabel("Stream source"),
		choiceDropdown(labels, sel, func(i int) {
			if i >= 0 && i < len(labels) {
				source = labels[i]
			}
		}),
		smallButton("Set source", func() {
			a.post("/api/capture", map[string]string{"source": source})
		}),
	))
	codecs := []string{"none", "opus", "flac"}
	codecSel := 0
	for i, name := range codecs {
		if name == sv.Codec {
			codecSel = i
		}
	}
	codec := sv.Codec
	if codec == "" {
		codec = "none"
	}
	choices := sv.BitrateChoices
	if len(choices) == 0 {
		choices = []int{64, 96, 128, 160, 192, 256}
	}
	brLabels := make([]string, len(choices))
	brSel := 0
	for i, n := range choices {
		brLabels[i] = fmt.Sprintf("%d kbit/s", n)
		if n == sv.BitrateKbps {
			brSel = i
		}
	}
	bitrate := sv.BitrateKbps
	rows = append(rows, section("Compression",
		fieldLabel("Codec"),
		choiceDropdown(codecs, codecSel, func(i int) {
			if i >= 0 && i < len(codecs) {
				codec = codecs[i]
			}
		}),
		fieldLabel("Opus bitrate"),
		choiceDropdown(brLabels, brSel, func(i int) {
			if i >= 0 && i < len(choices) {
				bitrate = choices[i]
			}
		}),
		smallButton("Apply compression", func() {
			a.post("/api/compression", map[string]any{"codec": codec, "bitrate_kbps": bitrate})
		}),
	))
	if sv.VolumeSupported {
		rows = append(rows, primitives.Text("Host faders are the local mixer. They do not change the encoded stream.").FontSize(11).Color(look.cs().OnSurfaceSecond))
		rows = append(rows, faderRow(a, "Sinks", "sink", sv.Sinks))
		rows = append(rows, faderRow(a, "Sources", "source", sv.Sources))
	}
	return primitives.VBox(rows...).Gap(10)
}

func faderRow(a *actions, title, kind string, devices []audio.Device) widget.Widget {
	if len(devices) == 0 {
		return section(title, primitives.Text("None").FontSize(12).Color(look.cs().OnSurfaceSecond))
	}
	var cols []widget.Widget
	for _, d := range devices {
		dev := d
		label := dev.Description
		if label == "" {
			label = dev.Name
		}
		sig := state.NewSignal(float32(dev.Volume))
		pct := state.NewSignal(fmt.Sprintf("%d%%", dev.Volume))
		muteLabel := state.NewSignal(muteWord(dev.Muted))
		mutedNow := dev.Muted
		send := func(v float32, m bool) {
			n := int(v + 0.5)
			if n < 0 {
				n = 0
			}
			if n > 150 {
				n = 150
			}
			pct.Set(fmt.Sprintf("%d%%", n))
			a.later(kind+":"+dev.Name, func() {
				a.post("/api/volume", map[string]any{"kind": kind, "name": dev.Name, "percent": n})
				a.post("/api/mute", map[string]any{"kind": kind, "name": dev.Name, "mute": m})
			})
		}
		sl := look.slider(
			slider.Min(0), slider.Max(150), slider.Step(1),
			slider.ValueSignal(sig),
			slider.OrientationOpt(slider.Vertical),
			slider.OnChange(func(v float32) { send(v, mutedNow) }),
		)
		cols = append(cols, primitives.VBox(
			primitives.Box(sl).Width(36).Height(140),
			primitives.Text("").ContentSignal(pct.AsReadonly()).FontSize(11),
			look.button(
				button.TextSignal(muteLabel),
				button.OnClick(func() {
					mutedNow = !mutedNow
					muteLabel.Set(muteWord(mutedNow))
					send(sig.Get(), mutedNow)
				}),
				button.SizeOpt(button.Small),
				button.VariantOpt(button.TextOnly),
			),
			primitives.Text(label).FontSize(11).Color(look.cs().OnSurfaceSecond).MaxLines(2),
		).Gap(4).Width(96))
	}
	return section(title, primitives.HBox(cols...).Gap(8))
}

func settingsBody(a *actions, snap Snapshot) widget.Widget {
	switch snap.Face {
	case FaceClient:
		return clientSettings(a, snap)
	case FaceServer:
		return serverSettings(a, snap)
	default:
		if snap.Err != "" {
			return primitives.Text(snap.Err).FontSize(12).Color(look.cs().Error)
		}
		return primitives.Text("Waiting for the dashboard.").FontSize(12).Color(look.cs().OnSurfaceSecond)
	}
}
