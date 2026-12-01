package panel

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/earentir/audiobridge/internal/audio"
	"github.com/earentir/audiobridge/internal/procmon"
	"github.com/earentir/audiobridge/internal/proto"
	"github.com/earentir/audiobridge/internal/stats"
)

// Face is which service the dashboard belongs to.
type Face int

const (
	FaceUnknown Face = iota
	FaceClient
	FaceServer
)

func (f Face) String() string {
	switch f {
	case FaceClient:
		return "client"
	case FaceServer:
		return "server"
	default:
		return ""
	}
}

// Row is one label/value line. Peak >= 0 draws a meter instead of a value.
type Row struct {
	Label string
	Value string
	Peak  int
	Head  bool
}

// Card is one stats block.
type Card struct {
	Title string
	Rows  []Row
}

// Snapshot is the latest dashboard view for the panel.
type Snapshot struct {
	Face        Face
	Err         string
	Version     string
	Backend     string
	CPU         float64
	RSS         string
	HeaderRight string
	HeaderMid   string
	Cards       []Card
	FormatLine  string
	StreamFmt   string
	MicFmt      string

	Client *clientFace
	Server *serverFace

	// PeakOnly is a 60 Hz meter tick: update peak bars, leave the rest of the form alone.
	PeakOnly bool
}

type clientFace struct {
	Server               string
	Status               string
	LastError            string
	PlaybackEnabled      bool
	MicEnabled           bool
	PlaybackGain         int
	PlaybackMuted        bool
	MicGain              int
	MicMuted             bool
	VolumeSupported      bool
	PlaybackDevice       string
	MicDevice            string
	PlaybackDeviceVolume int
	PlaybackDeviceMuted  bool
	MicDeviceVolume      int
	MicDeviceMuted       bool
	LatencyMS            int
	Outputs              []audio.Device
	Inputs               []audio.Device
}

type serverFace struct {
	CaptureSource   string
	CaptureTargets  []string
	Codec           string
	BitrateKbps     int
	BitrateChoices  []int
	StreamGain      int
	StreamMuted     bool
	VolumeSupported bool
	MicEnabled      bool
	Sinks           []audio.Device
	Sources         []audio.Device
}

// SettingsKey changes when the settings widgets must be rebuilt.
func (s Snapshot) SettingsKey() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d|", s.Face)
	if c := s.Client; c != nil {
		fmt.Fprintf(&b, "c:%v:%v:%v:%s:%s:", c.PlaybackEnabled, c.MicEnabled, c.VolumeSupported, c.PlaybackDevice, c.MicDevice)
		for _, d := range c.Outputs {
			b.WriteString(d.Name)
			b.WriteByte(',')
		}
		b.WriteByte('|')
		for _, d := range c.Inputs {
			b.WriteString(d.Name)
			b.WriteByte(',')
		}
	}
	if sv := s.Server; sv != nil {
		fmt.Fprintf(&b, "s:%v:%s:%s:", sv.VolumeSupported, sv.Codec, sv.CaptureSource)
		for _, t := range sv.CaptureTargets {
			b.WriteString(t)
			b.WriteByte(',')
		}
		b.WriteByte('|')
		for _, d := range sv.Sinks {
			b.WriteString(d.Name)
			b.WriteByte(',')
		}
		b.WriteByte('|')
		for _, d := range sv.Sources {
			b.WriteString(d.Name)
			b.WriteByte(',')
		}
	}
	return b.String()
}

type roleDoc struct {
	Role            string   `json:"role"`
	CaptureTargets  []string `json:"capture_targets"`
	PlaybackEnabled *bool    `json:"playback_enabled"`
}

// DetectFace reads role, with a fallback for a dashboard that predates the field.
func DetectFace(state []byte) (Face, error) {
	var doc roleDoc
	if err := json.Unmarshal(state, &doc); err != nil {
		return FaceUnknown, err
	}
	switch doc.Role {
	case "client":
		return FaceClient, nil
	case "server":
		return FaceServer, nil
	}
	if doc.PlaybackEnabled != nil {
		return FaceClient, nil
	}
	if doc.CaptureTargets != nil {
		return FaceServer, nil
	}
	return FaceUnknown, fmt.Errorf("dashboard did not identify itself")
}

type clientState struct {
	Version              string         `json:"version"`
	Role                 string         `json:"role"`
	Status               string         `json:"status"`
	Server               string         `json:"server"`
	Backend              string         `json:"backend"`
	LastError            string         `json:"last_error"`
	AudioFormat          string         `json:"audio_format"`
	MicFormat            string         `json:"mic_format"`
	PeerApp              string         `json:"peer_app"`
	PeerProtocol         int            `json:"peer_protocol"`
	PlaybackEnabled      bool           `json:"playback_enabled"`
	MicEnabled           bool           `json:"mic_enabled"`
	PlaybackDevice       string         `json:"playback_device"`
	MicDevice            string         `json:"mic_device"`
	LatencyMS            int            `json:"latency_ms"`
	PlaybackGain         int            `json:"playback_gain"`
	PlaybackMuted        bool           `json:"playback_muted"`
	MicGain              int            `json:"mic_gain"`
	MicMuted             bool           `json:"mic_muted"`
	VolumeSupported      bool           `json:"volume_supported"`
	PlaybackDeviceVolume int            `json:"playback_device_volume"`
	PlaybackDeviceMuted  bool           `json:"playback_device_muted"`
	MicDeviceVolume      int            `json:"mic_device_volume"`
	MicDeviceMuted       bool           `json:"mic_device_muted"`
	Outputs              []audio.Device `json:"outputs"`
	Inputs               []audio.Device `json:"inputs"`
	Stats                struct {
		Process procmon.Snapshot `json:"process"`
	} `json:"stats"`
	Web struct {
		StatsPollMS  int `json:"stats_poll_ms"`
		PeakPollMS   int `json:"peak_poll_ms"`
		LayoutPollMS int `json:"layout_poll_ms"`
	} `json:"web"`
}

type compression struct {
	Codec          string `json:"codec"`
	BitrateKbps    int    `json:"bitrate_kbps"`
	BitrateChoices []int  `json:"bitrate_choices"`
}

type clientStats struct {
	Status          string      `json:"status"`
	Server          string      `json:"server"`
	LastError       string      `json:"last_error"`
	Backend         string      `json:"backend"`
	AudioFormat     string      `json:"audio_format"`
	MicFormat       string      `json:"mic_format"`
	Compression     compression `json:"compression"`
	PlaybackEnabled bool        `json:"playback_enabled"`
	MicEnabled      bool        `json:"mic_enabled"`
	PeerApp         string      `json:"peer_app"`
	PeerProtocol    int         `json:"peer_protocol"`
	Stats           struct {
		Process           procmon.Snapshot  `json:"process"`
		Playback          stats.Snapshot    `json:"playback"`
		Mic               stats.Snapshot    `json:"mic"`
		PlaybackNet       stats.NetSnapshot `json:"playback_net"`
		Clock             proto.ClockView   `json:"clock"`
		TotalIngressKbps  float64           `json:"total_ingress_kbps"`
		TotalEgressKbps   float64           `json:"total_egress_kbps"`
		ConnectedSec      int               `json:"connected_sec"`
		WireFrameMS       int               `json:"wire_frame_ms"`
		PlaybackLatencyMS int               `json:"playback_latency_ms"`
		Server            string            `json:"server"`
	} `json:"stats"`
}

type clientPeaks struct {
	Peaks struct {
		Playback struct {
			Peak int `json:"peak"`
		} `json:"playback"`
		Mic struct {
			Peak int `json:"peak"`
		} `json:"mic"`
	} `json:"peaks"`
}

type serverState struct {
	Role            string           `json:"role"`
	Version         string           `json:"version"`
	Backend         string           `json:"backend"`
	CaptureTargets  []string         `json:"capture_targets"`
	CaptureSource   string           `json:"capture_source"`
	MicEnabled      bool             `json:"mic_enabled"`
	VolumeSupported bool             `json:"volume_supported"`
	Clients         int              `json:"clients"`
	Process         procmon.Snapshot `json:"process"`
	Compression     compression      `json:"compression"`
	AudioFormat     string           `json:"audio_format"`
	MicFormat       string           `json:"mic_format"`
	StreamGain      int              `json:"stream_gain"`
	StreamMuted     bool             `json:"stream_muted"`
	Sinks           []audio.Device   `json:"sinks"`
	Sources         []audio.Device   `json:"sources"`
	Web             struct {
		StatsPollMS  int `json:"stats_poll_ms"`
		PeakPollMS   int `json:"peak_poll_ms"`
		LayoutPollMS int `json:"layout_poll_ms"`
	} `json:"web"`
}

type serverClient struct {
	Addr         string            `json:"addr"`
	Audio        bool              `json:"audio"`
	SendsMic     bool              `json:"sends_mic"`
	QueueDepth   int               `json:"queue_depth"`
	QueuePeak    int               `json:"queue_peak"`
	LatencyMS    int               `json:"latency_ms"`
	ConnectedSec int               `json:"connected_sec"`
	MicBytesRx   uint64            `json:"mic_bytes_rx"`
	MicNet       stats.NetSnapshot `json:"mic_net"`
	Clock        proto.ClockView   `json:"clock"`
	Stream       stats.Snapshot    `json:"stream"`
	Peak         int               `json:"peak"`
	App          string            `json:"app"`
	Protocol     int               `json:"protocol"`
}

type serverStats struct {
	Clients     int         `json:"clients"`
	MicEnabled  bool        `json:"mic_enabled"`
	AudioFormat string      `json:"audio_format"`
	MicFormat   string      `json:"mic_format"`
	Compression compression `json:"compression"`
	Stats       struct {
		Process         procmon.Snapshot  `json:"process"`
		Capture         stats.Snapshot    `json:"capture"`
		Mic             stats.Snapshot    `json:"mic"`
		Clients         []serverClient    `json:"clients"`
		TotalWireKbps   float64           `json:"total_wire_kbps"`
		ClientCount     int               `json:"client_count"`
		StreamListen    string            `json:"stream_listen"`
		EncodeLatencyMS int               `json:"encode_latency_ms"`
		WireFrameMS     int               `json:"wire_frame_ms"`
		MicNet          stats.NetSnapshot `json:"mic_net"`
	} `json:"stats"`
}

type serverPeaks struct {
	Peaks struct {
		Capture struct {
			Peak int `json:"peak"`
		} `json:"capture"`
		Mic struct {
			Peak int `json:"peak"`
		} `json:"mic"`
		Clients []struct {
			Addr  string `json:"addr"`
			Audio bool   `json:"audio"`
			Peak  int    `json:"peak"`
		} `json:"clients"`
	} `json:"peaks"`
}

func pctLevel(v int) int {
	if v < 0 {
		v = 0
	}
	n := v * 100 / 32767
	if n > 100 {
		return 100
	}
	return n
}

func formatDuration(sec int) string {
	if sec <= 0 {
		return "—"
	}
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	if sec < 3600 {
		return fmt.Sprintf("%dm %ds", sec/60, sec%60)
	}
	return fmt.Sprintf("%dh %dm", sec/3600, (sec%3600)/60)
}

func formatBytes(n uint64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.2f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func formatCPU(p float64) string { return fmt.Sprintf("%.1f%%", p) }

func codecLine(role, codec string, bitrate int) string {
	switch codec {
	case "", "none":
		return role + ": PCM"
	case "opus":
		return fmt.Sprintf("%s: opus @ %d kbit/s", role, bitrate)
	case "flac":
		return role + ": flac lossless"
	default:
		return role + ": " + codec
	}
}

func compressionLine(s stats.Snapshot, codec string) string {
	if codec == "" || codec == "none" {
		return "none"
	}
	if s.CompressionSaving > 0 {
		return fmt.Sprintf("%.0f%% saved", s.CompressionSaving)
	}
	return codec
}

func wireLine(s stats.Snapshot) string {
	if s.CompressionRatio <= 0 {
		return "100% | session size"
	}
	return fmt.Sprintf("%.0f%% | session size", s.CompressionRatio*100)
}

func kbps(v float64) string { return fmt.Sprintf("%.0f kbit/s", v) }

func clockRows(c proto.ClockView) []Row {
	if !c.Synced {
		return nil
	}
	off := c.OffsetMS
	sign := "+"
	ahead := "ahead"
	if off < 0 {
		sign = ""
		ahead = "behind"
	}
	clientT := "—"
	serverT := "—"
	if c.ClientTimeNS != 0 {
		clientT = time.Unix(0, c.ClientTimeNS).Format("01/02/2006, 15:04:05")
	}
	if c.ServerTimeNS != 0 {
		serverT = time.Unix(0, c.ServerTimeNS).Format("01/02/2006, 15:04:05")
	}
	rtt := "—"
	if c.RTTMS > 0 {
		rtt = fmt.Sprintf("%.1f ms", c.RTTMS)
	}
	return []Row{
		{Label: "Client time", Value: clientT},
		{Label: "Server time", Value: serverT},
		{Label: "Clock offset", Value: fmt.Sprintf("%s%.1f ms (server %s)", sign, off, ahead)},
		{Label: "Sync RTT", Value: rtt},
	}
}

func netLatency(n stats.NetSnapshot) string {
	if n.Samples == 0 {
		return ""
	}
	return fmt.Sprintf("%.1f ms", n.LatencyMS)
}

func netJitter(n stats.NetSnapshot) string {
	if n.Samples == 0 {
		return ""
	}
	return fmt.Sprintf("%.1f ms", n.JitterMS)
}
