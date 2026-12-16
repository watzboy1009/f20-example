package main

// simGateway is a pretend ENET gateway for tests and "--simulate": it speaks HSFZ over an in-memory pipe,
// so the Headunit reader runs its real framing code. Modules, SVKs and coding bytes below are MADE UP.

import (
	"encoding/binary"
	"io"
	"net"
	"sync"
)

type simModule struct {
	dids    map[uint16][]byte
	refuse  map[uint16]byte // DID -> NRC
	silent  bool            // takes requests but never answers
	pending int             // send this many 7F 22 78 before each answer
	quietAt uint16          // when set, DIDs from here to EFFF get no answer (a module that stops talking)
}

type simGateway struct {
	mu        sync.Mutex
	modules   map[byte]*simModule
	requests  [][]byte // every UDS request received
	alive     bool     // send an alive check before the first answer
	demoFlip  bool     // --simulate: each read of HU 3000 after the first flips one bit, as if the owner changed a setting
	reads3000 int
	refuse    map[byte]bool // addresses the gateway itself rejects with control 0x41
}

func (g *simGateway) dial(_, _ string) (net.Conn, error) {
	a, b := net.Pipe()
	go g.serve(b)
	return a, nil
}

func frame(ctrl uint16, body []byte) []byte {
	f := make([]byte, 6, 6+len(body))
	binary.BigEndian.PutUint32(f, uint32(len(body)))
	binary.BigEndian.PutUint16(f[4:], ctrl)
	return append(f, body...)
}

func (g *simGateway) serve(c net.Conn) {
	defer c.Close()
	w := make(chan []byte, 256) // a separate writer, so an alive-check answer never blocks the pipe
	defer close(w)
	go func() {
		for f := range w {
			if _, err := c.Write(f); err != nil {
				for range w {
				}
				return
			}
		}
	}()
	var h [6]byte
	for {
		if _, err := io.ReadFull(c, h[:]); err != nil {
			return
		}
		body := make([]byte, binary.BigEndian.Uint32(h[:4]))
		if _, err := io.ReadFull(c, body); err != nil {
			return
		}
		if binary.BigEndian.Uint16(h[4:]) != 1 || len(body) < 3 {
			continue // e.g. our alive-check answer
		}
		ecu, uds := body[1], append([]byte(nil), body[2:]...)
		g.mu.Lock()
		g.requests = append(g.requests, uds)
		m := g.modules[ecu]
		alive := g.alive
		g.alive = false
		rejected := g.refuse[ecu]
		g.mu.Unlock()
		out := [][]byte{frame(2, body)} // the gateway echoes the request
		if alive {
			out = append(out, frame(0x12, nil))
		}
		reply := func(u ...byte) { out = append(out, frame(1, append([]byte{ecu, 0xF4}, u...))) }
		switch {
		case rejected:
			out = append(out, frame(0x41, body[:2]))
		case m == nil: // no such module: real gateways answer with an HSFZ error
			out = append(out, frame(0x41, body[:2]))
		case m.silent, m.quietAt != 0 && len(uds) == 3 && binary.BigEndian.Uint16(uds[1:]) >= m.quietAt && uds[1] < 0xF0:
		case uds[0] != 0x22 || len(uds) != 3:
			reply(0x7F, uds[0], 0x11)
		default:
			did := binary.BigEndian.Uint16(uds[1:])
			for i := 0; i < m.pending; i++ {
				reply(0x7F, 0x22, 0x78)
			}
			if code, ok := m.refuse[did]; ok {
				reply(0x7F, 0x22, code)
			} else if v, ok := m.dids[did]; ok {
				if ecu == huAddress && did == 0x3000 {
					g.mu.Lock()
					if g.demoFlip && g.reads3000 > 0 && len(v) > 20 {
						v[20] ^= 0x04
					}
					g.reads3000++
					g.mu.Unlock()
				}
				reply(append([]byte{0x62, uds[1], uds[2]}, v...)...)
			} else {
				reply(0x7F, 0x22, 0x31)
			}
		}
		for _, f := range out {
			w <- f
		}
	}
}

// svkBytes builds an SVK like the head units send: version, flag, count, 3-byte date, then 8-byte entries.
func svkBytes(entries ...[]byte) []byte {
	b := []byte{0x01, 0x01, 0x00, byte(len(entries)), 0x19, 0x09, 0x12}
	for _, e := range entries {
		b = append(b, e...)
	}
	return b
}

// demoHUCoding is a made-up NBT Evo coding image: datagroup 3000 (120 bytes), 3001, 3003, 3004, 3005 and the
// signature datagroup 3010. Bits match evocode's starter catalog positions so the simulator shows named settings.
func demoHUCoding() map[uint16][]byte {
	dg := make([]byte, 120)
	dg[0], dg[2], dg[8], dg[9] = 0x01, 0x02, 0x0A, 0x14
	dg[107] = 0x80 // A4A on
	dg[108] = 0x00 // A4A remote apps off
	dg[110] = 0x80 // A4A app SWT on
	dg[39] = 0x80  // CarPlay full-screen on
	sig := make([]byte, 68)
	sig[3] = 16
	for i := 4; i < len(sig); i++ {
		sig[i] = byte(i * 37)
	}
	return map[uint16][]byte{0x3000: dg, 0x3001: {0x00, 0x00, 0x00, 0x01}, 0x3002: {0x10, 0x00, 0x03}, 0x3003: {0xFF, 0x00, 0x10, 0x20, 0x00, 0x00},
		0x3004: {0x04, 0x00}, 0x3005: {0x02}, 0x3010: sig, 0x3100: {0x01}}
}

func newDemoGateway() *simGateway {
	huDIDs := demoHUCoding()
	huDIDs[didSGBD] = []byte{0x00, 0x00, 0x63}
	// SVK: version, flag, count, a 5-byte fingerprint, then the entries (the fingerprint length varies on real units)
	huDIDs[didSVK] = append([]byte{0x01, 0x01, 0x00, 0x04, 0x19, 0x09, 0x12, 0xAB, 0xCD},
		0x01, 0x00, 0x00, 0x1D, 0x2A, 0x01, 0x00, 0x00, 0x06, 0x00, 0x00, 0x1F, 0xFD, 0x07, 0x02, 0x01,
		0x08, 0x00, 0x00, 0x1D, 0x2C, 0x07, 0x02, 0x01, 0x05, 0x00, 0x00, 0x1E, 0xF6, 0x06, 0x1F, 0x0E)
	huDIDs[didCPS] = []byte{0x00, 0x00, 0x00, 0x00, 0x12, 0x34}
	hu := &simModule{dids: huDIDs, refuse: map[uint16]byte{0x3007: 0x33}}
	fem := &simModule{dids: map[uint16][]byte{
		didSGBD: {0x0F, 0x16, 0xB0},
		didSVK:  svkBytes([]byte{0x01, 0x00, 0x00, 0x0E, 0x11, 0x01, 0x00, 0x00}, []byte{0x05, 0x00, 0x00, 0x0F, 0x3C, 0x00, 0x1A, 0x02}),
		0x3000:  {0x00, 0x11, 0x22, 0x33}, 0x3010: {0x40, 0x00},
	}}
	return &simGateway{modules: map[byte]*simModule{
		0x63: hu, 0x40: fem,
		0x10: {dids: map[uint16][]byte{didSGBD: {0x00, 0x00, 0x10}}},
		0x12: {dids: map[uint16][]byte{didSGBD: {0x00, 0x08, 0x0A}}, refuse: map[uint16]byte{didSVK: 0x22}},
		0x60: {dids: map[uint16][]byte{didSGBD: {0x00, 0x00, 0x60}}},
	}, refuse: map[byte]bool{0x7E: true}}
}
