package proto

import (
	"testing"
	"time"
)

func TestParseHandshakeABR1(t *testing.T) {
	now := time.Unix(0, 1_700_000_000_000_000_000)
	hs := BuildHandshake(FlagWantsAudio|FlagSendsMic, now)
	if string(hs[:4]) != Magic {
		t.Fatalf("magic %q", hs[:4])
	}
	flags, t0, ok := ParseHandshake(hs)
	if !ok || flags != FlagWantsAudio|FlagSendsMic || t0 != now.UnixNano() {
		t.Fatalf("flags=%d t0=%d ok=%v", flags, t0, ok)
	}
}

func TestParseHandshakeEAB1(t *testing.T) {
	hs := BuildHandshake(FlagWantsAudio, time.Now())
	copy(hs[:4], MagicEAB1)
	flags, _, ok := ParseHandshake(hs)
	if !ok || flags != FlagWantsAudio {
		t.Fatalf("EAB1 magic rejected flags=%d ok=%v", flags, ok)
	}
}

func TestCompatible(t *testing.T) {
	if err := Compatible(Protocol, ProtocolMin); err != nil {
		t.Fatal(err)
	}
	if err := Compatible(0, 0); err != nil {
		t.Fatalf("legacy omitted protocol: %v", err)
	}
	if err := Compatible(99, 99); err == nil {
		t.Fatal("peer min 99 must reject us")
	}
}