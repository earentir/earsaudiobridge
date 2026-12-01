package panel

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/earentir/audiobridge/internal/proto"
)

// ProbeResult is a successful audio-port handshake.
type ProbeResult struct {
	Codec       string
	BitrateKbps int
	Rate        int
	Channels    int
	Elapsed     time.Duration
}

func (r ProbeResult) String() string {
	line := fmt.Sprintf("hello ok, %s", r.Codec)
	if r.Codec == "opus" && r.BitrateKbps > 0 {
		line += fmt.Sprintf(" @ %d kbit/s", r.BitrateKbps)
	}
	return fmt.Sprintf("%s, %d Hz, %d ch, %s", line, r.Rate, r.Channels, r.Elapsed.Round(time.Millisecond))
}

// ProbeAudio dials the stream port, sends a handshake, and reads the Hello frame.
// The connection is closed immediately. It does not replace a live client session.
func ProbeAudio(addr string, timeout time.Duration) (ProbeResult, error) {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return ProbeResult{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if _, err := conn.Write(proto.BuildHandshake(proto.FlagWantsAudio, time.Now())); err != nil {
		return ProbeResult{}, err
	}
	t, payload, err := proto.ReadFrame(conn)
	if err != nil {
		return ProbeResult{}, err
	}
	if t != proto.TypeHello {
		return ProbeResult{}, fmt.Errorf("expected hello frame, got type %d", t)
	}
	var hello proto.Hello
	if err := json.Unmarshal(payload, &hello); err != nil {
		return ProbeResult{}, err
	}
	// Drain nothing else. Closing drops the probe client.
	_, _ = io.CopyN(io.Discard, conn, 0)
	codec := hello.Codec.Name
	if codec == "" {
		codec = "none"
	}
	return ProbeResult{
		Codec:       codec,
		BitrateKbps: hello.Codec.BitrateKbps,
		Rate:        hello.Audio.Rate,
		Channels:    hello.Audio.Channels,
		Elapsed:     time.Since(start),
	}, nil
}
