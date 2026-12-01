package proto

import (
	"testing"
	"time"
)

func TestParseHandshakeEAB1(t *testing.T) {
	now := time.Unix(0, 1_700_000_000_000_000_000)
	hs := BuildHandshake(FlagWantsAudio|FlagSendsMic, now)
	if string(hs[:4]) != "EAB1" {
		t.Fatalf("magic %q", hs[:4])
	}
	flags, t0, ok := ParseHandshake(hs)
	if !ok || flags != FlagWantsAudio|FlagSendsMic || t0 != now.UnixNano() {
		t.Fatalf("flags=%d t0=%d ok=%v", flags, t0, ok)
	}
}

func TestParseHandshakeRejectsABR1(t *testing.T) {
	hs := BuildHandshake(FlagWantsAudio, time.Now())
	copy(hs[:4], "ABR1")
	if _, _, ok := ParseHandshake(hs); ok {
		t.Fatal("ABR1 must fail")
	}
}

func TestCompatible(t *testing.T) {
	if err := Compatible(Protocol, ProtocolMin); err != nil {
		t.Fatal(err)
	}
	if err := Compatible(0, 1); err == nil {
		t.Fatal("missing protocol")
	}
	if err := Compatible(99, 99); err == nil {
		t.Fatal("peer min 99 must reject us")
	}
}
