package panel

import "testing"

func TestDetectFace(t *testing.T) {
	c, err := DetectFace([]byte(`{"role":"client","playback_enabled":true}`))
	if err != nil || c != FaceClient {
		t.Fatalf("client: %v %v", c, err)
	}
	s, err := DetectFace([]byte(`{"role":"server","capture_targets":["a"]}`))
	if err != nil || s != FaceServer {
		t.Fatalf("server: %v %v", s, err)
	}
	s, err = DetectFace([]byte(`{"capture_targets":[]}`))
	if err != nil || s != FaceServer {
		t.Fatalf("fallback server: %v %v", s, err)
	}
	c, err = DetectFace([]byte(`{"playback_enabled":false}`))
	if err != nil || c != FaceClient {
		t.Fatalf("fallback client: %v %v", c, err)
	}
	if _, err := DetectFace([]byte(`{"version":"1"}`)); err == nil {
		t.Fatal("expected error")
	}
}

func TestPresentClientRows(t *testing.T) {
	st := clientState{Version: "0.1.148", PlaybackEnabled: true, Server: "192.168.178.40:4600", Backend: "native"}
	var stats clientStats
	stats.Status = "connected"
	stats.AudioFormat = "48000 Hz stereo s16le"
	stats.MicFormat = "48000 Hz mono s16le"
	stats.Compression.Codec = "none"
	stats.Stats.Playback.FramesPerSec = 50
	stats.Stats.Playback.BandwidthKbps = 1553
	stats.Stats.TotalIngressKbps = 1553
	stats.Stats.WireFrameMS = 20
	stats.Stats.PlaybackLatencyMS = 60
	stats.Stats.ConnectedSec = 601
	stats.Stats.Clock.Synced = true
	stats.Stats.Clock.OffsetMS = 2397.5
	stats.Stats.Clock.RTTMS = 1.3
	stats.Stats.Process.CPUPercent = 0
	stats.Stats.Process.RSS = "66.17 MB"
	snap := presentClient(st, stats, clientPeaks{})
	if snap.Face != FaceClient || snap.RSS != "66.17 MB" {
		t.Fatalf("header %+v", snap)
	}
	if !hasCard(snap, "Playback signal") || !hasCard(snap, "Playback session") || !hasCard(snap, "Clock sync") {
		t.Fatalf("cards %#v", titles(snap))
	}
	if snap.FormatLine != "Stream 48000 Hz stereo s16le | mic 48000 Hz mono s16le | codec none" {
		t.Fatal(snap.FormatLine)
	}
	signal := cardByTitle(snap, "Playback signal")
	session := cardByTitle(snap, "Playback session")
	if !hasRow(signal, "Frame rate", "50.0 fps") || !hasRow(session, "Connected", "10m 1s") {
		t.Fatalf("rows signal=%+v session=%+v", signal.Rows, session.Rows)
	}
}

func TestPresentServerEmptyClients(t *testing.T) {
	snap := presentServer(serverState{Version: "1", Backend: "pipewire", StreamGain: 100}, serverStats{}, serverPeaks{})
	if snap.Face != FaceServer || snap.Server == nil || snap.Server.StreamGain != 100 {
		t.Fatalf("%+v", snap.Server)
	}
	found := false
	for _, c := range snap.Cards {
		if c.Title == "Clients" {
			found = true
		}
	}
	if !found {
		t.Fatalf("cards %#v", titles(snap))
	}
}

func hasCard(s Snapshot, title string) bool {
	return cardByTitle(s, title).Title == title
}

func cardByTitle(s Snapshot, title string) Card {
	for _, c := range s.Cards {
		if c.Title == title {
			return c
		}
	}
	return Card{}
}

func titles(s Snapshot) []string {
	out := make([]string, len(s.Cards))
	for i, c := range s.Cards {
		out[i] = c.Title
	}
	return out
}

func TestOverlayPeaksKeepsOrder(t *testing.T) {
	st := clientState{PlaybackEnabled: true, MicEnabled: true}
	snap := presentClient(st, clientStats{}, clientPeaks{})
	var p clientPeaks
	p.Peaks.Playback.Peak = 16000
	p.Peaks.Mic.Peak = 8000
	snap = overlayPeaks(snap, clientPeakLevels(st, p))
	if !snap.PeakOnly {
		t.Fatal("expected peak-only tick")
	}
	play := cardByTitle(snap, "Playback signal")
	mic := cardByTitle(snap, "Mic signal")
	if peakOf(play) != 16000 || peakOf(mic) != 8000 {
		t.Fatalf("peaks play=%d mic=%d", peakOf(play), peakOf(mic))
	}
}

func peakOf(c Card) int {
	for _, r := range c.Rows {
		if r.Label == "Peak" {
			return r.Peak
		}
	}
	return -1
}

func hasRow(c Card, label, value string) bool {
	for _, r := range c.Rows {
		if r.Label == label && r.Value == value {
			return true
		}
	}
	return false
}
