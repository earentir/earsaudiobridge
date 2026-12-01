// Package proto implements the TCP stream used between server and client.
//
// See protocol.md in the repository root for the normative description.
//
// Handshake: client sends magic (4) + flags (1) + client send time (8 BE unix ns).
// Server replies with Hello (TypeHello, includes TimeInfo). Client replies with
// TypeTimeSync. After that both sides exchange frames:
// [1 byte type][4 byte BE length][payload].
//
// TypeAudio and TypeMic payloads are prefixed with an 8-byte big-endian
// send timestamp (sender local unix nanoseconds). Receivers correct latency
// using the clock offset from the handshake.
package proto

import (
	"encoding/binary"
	"fmt"
	"io"
)

// Magic is the 4-byte stream identity on the wire. Peers still on the last
// release use ABR1; EAB1 is accepted on connect for forward migration.
const Magic = "ABR1"

// MagicEAB1 is the next family tag (see protocol.md); ParseHandshake accepts it.
const MagicEAB1 = "EAB1"

// Protocol is the Hello / TimeAck version this binary speaks.
const Protocol = 1

// ProtocolMin is the oldest Hello / TimeAck version this binary will accept.
const ProtocolMin = 1

// HandshakeLen is magic (4) + flags (1) + client send time (8).
const HandshakeLen = 13

// Client capability flags.
const (
	FlagWantsAudio byte = 1 << 0
	FlagSendsMic   byte = 1 << 1
)

// Frame types.
const (
	TypeHello    byte = 0 // server -> client, JSON Hello (session start)
	TypeAudio    byte = 1 // server -> client, PCM or encoded audio frame
	TypeMic      byte = 2 // client -> server, raw s16le PCM
	TypeReconfig byte = 3 // server -> client, JSON Hello with updated codec (no Time)
	TypeTimeSync byte = 4 // client -> server, JSON TimeAck
)

// MaxFrame is the largest accepted payload (1 s of 48 kHz stereo s16le is 192000 B).
const MaxFrame = 1 << 20

// Hello is the server session announcement. Time is required on TypeHello and
// omitted on TypeReconfig.
type Hello struct {
	Protocol    int       `json:"protocol"`
	ProtocolMin int       `json:"protocol_min"`
	App         string    `json:"app,omitempty"`
	Role        string    `json:"role,omitempty"`
	Audio       Format    `json:"audio"`
	Mic         Format    `json:"mic"`
	Codec       CodecInfo `json:"codec"`
	Time        *TimeInfo `json:"time,omitempty"`
}

// TimeInfo is the first three timestamps of the clock exchange (unix nanoseconds).
type TimeInfo struct {
	ClientSendNS int64 `json:"client_send_ns"`
	ServerRecvNS int64 `json:"server_recv_ns"`
	ServerSendNS int64 `json:"server_send_ns"`
}

// TimeAck is the fourth timestamp plus the client's protocol identity.
type TimeAck struct {
	Protocol     int    `json:"protocol"`
	ProtocolMin  int    `json:"protocol_min"`
	App          string `json:"app,omitempty"`
	ClientRecvNS int64  `json:"client_recv_ns"`
}

// CodecInfo describes compression on the server -> client audio stream.
type CodecInfo struct {
	Name        string `json:"name"`         // none | opus | flac
	BitrateKbps int    `json:"bitrate_kbps"` // opus target bitrate; 0 for none/flac
}

// Format is a raw PCM stream description (always s16le).
type Format struct {
	Rate     int `json:"rate"`
	Channels int `json:"channels"`
}

// Compatible reports whether a peer's protocol range overlaps ours.
func Compatible(peerProto, peerMin int) error {
	if peerProto == 0 {
		// ABR1-era Hello/TimeAck omitted protocol; treat as 1.
		peerProto = 1
		peerMin = 1
	}
	if peerMin == 0 {
		peerMin = peerProto
	}
	if Protocol < peerMin {
		return fmt.Errorf("proto: we speak %d, peer requires >= %d", Protocol, peerMin)
	}
	if peerProto < ProtocolMin {
		return fmt.Errorf("proto: peer speaks %d, we require >= %d", peerProto, ProtocolMin)
	}
	return nil
}

// WriteFrame writes one frame to w.
func WriteFrame(w io.Writer, t byte, payload []byte) error {
	hdr := make([]byte, 5)
	hdr[0] = t
	binary.BigEndian.PutUint32(hdr[1:], uint32(len(payload)))
	if _, err := w.Write(hdr); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

// ReadFrame reads one frame from r.
func ReadFrame(r io.Reader) (byte, []byte, error) {
	hdr := make([]byte, 5)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return 0, nil, err
	}
	n := binary.BigEndian.Uint32(hdr[1:])
	if n > MaxFrame {
		return 0, nil, fmt.Errorf("proto: frame of %d bytes exceeds limit", n)
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return 0, nil, err
	}
	return hdr[0], buf, nil
}
