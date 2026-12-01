package panel

import (
	"encoding/json"
	"io"
	"net"
	"testing"
	"time"

	"github.com/earentir/audiobridge/internal/proto"
)

func TestProbeAudio(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		buf := make([]byte, proto.HandshakeLen)
		if _, err := io.ReadFull(conn, buf); err != nil {
			return
		}
		if _, _, ok := proto.ParseHandshake(buf); !ok {
			return
		}
		hello, _ := json.Marshal(proto.Hello{
			Audio: proto.Format{Rate: 48000, Channels: 2},
			Codec: proto.CodecInfo{Name: "opus", BitrateKbps: 96},
		})
		_ = proto.WriteFrame(conn, proto.TypeHello, hello)
	}()

	got, err := ProbeAudio(ln.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got.Codec != "opus" || got.BitrateKbps != 96 || got.Rate != 48000 || got.Channels != 2 {
		t.Fatalf("%+v", got)
	}
}

func TestProbeAudioRejectsBadFrame(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		buf := make([]byte, proto.HandshakeLen)
		_, _ = io.ReadFull(conn, buf)
		_ = proto.WriteFrame(conn, proto.TypeAudio, []byte{1})
	}()
	if _, err := ProbeAudio(ln.Addr().String(), 2*time.Second); err == nil {
		t.Fatal("expected error")
	}
}
