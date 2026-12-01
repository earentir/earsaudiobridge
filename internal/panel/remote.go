package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

const peakHz = 60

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

	face     Face
	clientSt clientState
	serverSt serverState
	cstats   clientStats
	sstats   serverStats
}

func NewSession(target string, onNotify func(string, string), updated func()) *Session {
	return &Session{
		target:      NormalizeTarget(target),
		client:      &http.Client{Timeout: 3 * time.Second, Transport: peakTransport()},
		statsEvery:  150 * time.Millisecond,
		peakEvery:   time.Second / peakHz,
		layoutEvery: 2 * time.Second,
		onNotify:    onNotify,
		updated:     updated,
	}
}

func peakTransport() *http.Transport {
	dialer := &net.Dialer{Timeout: time.Second, KeepAlive: 30 * time.Second}
	t := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         dialer.DialContext,
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        8,
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout:     30 * time.Second,
		TLSHandshakeTimeout: time.Second,
	}
	if dt, ok := http.DefaultTransport.(*http.Transport); ok {
		t = dt.Clone()
		t.DialContext = dialer.DialContext
		t.MaxIdleConns = 8
		t.MaxIdleConnsPerHost = 4
		t.TLSHandshakeTimeout = time.Second
	}
	return t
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
	s.face = FaceUnknown
	s.clientSt = clientState{}
	s.serverSt = serverState{}
	s.cstats = clientStats{}
	s.sstats = serverStats{}
	s.mu.Unlock()
	if s.updated != nil {
		s.updated()
	}
}

func (s *Session) intervals() (statsEvery, peakEvery, layoutEvery time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.statsEvery, s.peakEvery, s.layoutEvery
}

// Run polls until ctx is cancelled. Peaks run on their own 60 Hz loop so
// /api/stats and /api/state cannot stall the meters behind the audio.
func (s *Session) Run(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		s.pollLayoutStats(ctx)
	}()
	go func() {
		defer wg.Done()
		s.pollPeaks(ctx)
	}()
	wg.Wait()
}

func (s *Session) pollLayoutStats(ctx context.Context) {
	var lastStats, lastLayout time.Time
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			statsEvery, _, layoutEvery := s.intervals()
			target := s.Target()
			s.mu.Lock()
			face := s.face
			s.mu.Unlock()
			changed := false
			if face == FaceUnknown || now.Sub(lastLayout) >= layoutEvery {
				body, err := s.get(ctx, target+"/api/state")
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
				s.mu.Lock()
				if next != s.face {
					s.face = next
					s.cstats, s.sstats = clientStats{}, serverStats{}
				}
				switch s.face {
				case FaceClient:
					_ = json.Unmarshal(body, &s.clientSt)
					if s.clientSt.Web.LayoutPollMS > 0 {
						s.layoutEvery = time.Duration(s.clientSt.Web.LayoutPollMS) * time.Millisecond
					}
				case FaceServer:
					_ = json.Unmarshal(body, &s.serverSt)
					if s.serverSt.Web.LayoutPollMS > 0 {
						s.layoutEvery = time.Duration(s.serverSt.Web.LayoutPollMS) * time.Millisecond
					}
				}
				face = s.face
				s.mu.Unlock()
				changed = true
			}
			if now.Sub(lastStats) >= statsEvery {
				lastStats = now
				if body, err := s.get(ctx, target+"/api/stats"); err == nil {
					s.mu.Lock()
					switch s.face {
					case FaceClient:
						_ = json.Unmarshal(body, &s.cstats)
					case FaceServer:
						_ = json.Unmarshal(body, &s.sstats)
					}
					s.mu.Unlock()
					changed = true
				}
			}
			if !changed || face == FaceUnknown {
				continue
			}
			s.publishFull()
		}
	}
}

func (s *Session) pollPeaks(ctx context.Context) {
	_, peakEvery, _ := s.intervals()
	if peakEvery <= 0 {
		peakEvery = time.Second / peakHz
	}
	tick := time.NewTicker(peakEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			s.mu.Lock()
			face := s.face
			s.mu.Unlock()
			if face == FaceUnknown {
				continue
			}
			peakCtx, cancel := context.WithTimeout(ctx, 40*time.Millisecond)
			body, err := s.get(peakCtx, s.Target()+"/api/peaks")
			cancel()
			if err != nil {
				continue
			}
			var cpeaks clientPeaks
			var speaks serverPeaks
			s.mu.Lock()
			switch s.face {
			case FaceClient:
				_ = json.Unmarshal(body, &cpeaks)
				if s.snap.Face != FaceClient {
					s.mu.Unlock()
					continue
				}
				s.snap = overlayPeaks(s.snap, clientPeakLevels(s.clientSt, cpeaks))
			case FaceServer:
				_ = json.Unmarshal(body, &speaks)
				if s.snap.Face != FaceServer {
					s.mu.Unlock()
					continue
				}
				s.snap = overlayPeaks(s.snap, serverPeakLevels(s.serverSt, s.sstats, speaks))
			default:
				s.mu.Unlock()
				continue
			}
			s.mu.Unlock()
			if s.updated != nil {
				s.updated()
			}
		}
	}
}

func (s *Session) publishFull() {
	s.mu.Lock()
	kept := peakRows(s.snap)
	var snap Snapshot
	switch s.face {
	case FaceClient:
		snap = overlayPeaks(presentClient(s.clientSt, s.cstats, clientPeaks{}), kept)
	case FaceServer:
		snap = overlayPeaks(presentServer(s.serverSt, s.sstats, serverPeaks{}), kept)
	}
	snap.PeakOnly = false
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

func (s *Session) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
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
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.Target()+path, bytes.NewReader(raw))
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
