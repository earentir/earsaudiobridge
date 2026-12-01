package panel

import (
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

func TestSettingsWidgetsLayout(t *testing.T) {
	session := NewSession("http://127.0.0.1:4680", nil, nil)
	act := &actions{session: session, err: state.NewSignal("")}
	client := clientSettings(act, Snapshot{
		Face: FaceClient,
		Client: &clientFace{
			Server: "192.168.1.8:4600", PlaybackEnabled: true, PlaybackGain: 100, LatencyMS: 60,
		},
	})
	size := client.Layout(nil, geometry.Constraints{MaxWidth: 400, MaxHeight: 4000})
	if size.Height < 40 {
		t.Fatalf("client settings height %v", size.Height)
	}
	server := serverSettings(act, Snapshot{
		Face: FaceServer,
		Server: &serverFace{
			CaptureSource: "ears.monitor", CaptureTargets: []string{"ears.monitor"},
			Codec: "opus", BitrateKbps: 96, BitrateChoices: []int{64, 96},
			StreamGain: 100, VolumeSupported: true,
		},
	})
	size = server.Layout(nil, geometry.Constraints{MaxWidth: 400, MaxHeight: 4000})
	if size.Height < 40 {
		t.Fatalf("server settings height %v", size.Height)
	}
	view := newStatsView()
	view.set(Snapshot{Face: FaceClient, Cards: []Card{{Title: "Playback rx", Rows: []Row{{Label: "Peak", Peak: 30000}}}}})
	size = view.Layout(nil, geometry.Constraints{MaxWidth: 800, MaxHeight: 2000})
	if size.Height < 20 {
		t.Fatalf("stats height %v", size.Height)
	}
	_ = widget.Widget(view)
}
