# Ears Audio Bridge protocol

This document is the stream and control-plane spec.

## Versioning

Four separate identities. Do not collapse them into one number.

| Identity | Who bumps it | Where it shows | Compatibility |
|---|---|---|---|
| **Protocol** | Hello / TimeAck / frame / PCM meaning | `Hello.protocol`, `Hello.protocol_min`, `TimeAck` same. EAB1 only; ABR1 had none | **Yes.** Overlap of protocol ranges. Magic is the family (`ABR1` vs `EAB1`), not this integer |
| **Server** | Server binary / features / dashboard | `--version`, `/api/state` `version`, Hello `app` (informational) | **No.** A new server may still speak the same protocol |
| **Client** | Client / mixer-client binary | `--version`, `/api/state` `version`, TimeAck `app` | **No.** Same as server |
| **GUI** | `earsaudiobridge-gui` only | `--version`, GUI about / title. **Never on the stream.** GUI talks HTTP :4680 | **No.** GUI can be newer or older than client/server as long as the JSON API it polls still works |

Examples: server `0.1.116`, client `0.1.148`, GUI `0.1.0` can sit on one LAN. They connect if magic + protocol ranges match. The GUI version is not sent in Hello.

Last-release tag **v0.1.114.0.1.148** is a combined ship label, not the protocol integer.

| Name | Where | What it is |
|---|---|---|
| **Magic** | First 4 bytes of the session | Family: `ABR1` (last release) or `EAB1` (new family) |
| **Protocol** | `Hello.protocol`, `TimeAck.protocol` | Integer version of Hello / TimeAck / frame meaning. **EAB1 only.** ABR1 had none |
| **Server / client version** | `Hello.app` / `TimeAck.app`, dashboards | That binary’s product string. Not a wire check |
| **GUI version** | GUI `--version` only | Product string for the panel. Not on EAB1 |

There is no TLS and no authentication on the stream port. Anyone who can reach it and speak the framing is a peer. Keep it on a trusted network (G2).

## Families

| | ABR1 | EAB1 |
|---|---|---|
| Status | Last **shipped** release | New family (this document). Working tree is not finished EAB1 |
| Tag | **v0.1.114.0.1.148** | not released as EAB1 yet |
| Magic | `ABR1` (`0x41 0x42 0x52 0x31`) | `EAB1` (`0x45 0x41 0x42 0x31`). `ABR1` fails handshake |
| PCM | s16le implied | **L24** named in Hello (W8) |
| Topology | One client process ↔ one server. Server fans out to many clients | Mixer-client: N sessions (W1) |

A future family would use `EAB2` and a new document.

### ABR1 vs EAB1

| | ABR1 (v0.1.114.0.1.148) | EAB1 |
|---|---|---|
| Magic | `ABR1` | `EAB1` (`ABR1` rejected) |
| Protocol version | none | Hello / TimeAck `protocol` + `protocol_min` |
| PCM | s16le implied | L24, named in Hello (W8) |
| Media seq | no | yes, TypeAudio / TypeMic (W4) |
| Transport | TCP only | TCP default, UDP optional, mix per session (W3) |
| Multicast | no | UDP group extra send, Hello unicast (W5) |
| Client | one server | N sessions, mix + optional per-stem devices (W1) |
| Stem align / delay | no | mixer-client only (W1) |
| Snapcast-style room lock | no | not EAB1 (O1) |
| DSP | gain/mute | float mix, limiter, optional EQ (G3) |
| RTP/RTCP | no | client egress mix/stems, L24 (W6) |
| SDP | no | GET on :4680, not media socket (W7) |
| HTTP | dashboard :4680 | same, `.sdp` (W7), cluster settings (W2) |
| Settings | per-process yaml | mixer :4680 mix truth; server :4680 capture (W2) |

Indexed fit vs LAN tools (Snapcast, AES67/Ravenna/Dante, VBAN, Scream, Pulse/PipeWire net, NetJack/zita): **W** wanted, **G** good, **O** okay, **P** poor. Build order: W8 → W4 → W3 → W5 → W1 → W2 → G3 → W6 → W7, then G1/G2. O/P are out of scope unless promoted.

## ABR1 (last release)

Shipped tag **v0.1.114.0.1.148**. This is the last released wire. Not uncommitted work, not EAB1.

| Piece | Shipped |
|---|---|
| Magic | `ABR1` (`0x41 0x42 0x52 0x31`) |
| Stream | TCP unicast, default `:4600` |
| Control | HTTP dashboard, default `:4680` (server all interfaces; client localhost) |
| Handshake | 13 bytes: magic 4 + flags 1 + `t0` 8 BE unix ns. Flags: wants audio, sends mic |
| Framing | `[type:1][len:4 BE][payload]`, max 1 MiB |
| Types | Hello 0, Audio 1, Mic 2, Reconfig 3, TimeSync 4 |
| Hello | JSON: `audio`/`mic` `{rate, channels}`, `codec` `{name: none\|opus\|flac, bitrate_kbps}`, `time` on first Hello only. No protocol integer, no app, no role, no sample-width |
| TimeAck | JSON `{client_recv_ns}` only |
| Clock | Four unix-ns stamps → offset + RTT. TypeAudio/TypeMic start with 8-byte send time |
| PCM | s16le interleaved. Mic always raw s16le. Codec `none` is s16le |
| Frames | 20 ms (FLAC 80 ms) |
| Topology | One client ↔ one server. Server fans the same capture to many clients |
| Product | Capture virtual sink, optional Opus/FLAC, playback + optional mic return, web UI, tray |

Handshake, flags, frame layout, clock formulas, and codec names are the same shapes as in [Working tree](#working-tree-this-checkout) except magic `ABR1`, no `protocol`/`protocol_min`/`app`/`role`, and PCM always s16le.

## EAB1 (new family)

Magic `EAB1`. Native PCM **L24** (W8). Hello names format and protocol version. TCP default; UDP optional (W3); multicast extra UDP send (W5). Sequence numbers on media (W4). Mixer-client: N sessions, stem align/delay (W1), float DSP (G3). Mix settings on mixer HTTP :4680 (W2). Client RTP/RTCP L24 egress (W6); SDP on HTTP :4680 only (W7). `ABR1` magic fails handshake.

EAB1 is audio on the stream port. Settings are HTTP :4680, not TypeHello beyond stream format.

### W8 L24 native PCM

Hello names sample format. TypeAudio/TypeMic PCM is L24 (24-bit packed). Mixer mixes in float (G3). Device DAC can dither. RTP (W6) is L24 too.

| | s16 (device only) | L24 (EAB1 PCM) | Float (internal mix) |
|---|---|---|---|
| Width | 16-bit int, 2 bytes/sample, ~96 dB | 24-bit packed, 3 bytes/sample, ~144 dB | f32, mix/DSP only |
| Bandwidth @ 48 kHz stereo | ~1.5 Mbit/s | ~2.3 Mbit/s | ~3.1 Mbit/s if on the wire |
| Mix 5 servers | Easy to clip in int16 | More integer headroom | Mix without clipping |
| Opus/FLAC | Opus wants float internally | Fat PCM; FLAC likes int | Encode from float |
| AES67 boxes | They expect L24 | Native | Unusual |
| PC speakers | DAC ~16-24 bit after volume | Extra bits often dithered at device | Same at the end |

s16 is not the EAB1 session format. Extra L24 bits are for quiet capture and gain staging, not louder PC speakers. Float is not on the EAB1 wire unless Hello later adds it.

Hello `audio`/`mic` gain a format field (e.g. `l24`). Bump `protocol` / `protocol_min`. Codec `none` body is L24.

### W4 Sequence numbers

On TypeAudio/TypeMic (and UDP datagrams). Same counter on every session regardless of tcp/udp.

After the 8-byte send time: uint32 seq, monotonic per direction per session. Receiver: gap = drop/conceal; no large reorder window on TCP. Required when `protocol` bumps with W8.

### W3 Per-session TCP / UDP

Each mixer row picks tcp or udp. Default tcp. UDP is the same EAB1 Hello/frames on datagrams, with W4 to spot holes. Mixed transports on one mixer. Not a replace of TCP.

Hello/control stay unicast. Chosen media path: **UDP media after unicast Hello**.

### W5 Multicast

Once W3 UDP exists: same datagrams and seq, WriteTo a `239.x` group. Hello/control unicast. Mixer still joins N groups and mixes locally (W1). Optional server extra send; unicast clients still work. No multicast Hello. IGMP is OS.

### W1 Mixer-client

One Hello per server. Mixer opens N sessions, maps each stem to **mixer clock** (Hello offset + send timestamps), holds until a common **play time** (latest ready stem + slack = delay target), optional **per-stem extra delay**, gain, sum to one device, optional per-stem devices. Wait is on the mixer, not on servers. No Hello delay field. Mic return stays one server (or off) until defined otherwise.

Not Snapcast multi-room (O1). Thin single-server clients do not use this target. Underrun silences that stem; do not stall the mix forever.

### W2 Settings hub (HTTP)

| Who | Owns |
|---|---|
| Each server :4680 / yaml | Capture device, codec, listen addr, mic return |
| Mixer-client :4680 | Server list (host, tcp/udp, multicast), per-stem gain/mute/delay, mix delay target, output devices, RTP/SDP |
| GUI | PUT mixer for mix, PUT that server for capture. Poll both |

No yaml gossip. Cluster blob on mixer: JSON + `generation`. `GET/PUT /api/cluster`. PUT if generation matches. Optional: mixer PUTs a server’s capture on Apply for that row. mDNS (G1) finds hosts only.

### W6 RTP/RTCP egress

After per-stream gain (G3), packetize mix and/or each stream as RTP (own seq/timestamp) plus RTCP. Local devices stay. RTP is an EAB1 **client output**, not a second family. RTP timestamp from mixer play time, PT for L24. RTCP sender reports. No PTP (P1). Does not change EAB1 session framing.

### W7 SDP (HTTP only)

Optional `GET /mix.sdp` and `/stem/<id>.sdp` on mixer :4680 so an RTP receiver can learn IP/port/PT/rate. YAML/GUI enough without it. No SAP. No SDP on the media socket.

### G1 mDNS

Advertise server and mixer (e.g. `_eab._tcp`) with port 4680/4600 TXT. Browse fills W2 server rows. Does not merge yaml.

### G2 Auth / crypto

None today. Later: TLS on :4680 and/or a cookie on Hello. Trusted LAN can stay open.

### G3 DSP

Mixer-client after decode, before speaker or RTP. Not a second protocol.

```
EAB1 (L24) → decode → mixer-clock / delay (W1) → float → per-stem gain → (optional EQ) → mix → limiter
                                                    ├─ local device (OS PCM)
                                                    ├─ per-stem devices
                                                    └─ RTP/RTCP L24 (W6)
```

Float mix + limiter on the mix (and optional stems). Optional biquad EQ later. No convolution in-process. Heavy FX: external desk on W6.

### O1–O3 Okay (not EAB1 product)

| Id | What | Note |
|---|---|---|
| O1 | Snapcast-style room lock (many players, one mix) | Different from W1. Independent playback + 20 ms frames. Do not put a shared play clock on every thin client |
| O2 | Named streams | One listen port today. If promoted: Hello `name` + W7 `s=` + W2 id |
| O3 | More than 2 channels | Hello already has `channels`. Virtual sink is stereo |

### P1–P4 Poor (out of scope)

| Id | What | Note |
|---|---|---|
| P1 | PTP / sample-accurate clock | Hello timestamps are delay stats, not sample lock. W1 uses Hello offset only |
| P2 | Sub-period pro xrun latency | EAB1 unit is 20 ms (FLAC 80 ms) |
| P3 | JACK graph as clock and I/O | Linux already talks Pulse/PipeWire. Not the EAB1 session |
| P4 | Full AES67 / Dante | W6+W7+W8 are a one-way RTP helper, not AES67. Bridge with a box |

## Working tree (this checkout)

The binary in this tree already sends magic **`EAB1`**, Hello **`protocol` 1** / **`protocol_min` 1**, and still uses **s16le**. That is a premature magic rename, not finished EAB1. Last release remains ABR1. Peers that send `ABR1` fail this binary’s handshake.

Until W8 ships, treat PCM as ABR1-era s16le with EAB1-shaped Hello integers.

App `--version` is not a wire check. Unknown JSON keys in Hello and TimeAck are ignored. Unknown frame types are skipped. Changing handshake layout, PCM, or timestamp/seq framing requires a protocol bump. Raising `protocol_min` drops older peers.

## Byte order

All multi-byte integers on the wire are **big-endian**. Wall times are Unix nanoseconds as `int64`.

## Session

TCP unicast (ABR1 and current tree). EAB1 may add UDP media (W3) after unicast Hello.

```
client                               server
  |                                    |
  |  handshake 13 bytes                |
  |----------------------------------->|
  |  TypeHello  JSON Hello + Time      |
  |<-----------------------------------|
  |  TypeTimeSync  JSON TimeAck        |
  |----------------------------------->|
  |  TypeAudio / TypeMic / TypeReconfig|
  |<---------------------------------->|
```

Clock offset and RTT are computed from four timestamps and are **required** before audio. The server does not add the client to the fan-out set until TimeAck is valid.

## Handshake (13 bytes)

Sent by the client as the first bytes on the connection. Not a framed message.

| Offset | Size | Field |
|---|---|---|
| 0 | 4 | Magic: ABR1 `0x41 0x42 0x52 0x31` or EAB1 `0x45 0x41 0x42 0x31` |
| 4 | 1 | Flags |
| 5 | 8 | `t0` client send time, Unix ns |

Flags:

| Bit | Name | Meaning |
|---|---|---|
| 0 | `FlagWantsAudio` | Client plays the server stream |
| 1 | `FlagSendsMic` | Client will send `TypeMic` |

The server reads exactly 13 bytes. If the magic is not this process’s family, it closes without a Hello.

## Frames

After the handshake, every message is:

```
[type: 1 byte][length: 4 bytes BE][payload: length bytes]
```

`length` is the payload size only. Maximum payload is 1 MiB. A larger frame is a protocol error and the connection is closed.

| Type | Value | Direction | Payload |
|---|---|---|---|
| `TypeHello` | 0 | server → client | JSON `Hello` **with** `time` |
| `TypeAudio` | 1 | server → client | 8-byte send time [+ seq W4] + encoded or PCM audio |
| `TypeMic` | 2 | client → server | 8-byte send time [+ seq W4] + raw PCM |
| `TypeReconfig` | 3 | server → client | JSON `Hello` **without** `time` |
| `TypeTimeSync` | 4 | client → server | JSON `TimeAck` |

## Hello

JSON object. Required on `TypeHello`. Reused on `TypeReconfig` without `time`.

ABR1 Hello (last release):

```json
{
  "audio": { "rate": 48000, "channels": 2 },
  "mic": { "rate": 48000, "channels": 1 },
  "codec": { "name": "opus", "bitrate_kbps": 96 },
  "time": {
    "client_send_ns": 0,
    "server_recv_ns": 0,
    "server_send_ns": 0
  }
}
```

Working-tree / EAB1 Hello (integers already in this checkout; `format` is W8):

```json
{
  "protocol": 1,
  "protocol_min": 1,
  "app": "0.1.116",
  "role": "server",
  "audio": { "rate": 48000, "channels": 2, "format": "l24" },
  "mic": { "rate": 48000, "channels": 1, "format": "l24" },
  "codec": { "name": "opus", "bitrate_kbps": 96 },
  "time": {
    "client_send_ns": 0,
    "server_recv_ns": 0,
    "server_send_ns": 0
  }
}
```

`format` is not in the working tree yet. Today PCM is s16le with no format field.

| Field | ABR1 | EAB1 | Notes |
|---|---|---|---|
| `protocol` | no | yes | Version of this Hello |
| `protocol_min` | no | yes | Oldest Hello this sender will accept |
| `app` | no | no (optional) | Product version |
| `role` | no | no (optional) | `server` |
| `audio` | rate, channels | + `format` (W8) | Playback PCM the client must use |
| `mic` | rate, channels | + `format` (W8) | Mic PCM if the client sends mic |
| `codec` | yes | yes | `none` \| `opus` \| `flac`. `bitrate_kbps` Opus target; 0 otherwise |
| `time` | TypeHello only | TypeHello only | `t0` echo, `t1` server recv, `t2` server send |

On `TypeHello` the EAB1 client must reject a missing `time` or a failed `Compatible` check.

On `TypeReconfig` the client switches decoder to `codec` / `audio` and does not run clock sync again.

A session is accepted (EAB1) when protocol ranges overlap:

- this side speaks `protocol` and accepts down to `protocol_min`
- accept iff `this.protocol >= peer.protocol_min` and `peer.protocol >= this.protocol_min`

## TimeAck

ABR1: `{ "client_recv_ns": 0 }` only.

Working tree / EAB1:

```json
{
  "protocol": 1,
  "protocol_min": 1,
  "app": "0.1.148",
  "client_recv_ns": 0
}
```

`client_recv_ns` is `t3`, the client wall time when Hello was fully read. The EAB1 server rejects protocol incompatibility or a zero `client_recv_ns`.

## Clock

Four timestamps, all Unix ns:

| Name | Who | When |
|---|---|---|
| `t0` | client | Handshake send (`client_send_ns`) |
| `t1` | server | Handshake recv (`server_recv_ns`) |
| `t2` | server | Hello send (`server_send_ns`) |
| `t3` | client | Hello recv (`client_recv_ns`) |

```
offset_ns = ((t1 - t0) + (t2 - t3)) / 2     // server minus client
rtt_ns    = (t3 - t0) - (t2 - t1)
```

Positive offset means the server clock is ahead. Audio and mic timestamps use this offset for one-way delay:

- downlink (server → client): `recv - send + offset`
- uplink (client → server): `recv - send - offset`

W1 mixer stem-align uses this offset plus send timestamps. That is not PTP (P1).

## Audio and mic payloads

`TypeAudio` and `TypeMic` payloads:

```
[send_unix_ns: 8 bytes BE][seq: 4 bytes BE, W4][body…]
```

`send_unix_ns` is the sender’s local clock at enqueue. ABR1 and the current tree have no seq; receivers that cannot parse an 8-byte prefix treat the whole payload as body (legacy body-only frames). New peers always prefix the timestamp.

**Audio body** (`TypeAudio`): codec from the last Hello/Reconfig.

- `none`: raw PCM, interleaved, `audio.rate` × `audio.channels` (ABR1/working tree: s16le; EAB1: L24)
- `opus`: one Opus packet for that frame
- `flac`: one FLAC frame

Frame duration is 20 ms except FLAC at 80 ms.

**Mic body** (`TypeMic`): always raw PCM at `mic.rate` × `mic.channels`. No compression. ABR1/working tree: s16le. EAB1: L24. Only sent when the handshake set `FlagSendsMic` and the server has mic return enabled.

The client follows the Hello formats. It does not pick the rate.

## Failure

The server closes without a Hello when magic is wrong, the handshake is short, Hello cannot be written, TimeAck is missing/invalid, or (EAB1) protocol ranges do not overlap.

The client disconnects and reconnects when Hello is the wrong type, JSON fails, `time` is missing (EAB1), protocol ranges do not overlap, or the stream codec cannot be built.

Slow clients drop audio frames (send queue of 64). They do not grow latency by buffering.

Garbage or oversize frames close the session.

## HTTP dashboards

Port 4680 (configurable) is **not** the stream protocol. It is a JSON API for the web UI and `earsaudiobridge-gui`. Stream identity lives on the audio port.

EAB1 control additions on this port: W2 cluster JSON, W7 SDP. Not on the media socket.
