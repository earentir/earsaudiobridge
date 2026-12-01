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
		card := streamCard("Playback rx", statsDoc.Stats.Playback, "Decode", codec, br, peaks.Peaks.Playback.Peak)
		card.Rows = append(card.Rows,
			Row{Label: "IP", Value: server},
			Row{Label: "Wire bandwidth", Value: kbps(statsDoc.Stats.Playback.BandwidthKbps)},
			Row{Label: "PCM bandwidth", Value: kbps(statsDoc.Stats.Playback.PcmBandwidthKbps)},
			Row{Label: "Total bandwidth", Value: kbps(statsDoc.Stats.Playback.SessionBandwidthKbps)},
			Row{Label: "Total ingress", Value: kbps(statsDoc.Stats.TotalIngressKbps)},
			Row{Label: "Status", Value: status},
			Row{Label: "Frame size", Value: fmt.Sprintf("%d ms", statsDoc.Stats.WireFrameMS)},
			Row{Label: "Buffer latency", Value: fmt.Sprintf("%d ms", statsDoc.Stats.PlaybackLatencyMS)},
			Row{Label: "Network latency", Value: netLatency(statsDoc.Stats.PlaybackNet)},
			Row{Label: "Jitter", Value: netJitter(statsDoc.Stats.PlaybackNet)},
			Row{Label: "Connected", Value: formatDuration(statsDoc.Stats.ConnectedSec)},
			Row{Label: "Frames", Value: fmt.Sprintf("%d", statsDoc.Stats.Playback.Frames)},
			Row{Label: "Dropped", Value: fmt.Sprintf("%d", statsDoc.Stats.Playback.Dropped)},
			Row{Label: "Wire total", Value: emptyDash(statsDoc.Stats.Playback.TotalWire)},
			Row{Label: "PCM total", Value: emptyDash(statsDoc.Stats.Playback.TotalPCM)},
		)
		snap.Cards = append(snap.Cards, card)
	}
	if st.MicEnabled {
		card := streamCard("Mic tx", statsDoc.Stats.Mic, "Mic", "none", 0, peaks.Peaks.Mic.Peak)
		for i := range card.Rows {
			switch card.Rows[i].Label {
			case "Codec":
				card.Rows[i].Value = "Mic: raw PCM"
			case "Compression":
				card.Rows[i].Value = "none"
			case "Wire":
				card.Rows[i].Value = "100%"
			}
		}
		card.Rows = append(card.Rows,
			Row{Label: "IP", Value: server},
			Row{Label: "Wire bandwidth", Value: kbps(statsDoc.Stats.Mic.BandwidthKbps)},
			Row{Label: "PCM bandwidth", Value: kbps(statsDoc.Stats.Mic.PcmBandwidthKbps)},
			Row{Label: "Total egress", Value: kbps(statsDoc.Stats.TotalEgressKbps)},
			Row{Label: "Status", Value: status},
			Row{Label: "Frame size", Value: "20 ms"},
			Row{Label: "Connected", Value: formatDuration(statsDoc.Stats.ConnectedSec)},
			Row{Label: "Frames", Value: fmt.Sprintf("%d", statsDoc.Stats.Mic.Frames)},
			Row{Label: "Dropped", Value: fmt.Sprintf("%d", statsDoc.Stats.Mic.Dropped)},
			Row{Label: "Wire total", Value: emptyDash(statsDoc.Stats.Mic.TotalWire)},
			Row{Label: "PCM total", Value: emptyDash(statsDoc.Stats.Mic.TotalPCM)},
		)
		snap.Cards = append(snap.Cards, card)
	}
	if rows := clockRows(statsDoc.Stats.Clock); len(rows) > 0 && status == "connected" {
		snap.Cards = append(snap.Cards, Card{Title: "Clock sync", Rows: rows})
	}
	if !st.PlaybackEnabled && !st.MicEnabled {
		snap.Cards = append(snap.Cards, Card{Title: "Stream", Rows: []Row{{Value: "Enable playback or mic in settings."}}})
	}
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
	cap := streamCard("Capture stream", statsDoc.Stats.Capture, "Encode", codec, br, peaks.Peaks.Capture.Peak)
	cap.Rows = append([]Row{{Label: "Format", Value: first(statsDoc.AudioFormat, st.AudioFormat)}}, cap.Rows...)
	cap.Rows = append(cap.Rows,
		Row{Label: "IP", Value: statsDoc.Stats.StreamListen},
		Row{Label: "Wire bandwidth", Value: kbps(statsDoc.Stats.Capture.BandwidthKbps)},
		Row{Label: "PCM bandwidth", Value: kbps(statsDoc.Stats.Capture.PcmBandwidthKbps)},
		Row{Label: "Total bandwidth", Value: kbps(statsDoc.Stats.Capture.SessionBandwidthKbps)},
		Row{Label: "Total egress", Value: kbps(statsDoc.Stats.TotalWireKbps)},
		Row{Label: "Clients", Value: fmt.Sprintf("%d", statsDoc.Stats.ClientCount)},
		Row{Label: "Frame size", Value: fmt.Sprintf("%d ms", statsDoc.Stats.WireFrameMS)},
		Row{Label: "Buffer latency", Value: fmt.Sprintf("%d ms", statsDoc.Stats.EncodeLatencyMS)},
		Row{Label: "Frames", Value: fmt.Sprintf("%d", statsDoc.Stats.Capture.Frames)},
		Row{Label: "Dropped", Value: fmt.Sprintf("%d", statsDoc.Stats.Capture.Dropped)},
		Row{Label: "Wire total", Value: emptyDash(statsDoc.Stats.Capture.TotalWire)},
		Row{Label: "PCM total", Value: emptyDash(statsDoc.Stats.Capture.TotalPCM)},
	)
	snap.Cards = append(snap.Cards, cap)
	if snap.Server.MicEnabled {
		mic := streamCard("Mic return stream", statsDoc.Stats.Mic, "Mic", "none", 0, peaks.Peaks.Mic.Peak)
		mic.Rows = append([]Row{{Label: "Format", Value: first(statsDoc.MicFormat, st.MicFormat)}}, mic.Rows...)
		for i := range mic.Rows {
			switch mic.Rows[i].Label {
			case "Codec":
				mic.Rows[i].Value = "Mic: raw PCM"
			case "Compression":
				mic.Rows[i].Value = "none"
			case "Wire":
				mic.Rows[i].Value = "100%"
			}
		}
		mic.Rows = append(mic.Rows,
			Row{Label: "IP", Value: "server input"},
			Row{Label: "Network latency", Value: netLatency(statsDoc.Stats.MicNet)},
			Row{Label: "Jitter", Value: netJitter(statsDoc.Stats.MicNet)},
			Row{Label: "Frame size", Value: "20 ms"},
		)
		snap.Cards = append(snap.Cards, mic)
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
		card := streamCard("Client tx", c.Stream, "Decode", codec, br, peakByAddr[c.Addr])
		card.Rows = append([]Row{{Label: "Format", Value: statsDoc.AudioFormat}}, card.Rows...)
		card.Rows = append(card.Rows,
			Row{Label: "IP", Value: c.Addr},
			Row{Label: "Wire bandwidth", Value: kbps(c.Stream.BandwidthKbps)},
			Row{Label: "PCM bandwidth", Value: kbps(c.Stream.PcmBandwidthKbps)},
			Row{Label: "Buffer latency", Value: fmt.Sprintf("%d ms", c.LatencyMS)},
			Row{Label: "Network latency", Value: netLatency(c.MicNet)},
			Row{Label: "Jitter", Value: netJitter(c.MicNet)},
			Row{Label: "Send queue", Value: fmt.Sprintf("%d", c.QueueDepth)},
			Row{Label: "Queue peak", Value: fmt.Sprintf("%d", c.QueuePeak)},
			Row{Label: "Connected", Value: formatDuration(c.ConnectedSec)},
			Row{Label: "Frames", Value: fmt.Sprintf("%d", c.Stream.Frames)},
			Row{Label: "Dropped", Value: fmt.Sprintf("%d", c.Stream.Dropped)},
			Row{Label: "Wire total", Value: emptyDash(c.Stream.TotalWire)},
			Row{Label: "PCM total", Value: emptyDash(c.Stream.TotalPCM)},
		)
		if c.App != "" || c.Protocol != 0 {
			card.Rows = append(card.Rows, Row{Label: "Peer", Value: peerText(c.App, c.Protocol)})
		}
		if c.SendsMic || c.MicBytesRx > 0 {
			card.Rows = append(card.Rows, Row{Label: "Mic received", Value: formatBytes(c.MicBytesRx)})
		}
		if !c.Audio {
			card.Rows = append(card.Rows, Row{Value: "not receiving audio"})
		}
		snap.Cards = append(snap.Cards, card)
		if rows := clockRows(c.Clock); len(rows) > 0 {
			snap.Cards = append(snap.Cards, Card{Title: "Clock sync " + c.Addr, Rows: rows})
		}
	}
	return snap
}

func streamCard(title string, s stats.Snapshot, role, codec string, bitrate, peak int) Card {
	return Card{Title: title, Rows: []Row{
		{Label: "Frame rate", Value: fmt.Sprintf("%.1f fps", s.FramesPerSec)},
		{Label: "RMS", Value: fmt.Sprintf("%d%%", pctLevel(s.RMS))},
		{Label: "Codec", Value: codecLine(role, codec, bitrate)},
		{Label: "Compression", Value: compressionLine(s, codec)},
		{Label: "Wire", Value: wireLine(s)},
		{Label: "Peak", Peak: peak},
	}}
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
