package panel

import (
	"fmt"

	"github.com/earentir/audiobridge/internal/stats"
)

func presentClient(st clientState, statsDoc clientStats, peaks clientPeaks) Snapshot {
	proc := statsDoc.Stats.Process
	if proc.RSS == "" {
		proc = st.Stats.Process
	}
	codec := statsDoc.Compression.Codec
	if codec == "" {
		codec = "none"
	}
	br := statsDoc.Compression.BitrateKbps
	status := statsDoc.Status
	if status == "" {
		status = st.Status
	}
	server := statsDoc.Server
	if server == "" {
		server = st.Server
	}
	snap := Snapshot{
		Face:        FaceClient,
		Version:     st.Version,
		Backend:     first(statsDoc.Backend, st.Backend),
		CPU:         proc.CPUPercent,
		RSS:         proc.RSS,
		HeaderMid:   "server " + server,
		HeaderRight: "ingress " + kbps(statsDoc.Stats.TotalIngressKbps),
		FormatLine:  formatFooter(statsDoc.AudioFormat, statsDoc.MicFormat, codec, br) + peerLine(first(statsDoc.PeerApp, st.PeerApp), statsDoc.PeerProtocol, st.PeerProtocol),
		StreamFmt:   statsDoc.AudioFormat,
		MicFmt:      statsDoc.MicFormat,
		Client: &clientFace{
			Server:               server,
			Status:               status,
			LastError:            first(statsDoc.LastError, st.LastError),
			PlaybackEnabled:      st.PlaybackEnabled,
			MicEnabled:           st.MicEnabled,
			PlaybackGain:         st.PlaybackGain,
			PlaybackMuted:        st.PlaybackMuted,
			MicGain:              st.MicGain,
			MicMuted:             st.MicMuted,
			VolumeSupported:      st.VolumeSupported,
			PlaybackDevice:       st.PlaybackDevice,
			MicDevice:            st.MicDevice,
			PlaybackDeviceVolume: st.PlaybackDeviceVolume,
			PlaybackDeviceMuted:  st.PlaybackDeviceMuted,
			MicDeviceVolume:      st.MicDeviceVolume,
			MicDeviceMuted:       st.MicDeviceMuted,
			LatencyMS:            st.LatencyMS,
			Outputs:              st.Outputs,
			Inputs:               st.Inputs,
		},
	}
	if statsDoc.MicEnabled || st.MicEnabled {
		snap.HeaderRight += "  egress " + kbps(statsDoc.Stats.TotalEgressKbps)
	}
	if snap.Client.LastError != "" && status != "connected" {
		snap.Err = snap.Client.LastError
	}
	if st.PlaybackEnabled {
		snap.Cards = append(snap.Cards, playbackGroups(statsDoc.Stats.Playback, "Playback", "Decode", codec, br, peaks.Peaks.Playback.Peak, server, status, statsDoc.Stats.WireFrameMS, statsDoc.Stats.PlaybackLatencyMS, statsDoc.Stats.PlaybackNet, statsDoc.Stats.ConnectedSec, statsDoc.Stats.TotalIngressKbps)...)
	}
	if st.MicEnabled {
		mic := statsDoc.Stats.Mic
		snap.Cards = append(snap.Cards,
			Card{Title: "Mic signal", Rows: []Row{
				{Label: "Frame rate", Value: fmt.Sprintf("%.1f fps", mic.FramesPerSec)},
				{Label: "RMS", Value: fmt.Sprintf("%d%%", pctLevel(mic.RMS))},
				{Label: "Peak", Peak: peaks.Peaks.Mic.Peak},
			}},
			Card{Title: "Mic codec", Rows: []Row{
				{Label: "Codec", Value: "Mic: raw PCM"},
				{Label: "Compression", Value: "none"},
				{Label: "Wire", Value: "100%"},
			}},
			Card{Title: "Mic link", Rows: []Row{
				{Label: "IP", Value: server},
				{Label: "Wire bandwidth", Value: kbps(mic.BandwidthKbps)},
				{Label: "PCM bandwidth", Value: kbps(mic.PcmBandwidthKbps)},
				{Label: "Total egress", Value: kbps(statsDoc.Stats.TotalEgressKbps)},
				{Label: "Status", Value: status},
				{Label: "Frame size", Value: "20 ms"},
			}},
			Card{Title: "Mic session", Rows: []Row{
				{Label: "Connected", Value: formatDuration(statsDoc.Stats.ConnectedSec)},
				{Label: "Frames", Value: fmt.Sprintf("%d", mic.Frames)},
				{Label: "Dropped", Value: fmt.Sprintf("%d", mic.Dropped)},
				{Label: "Wire total", Value: emptyDash(mic.TotalWire)},
				{Label: "PCM total", Value: emptyDash(mic.TotalPCM)},
			}},
		)
	}
	if rows := clockRows(statsDoc.Stats.Clock); len(rows) > 0 && status == "connected" {
		snap.Cards = append(snap.Cards, Card{Title: "Clock sync", Rows: rows})
	}
	if !st.PlaybackEnabled && !st.MicEnabled {
		snap.Cards = append(snap.Cards, Card{Title: "Stream", Rows: []Row{{Value: "Enable playback or mic in settings."}}})
	}
	snap.Cards = append(snap.Cards, hostCard(snap))
	return snap
}

func presentServer(st serverState, statsDoc serverStats, peaks serverPeaks) Snapshot {
	proc := statsDoc.Stats.Process
	if proc.RSS == "" {
		proc = st.Process
	}
	codec := statsDoc.Compression.Codec
	if codec == "" {
		codec = st.Compression.Codec
	}
	br := statsDoc.Compression.BitrateKbps
	if br == 0 {
		br = st.Compression.BitrateKbps
	}
	choices := st.Compression.BitrateChoices
	if len(statsDoc.Compression.BitrateChoices) > 0 {
		choices = statsDoc.Compression.BitrateChoices
	}
	snap := Snapshot{
		Face:        FaceServer,
		Version:     st.Version,
		Backend:     st.Backend,
		CPU:         proc.CPUPercent,
		RSS:         proc.RSS,
		HeaderMid:   fmt.Sprintf("%d client(s) connected", statsDoc.Stats.ClientCount),
		HeaderRight: "egress " + kbps(statsDoc.Stats.TotalWireKbps),
		StreamFmt:   first(statsDoc.AudioFormat, st.AudioFormat),
		MicFmt:      first(statsDoc.MicFormat, st.MicFormat),
		Server: &serverFace{
			CaptureSource:   st.CaptureSource,
			CaptureTargets:  st.CaptureTargets,
			Codec:           codec,
			BitrateKbps:     br,
			BitrateChoices:  choices,
			StreamGain:      st.StreamGain,
			StreamMuted:     st.StreamMuted,
			VolumeSupported: st.VolumeSupported,
			MicEnabled:      st.MicEnabled || statsDoc.MicEnabled,
			Sinks:           st.Sinks,
			Sources:         st.Sources,
		},
	}
	cap := statsDoc.Stats.Capture
	snap.Cards = append(snap.Cards,
		Card{Title: "Capture signal", Rows: []Row{
			{Label: "Format", Value: first(statsDoc.AudioFormat, st.AudioFormat)},
			{Label: "Frame rate", Value: fmt.Sprintf("%.1f fps", cap.FramesPerSec)},
			{Label: "RMS", Value: fmt.Sprintf("%d%%", pctLevel(cap.RMS))},
			{Label: "Peak", Peak: peaks.Peaks.Capture.Peak},
		}},
		Card{Title: "Capture codec", Rows: []Row{
			{Label: "Codec", Value: codecLine("Encode", codec, br)},
			{Label: "Compression", Value: compressionLine(cap, codec)},
			{Label: "Wire", Value: wireLine(cap)},
		}},
		Card{Title: "Capture link", Rows: []Row{
			{Label: "IP", Value: statsDoc.Stats.StreamListen},
			{Label: "Wire bandwidth", Value: kbps(cap.BandwidthKbps)},
			{Label: "PCM bandwidth", Value: kbps(cap.PcmBandwidthKbps)},
			{Label: "Total bandwidth", Value: kbps(cap.SessionBandwidthKbps)},
			{Label: "Total egress", Value: kbps(statsDoc.Stats.TotalWireKbps)},
			{Label: "Clients", Value: fmt.Sprintf("%d", statsDoc.Stats.ClientCount)},
			{Label: "Frame size", Value: fmt.Sprintf("%d ms", statsDoc.Stats.WireFrameMS)},
		}},
		Card{Title: "Capture timing", Rows: []Row{
			{Label: "Buffer latency", Value: fmt.Sprintf("%d ms", statsDoc.Stats.EncodeLatencyMS)},
		}},
		Card{Title: "Capture session", Rows: []Row{
			{Label: "Frames", Value: fmt.Sprintf("%d", cap.Frames)},
			{Label: "Dropped", Value: fmt.Sprintf("%d", cap.Dropped)},
			{Label: "Wire total", Value: emptyDash(cap.TotalWire)},
			{Label: "PCM total", Value: emptyDash(cap.TotalPCM)},
		}},
	)
	if snap.Server.MicEnabled {
		mic := statsDoc.Stats.Mic
		snap.Cards = append(snap.Cards,
			Card{Title: "Mic signal", Rows: []Row{
				{Label: "Format", Value: first(statsDoc.MicFormat, st.MicFormat)},
				{Label: "Frame rate", Value: fmt.Sprintf("%.1f fps", mic.FramesPerSec)},
				{Label: "RMS", Value: fmt.Sprintf("%d%%", pctLevel(mic.RMS))},
				{Label: "Peak", Peak: peaks.Peaks.Mic.Peak},
			}},
			Card{Title: "Mic codec", Rows: []Row{
				{Label: "Codec", Value: "Mic: raw PCM"},
				{Label: "Compression", Value: "none"},
				{Label: "Wire", Value: "100%"},
			}},
			Card{Title: "Mic link", Rows: []Row{
				{Label: "IP", Value: "server input"},
				{Label: "Frame size", Value: "20 ms"},
			}},
			Card{Title: "Mic timing", Rows: []Row{
				{Label: "Network latency", Value: netLatency(statsDoc.Stats.MicNet)},
				{Label: "Jitter", Value: netJitter(statsDoc.Stats.MicNet)},
			}},
		)
	}
	peakByAddr := map[string]int{}
	for _, c := range peaks.Peaks.Clients {
		if c.Audio {
			peakByAddr[c.Addr] = c.Peak
		}
	}
	if len(statsDoc.Stats.Clients) == 0 {
		snap.Cards = append(snap.Cards, Card{Title: "Clients", Rows: []Row{{Value: "No clients connected — stream stats update when a client joins."}}})
	}
	for _, c := range statsDoc.Stats.Clients {
		who := c.Addr
		signal := []Row{
			{Label: "Format", Value: statsDoc.AudioFormat},
			{Label: "Frame rate", Value: fmt.Sprintf("%.1f fps", c.Stream.FramesPerSec)},
			{Label: "RMS", Value: fmt.Sprintf("%d%%", pctLevel(c.Stream.RMS))},
			{Label: "Peak", Peak: peakByAddr[c.Addr]},
		}
		if !c.Audio {
			signal = append(signal, Row{Value: "not receiving audio"})
		}
		snap.Cards = append(snap.Cards,
			Card{Title: "Client " + who + " signal", Rows: signal},
			Card{Title: "Client " + who + " codec", Rows: []Row{
				{Label: "Codec", Value: codecLine("Decode", codec, br)},
				{Label: "Compression", Value: compressionLine(c.Stream, codec)},
				{Label: "Wire", Value: wireLine(c.Stream)},
			}},
			Card{Title: "Client " + who + " link", Rows: []Row{
				{Label: "IP", Value: c.Addr},
				{Label: "Wire bandwidth", Value: kbps(c.Stream.BandwidthKbps)},
				{Label: "PCM bandwidth", Value: kbps(c.Stream.PcmBandwidthKbps)},
				{Label: "Send queue", Value: fmt.Sprintf("%d", c.QueueDepth)},
				{Label: "Queue peak", Value: fmt.Sprintf("%d", c.QueuePeak)},
			}},
			Card{Title: "Client " + who + " timing", Rows: []Row{
				{Label: "Buffer latency", Value: fmt.Sprintf("%d ms", c.LatencyMS)},
				{Label: "Network latency", Value: netLatency(c.MicNet)},
				{Label: "Jitter", Value: netJitter(c.MicNet)},
			}},
			Card{Title: "Client " + who + " session", Rows: clientSessionRows(c)},
		)
		if rows := clockRows(c.Clock); len(rows) > 0 {
			snap.Cards = append(snap.Cards, Card{Title: "Clock sync " + c.Addr, Rows: rows})
		}
	}
	snap.Cards = append(snap.Cards, hostCard(snap))
	return snap
}

func hostCard(snap Snapshot) Card {
	return Card{Title: "Host", Rows: []Row{
		{Label: "Backend", Value: emptyDash(snap.Backend)},
		{Label: "CPU", Value: formatCPU(snap.CPU)},
		{Label: "RAM", Value: emptyDash(snap.RSS)},
		{Label: "Version", Value: emptyDash(snap.Version)},
	}}
}

func playbackGroups(s stats.Snapshot, prefix, role, codec string, bitrate, peak int, server, status string, frameMS, bufMS int, net stats.NetSnapshot, connected int, ingress float64) []Card {
	return []Card{
		{Title: prefix + " signal", Rows: []Row{
			{Label: "Frame rate", Value: fmt.Sprintf("%.1f fps", s.FramesPerSec)},
			{Label: "RMS", Value: fmt.Sprintf("%d%%", pctLevel(s.RMS))},
			{Label: "Peak", Peak: peak},
		}},
		{Title: prefix + " codec", Rows: []Row{
			{Label: "Codec", Value: codecLine(role, codec, bitrate)},
			{Label: "Compression", Value: compressionLine(s, codec)},
			{Label: "Wire", Value: wireLine(s)},
		}},
		{Title: prefix + " link", Rows: []Row{
			{Label: "IP", Value: server},
			{Label: "Wire bandwidth", Value: kbps(s.BandwidthKbps)},
			{Label: "PCM bandwidth", Value: kbps(s.PcmBandwidthKbps)},
			{Label: "Total bandwidth", Value: kbps(s.SessionBandwidthKbps)},
			{Label: "Total ingress", Value: kbps(ingress)},
			{Label: "Status", Value: status},
			{Label: "Frame size", Value: fmt.Sprintf("%d ms", frameMS)},
		}},
		{Title: prefix + " timing", Rows: []Row{
			{Label: "Buffer latency", Value: fmt.Sprintf("%d ms", bufMS)},
			{Label: "Network latency", Value: netLatency(net)},
			{Label: "Jitter", Value: netJitter(net)},
		}},
		{Title: prefix + " session", Rows: []Row{
			{Label: "Connected", Value: formatDuration(connected)},
			{Label: "Frames", Value: fmt.Sprintf("%d", s.Frames)},
			{Label: "Dropped", Value: fmt.Sprintf("%d", s.Dropped)},
			{Label: "Wire total", Value: emptyDash(s.TotalWire)},
			{Label: "PCM total", Value: emptyDash(s.TotalPCM)},
		}},
	}
}

func clientSessionRows(c serverClient) []Row {
	rows := []Row{
		{Label: "Connected", Value: formatDuration(c.ConnectedSec)},
		{Label: "Frames", Value: fmt.Sprintf("%d", c.Stream.Frames)},
		{Label: "Dropped", Value: fmt.Sprintf("%d", c.Stream.Dropped)},
		{Label: "Wire total", Value: emptyDash(c.Stream.TotalWire)},
		{Label: "PCM total", Value: emptyDash(c.Stream.TotalPCM)},
	}
	if c.App != "" || c.Protocol != 0 {
		rows = append(rows, Row{Label: "Peer", Value: peerText(c.App, c.Protocol)})
	}
	if c.SendsMic || c.MicBytesRx > 0 {
		rows = append(rows, Row{Label: "Mic received", Value: formatBytes(c.MicBytesRx)})
	}
	return rows
}

func formatFooter(audioFmt, micFmt, codec string, bitrate int) string {
	if audioFmt == "" {
		audioFmt = "-"
	}
	if micFmt == "" {
		micFmt = "-"
	}
	line := fmt.Sprintf("Stream %s | mic %s | codec %s", audioFmt, micFmt, empty(codec, "none"))
	switch codec {
	case "opus":
		line += fmt.Sprintf(" @ %d kbit/s", bitrate)
	case "flac":
		line += " | lossless"
	}
	return line
}

func peerLine(app string, protoA, protoB int) string {
	p := protoA
	if p == 0 {
		p = protoB
	}
	if app == "" && p == 0 {
		return ""
	}
	return " | " + peerText(app, p)
}

func peerText(app string, protocol int) string {
	if app == "" {
		app = "—"
	}
	if protocol == 0 {
		return "app " + app
	}
	return fmt.Sprintf("app %s  proto %d", app, protocol)
}

func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func empty(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func emptyDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func peakRows(snap Snapshot) []int {
	var out []int
	for _, card := range snap.Cards {
		for _, row := range card.Rows {
			if row.Label == "Peak" {
				out = append(out, row.Peak)
			}
		}
	}
	return out
}

func overlayPeaks(snap Snapshot, levels []int) Snapshot {
	cards := make([]Card, len(snap.Cards))
	i := 0
	for ci, card := range snap.Cards {
		rows := append([]Row(nil), card.Rows...)
		for ri := range rows {
			if rows[ri].Label != "Peak" {
				continue
			}
			if i < len(levels) {
				rows[ri].Peak = levels[i]
			}
			i++
		}
		card.Rows = rows
		cards[ci] = card
	}
	snap.Cards = cards
	snap.PeakOnly = true
	return snap
}

func clientPeakLevels(st clientState, p clientPeaks) []int {
	var out []int
	if st.PlaybackEnabled {
		out = append(out, p.Peaks.Playback.Peak)
	}
	if st.MicEnabled {
		out = append(out, p.Peaks.Mic.Peak)
	}
	return out
}

func serverPeakLevels(st serverState, statsDoc serverStats, p serverPeaks) []int {
	out := []int{p.Peaks.Capture.Peak}
	if st.MicEnabled || statsDoc.MicEnabled {
		out = append(out, p.Peaks.Mic.Peak)
	}
	peakByAddr := map[string]int{}
	for _, c := range p.Peaks.Clients {
		if c.Audio {
			peakByAddr[c.Addr] = c.Peak
		}
	}
	for _, c := range statsDoc.Stats.Clients {
		out = append(out, peakByAddr[c.Addr])
	}
	return out
}
