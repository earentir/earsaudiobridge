package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Session polls one dashboard and posts the same JSON the web pages post.
type Session struct {
	mu          sync.Mutex
	target      string
	client      *http.Client
	snap        Snapshot
	statsEvery  time.Duration
	peakEvery   time.Duration
	layoutEvery time.Duration
	lastStatus  string
	onNotify    func(title, body string)
	updated     func()
}

func NewSession(target string, onNotify func(string, string), updated func()) *Session {
	return &Session{
		target:      NormalizeTarget(target),
		client:      &http.Client{Timeout: 3 * time.Second},
		statsEvery:  250 * time.Millisecond,
		peakEvery:   100 * time.Millisecond,
		layoutEvery: 2 * time.Second,
		onNotify:    onNotify,
		updated:     updated,
	}
}

func (s *Session) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snap
}

func (s *Session) Target() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.target
}

func (s *Session) SetTarget(target string) {
	s.mu.Lock()
	s.target = NormalizeTarget(target)
	s.snap = Snapshot{}
	s.lastStatus = ""
	s.mu.Unlock()
	if s.updated != nil {
		s.updated()
	}
}

func (s *Session) SetIntervals(statsEvery, peakEvery time.Duration) {
	if statsEvery < 5*time.Millisecond {
		statsEvery = 5 * time.Millisecond
	}
	if peakEvery < 5*time.Millisecond {
		peakEvery = 5 * time.Millisecond
	}
	s.mu.Lock()
	s.statsEvery = statsEvery
	s.peakEvery = peakEvery
	s.mu.Unlock()
}

func (s *Session) intervals() (statsEvery, peakEvery, layoutEvery time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.statsEvery, s.peakEvery, s.layoutEvery
}

// Run polls until ctx is cancelled.
func (s *Session) Run(ctx context.Context) {
	var lastStats, lastPeak, lastLayout time.Time
	var state clientState
	var serverSt serverState
	var cstats clientStats
	var sstats serverStats
	var cpeaks clientPeaks
	var speaks serverPeaks
	face := FaceUnknown
	tick := time.NewTicker(15 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			statsEvery, peakEvery, layoutEvery := s.intervals()
			target := s.Target()
			changed := false
			if face == FaceUnknown || now.Sub(lastLayout) >= layoutEvery {
				body, err := s.get(target + "/api/state")
				lastLayout = now
				if err != nil {
					s.setErr(err.Error())
					continue
				}
				next, err := DetectFace(body)
				if err != nil {
					s.setErr(err.Error())
					continue
				}
				if next != face {
					face = next
					cstats, sstats = clientStats{}, serverStats{}
					cpeaks, speaks = clientPeaks{}, serverPeaks{}
				}
				switch face {
				case FaceClient:
					_ = json.Unmarshal(body, &state)
					if state.Web.LayoutPollMS > 0 {
						s.mu.Lock()
						s.layoutEvery = time.Duration(state.Web.LayoutPollMS) * time.Millisecond
						s.mu.Unlock()
					}
				case FaceServer:
					_ = json.Unmarshal(body, &serverSt)
					if serverSt.Web.LayoutPollMS > 0 {
						s.mu.Lock()
						s.layoutEvery = time.Duration(serverSt.Web.LayoutPollMS) * time.Millisecond
						s.mu.Unlock()
					}
				}
				changed = true
			}
			if now.Sub(lastStats) >= statsEvery {
				lastStats = now
				if body, err := s.get(target + "/api/stats"); err == nil {
					switch face {
					case FaceClient:
						_ = json.Unmarshal(body, &cstats)
					case FaceServer:
						_ = json.Unmarshal(body, &sstats)
					}
					changed = true
				}
			}
			if now.Sub(lastPeak) >= peakEvery {
				lastPeak = now
				if body, err := s.get(target + "/api/peaks"); err == nil {
					switch face {
					case FaceClient:
						_ = json.Unmarshal(body, &cpeaks)
					case FaceServer:
						_ = json.Unmarshal(body, &speaks)
					}
					changed = true
				}
			}
			if !changed || face == FaceUnknown {
				continue
			}
			var snap Snapshot
			switch face {
			case FaceClient:
				snap = presentClient(state, cstats, cpeaks)
			case FaceServer:
				snap = presentServer(serverSt, sstats, speaks)
			}
			s.publish(snap)
		}
	}
}

func (s *Session) publish(snap Snapshot) {
	s.mu.Lock()
	if snap.Face == FaceClient && snap.Client != nil {
		status := snap.Client.Status
		prev := s.lastStatus
		if prev != "" && status != prev {
			if status == "connected" && s.onNotify != nil {
				s.onNotify("Ears Audio Bridge", "Connected to "+snap.Client.Server)
			}
			if status == "disconnected" && snap.Client.LastError != "" && s.onNotify != nil {
				s.onNotify("Ears Audio Bridge", "Disconnected: "+snap.Client.LastError)
			}
		}
		if status != "" {
			s.lastStatus = status
		}
	}
	s.snap = snap
	s.mu.Unlock()
	if s.updated != nil {
		s.updated()
	}
}

func (s *Session) setErr(msg string) {
	s.mu.Lock()
	s.snap.Err = msg
	s.mu.Unlock()
	if s.updated != nil {
		s.updated()
	}
}

func (s *Session) get(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("%s: %s", res.Status, bytes.TrimSpace(body))
	}
	return body, nil
}

// PostJSON sends one dashboard write. The service owns the audio session.
func (s *Session) PostJSON(path string, body any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, s.Target()+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	msg, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	if res.StatusCode >= 300 {
		return fmt.Errorf("%s: %s", res.Status, bytes.TrimSpace(msg))
	}
	return nil
}

// TestDashboard fetches /api/state and reports the role without switching the poll target.
func TestDashboard(target string) (string, error) {
	target = NormalizeTarget(target)
	client := &http.Client{Timeout: 3 * time.Second}
	res, err := client.Get(target + "/api/state")
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if res.StatusCode >= 300 {
		return "", fmt.Errorf("%s: %s", res.Status, bytes.TrimSpace(body))
	}
	face, err := DetectFace(body)
	if err != nil {
		return "", err
	}
	var ver struct {
		Version string `json:"version"`
	}
	_ = json.Unmarshal(body, &ver)
	return fmt.Sprintf("%s %s", face, ver.Version), nil
}
