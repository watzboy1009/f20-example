package main

// Headunit reader: a READ-ONLY look at the coding of the car's modules over ENET (HSFZ, TCP 6801 on the
// gateway), the way E-Sys / BimmerCode read it, but it never writes. The only UDS service this file can
// send is 0x22 ReadDataByIdentifier: udsLink.read refuses anything else before a byte leaves the computer.
// No diagnostic session change (0x10), no security access (0x27), no routine (0x31), no write (0x2E),
// no clearing (0x14), no reset (0x11).
//
// HSFZ framing follows iDriveDeck source/native/src/common/diag_link.c and source/tools/trio-collector/enet.go
// (MIT, see Licenses/iDriveDeck-LICENSE): 4-byte length, 2-byte control word (0x0001 data, 0x0012 alive check),
// then tester 0xF4, target module, UDS bytes. The module scan reads 22 F150 like Custom-ID6-Apps' MStrobe scan.

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	hsfzPort      = "6801"
	testerAddress = 0xF4
	didSGBD       = 0xF150 // SGBD index: answers when a module exists
	didSVK        = 0xF101 // SVK: the module's software and CAFD (coding data file) list
	didCPS        = 0x37FE // coding check stamp, written by the last coding
	codingFirst   = 0x3000 // BMW coding data blocks live in 3000..3FFF
	codingLast    = 0x3FFF
	huAddress     = 0x63
	huLast        = 0x3010 // NBT Evo: datagroups 3000..300F + signature 3010 (evocode), no need to scan further
	maxSilent     = 8      // stop a scan when this many DIDs in a row get no answer at all
)

// Modules worth naming on an F20 (FEM platform). Others are listed by address only.
var moduleNames = map[byte]string{
	0x01: "ACSM (airbag)", 0x10: "ZGW / FEM gateway", 0x12: "DME (engine)", 0x18: "EGS (gearbox)",
	0x29: "DSC", 0x30: "EPS (steering)", 0x40: "FEM_BODY (front electronics)", 0x60: "KOMBI (cluster)",
	0x63: "HU (NBT Evo head unit)", 0x78: "IHKA (climate)",
}

func moduleName(a byte) string {
	if n, ok := moduleNames[a]; ok {
		return n
	}
	return "module"
}

// The addresses the module scan tries: 0x00..0x7F covers the F-series diagnostic addresses.
func scanAddresses() []byte {
	var a []byte
	for i := 0; i <= 0x7F; i++ {
		if i != testerAddress {
			a = append(a, byte(i))
		}
	}
	return a
}

// ---------------------------------------------------------------- HSFZ link (read only)

var errNoAnswer = errors.New("no answer")

// codingTimeout is the wait for one coding DID (tests shorten it).
var codingTimeout = 1500 * time.Millisecond

type nrcError struct{ code byte }

func (e nrcError) Error() string {
	return fmt.Sprintf("negative response %02X (%s)", e.code, nrcText(e.code))
}

func nrcText(c byte) string {
	switch c {
	case 0x11:
		return "service not supported"
	case 0x12:
		return "sub-function not supported"
	case 0x13:
		return "wrong length"
	case 0x14:
		return "response too long"
	case 0x22:
		return "conditions not correct"
	case 0x31:
		return "not present"
	case 0x33:
		return "security access denied"
	case 0x7F:
		return "not in this session"
	}
	return "other"
}

type gatewayError struct{ control uint16 }

func (e gatewayError) Error() string {
	return fmt.Sprintf("gateway refused the request (HSFZ control %04X: no such module or bad address)", e.control)
}

type udsLink struct {
	conn net.Conn
	sent [][]byte // every UDS request sent, for tests and the report
}

// read sends one 22 <DID> to module ecu and returns the data after 62 <DID>.
func (l *udsLink) read(ecu byte, did uint16, limit time.Duration) ([]byte, error) {
	uds := []byte{0x22, byte(did >> 8), byte(did)}
	if err := readOnlyUDS(uds); err != nil {
		return nil, err
	}
	frame := make([]byte, 8, 8+len(uds))
	binary.BigEndian.PutUint32(frame, uint32(2+len(uds)))
	binary.BigEndian.PutUint16(frame[4:], 1)
	frame[6], frame[7] = testerAddress, ecu
	frame = append(frame, uds...)
	_ = l.conn.SetDeadline(time.Now().Add(limit))
	l.sent = append(l.sent, uds)
	if _, err := l.conn.Write(frame); err != nil {
		return nil, err
	}
	var header [6]byte
	for i := 0; i < 64; i++ {
		if _, err := io.ReadFull(l.conn, header[:]); err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				return nil, errNoAnswer
			}
			return nil, err
		}
		n := binary.BigEndian.Uint32(header[:4])
		if n > 1<<16 {
			return nil, errors.New("oversized HSFZ frame")
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(l.conn, body); err != nil {
			return nil, err
		}
		switch ctrl := binary.BigEndian.Uint16(header[4:]); {
		case ctrl == 0x12: // alive check: answer it
			if _, err := l.conn.Write([]byte{0, 0, 0, 2, 0, 0x13, 0, testerAddress}); err != nil {
				return nil, err
			}
		case ctrl >= 0x40 && ctrl <= 0x45: // gateway: unknown target, out of memory, ...
			return nil, gatewayError{ctrl}
		case ctrl == 1:
			if len(body) < 3 || body[0] != ecu || body[1] != testerAddress {
				continue
			}
			u := body[2:]
			if len(u) == 3 && u[0] == 0x7F && u[1] == 0x22 {
				if u[2] == 0x78 { // response pending
					_ = l.conn.SetDeadline(time.Now().Add(limit + 3*time.Second))
					continue
				}
				return nil, nrcError{u[2]}
			}
			if len(u) >= 3 && u[0] == 0x62 && u[1] == byte(did>>8) && u[2] == byte(did) {
				return append([]byte(nil), u[3:]...), nil
			}
		}
		// 0x0002 (the gateway's echo of our request) and anything else: keep reading
	}
	return nil, errors.New("too many frames without an answer")
}

// readOnlyUDS is the guard: only 22 + one 2-byte DID may ever be sent.
func readOnlyUDS(uds []byte) error {
	if len(uds) != 3 || uds[0] != 0x22 {
		return fmt.Errorf("refusing UDS request % X: the Headunit reader only reads (service 22)", uds)
	}
	return nil
}

// dialGateway is replaced by the simulator; it opens HSFZ to the car's gateway over the ENET adapter.
var dialGateway = func(local, gateway string) (net.Conn, error) {
	if gateway == "" {
		return nil, errors.New("no gateway IP: press Find car automatically, or type the gateway IP")
	}
	return enetDial(local, gateway, hsfzPort, 3*time.Second)
}

// ---------------------------------------------------------------- SVK (software / CAFD list)

var processClass = map[byte]string{
	0x01: "HWEL", 0x02: "HWAP", 0x03: "HWFR", 0x04: "GWTB", 0x05: "CAFD", 0x06: "BTLD", 0x07: "FLSL",
	0x08: "SWFL", 0x09: "SWFF", 0x0A: "SWPF", 0x0B: "ONPS", 0x0C: "IBAD", 0x0D: "SWFK", 0x0F: "FAFP",
	0x10: "FCFA", 0x1A: "TLRT", 0x1B: "TPRG", 0x1C: "BLUP", 0x1D: "FLUP", 0xA0: "ENTD", 0xA1: "NAVD", 0xA2: "FCFN",
}

type svkEntry struct {
	Class   string `json:"class"`
	ID      string `json:"id"`      // e.g. 0000226F
	Version string `json:"version"` // e.g. 005.014.004
	Name    string `json:"name"`    // e.g. CAFD_0000226F_005_014_004
}

// decodeSVK reads the SVK: [version][progDepChecked][count u16][fingerprint, variable length][count x 8-byte entries].
// Because the fingerprint length varies, the entries are the last 8*count bytes (as evocode's decode_svk, Apache-2.0,
// proven on real NBT EVO units). Each entry: class, 4-byte id, main, sub, patch. nil when the bytes do not fit.
func decodeSVK(b []byte) []svkEntry {
	if len(b) < 4 {
		return nil
	}
	count := int(binary.BigEndian.Uint16(b[2:4]))
	if count == 0 || count > 64 || 4+count*8 > len(b) {
		return nil
	}
	var out []svkEntry
	for i, first := 0, len(b)-count*8; i < count; i++ {
		e := b[first+i*8 : first+i*8+8]
		cls, ok := processClass[e[0]]
		if !ok {
			cls = fmt.Sprintf("C%02X", e[0])
		}
		id := fmt.Sprintf("%08X", binary.BigEndian.Uint32(e[1:5]))
		ver := fmt.Sprintf("%03d.%03d.%03d", e[5], e[6], e[7])
		out = append(out, svkEntry{Class: cls, ID: id, Version: ver,
			Name: fmt.Sprintf("%s_%s_%s", cls, id, strings.ReplaceAll(ver, ".", "_"))})
	}
	return out
}

func cafdNames(svk []svkEntry) []string {
	var out []string
	for _, e := range svk {
		if e.Class == "CAFD" {
			out = append(out, e.Name)
		}
	}
	return out
}

// ---------------------------------------------------------------- operations

type moduleInfo struct {
	Address string     `json:"address"` // "63"
	Name    string     `json:"name"`
	SGBD    string     `json:"sgbd"` // F150 as hex
	SVK     []svkEntry `json:"svk,omitempty"`
	CAFD    []string   `json:"cafd,omitempty"`
	Note    string     `json:"note,omitempty"`
}

// Head unit datagroup names, as BimmerCode's expert mode shows them for HU_NBT (Tobi's car, 2026-12-15).
var huBlockNames = map[int]string{
	0x3000: "HMI", 0x3001: "EXBOX", 0x3002: "AUDIO_TUNER_TRAFFIC", 0x3003: "TELEFON_TELEMATIK_ONLINE",
	0x3004: "SYSTEM_EINSTELLUNGEN", 0x3005: "APIX_CID", 0x3010: "coding signature (not a setting)",
}

type codingBlock struct {
	DID  string `json:"did"` // "3000"
	Name string `json:"name,omitempty"`
	Size int    `json:"size"` // bytes
	Hex  string `json:"hex"`
}

type codingReport struct {
	Modules     []moduleInfo   `json:"modules,omitempty"` // coding-modules
	Module      *moduleInfo    `json:"module,omitempty"`  // coding-read
	CPS         string         `json:"cps,omitempty"`     // 37FE
	SVKRaw      string         `json:"svk_raw,omitempty"` // F101 as hex
	Blocks      []codingBlock  `json:"blocks,omitempty"`  // coding DIDs that answered
	Refused     map[string]int `json:"refused,omitempty"` // NRC -> how many DIDs
	Scanned     int            `json:"scanned"`
	Stopped     string         `json:"stopped,omitempty"` // why a scan ended early
	Requests    int            `json:"requests"`          // UDS requests sent (all 22)
	Params      []paramValue   `json:"params,omitempty"`  // named values, when a catalog fits this CAFD
	CatalogNote string         `json:"catalog_note,omitempty"`
	Changes     []string       `json:"changes,omitempty"` // bytes that differ from the previous read of this module
	Previous    string         `json:"previous,omitempty"`
	Saved       string         `json:"saved"`
	Message     string         `json:"message"`
}

func hexOf(b []byte) string { return strings.ToUpper(fmt.Sprintf("% x", b)) }

// listModules reads 22 F150 from every address; those that answer get their SVK read too.
func listModules(l *udsLink, addrs []byte, tag string) (codingReport, error) {
	var r codingReport
	var log bytes.Buffer
	silent := 0
	for _, a := range addrs {
		v, err := l.read(a, didSGBD, 700*time.Millisecond)
		var nrc nrcError
		switch {
		case err == nil:
		case errors.As(err, &nrc): // the module is there but refuses F150
			v = nil
		case errors.Is(err, errNoAnswer):
			silent++
			continue
		default:
			var g gatewayError
			if errors.As(err, &g) {
				continue
			}
			return r, errors.New("the gateway connection broke: " + err.Error())
		}
		m := moduleInfo{Address: fmt.Sprintf("%02X", a), Name: moduleName(a), SGBD: hexOf(v)}
		if svk, err := l.read(a, didSVK, 3*time.Second); err == nil {
			m.SVK = decodeSVK(svk)
			m.CAFD = cafdNames(m.SVK)
			if m.SVK == nil {
				m.Note = "SVK not decoded: " + hexOf(svk)
			}
		} else {
			m.Note = "SVK: " + err.Error()
		}
		r.Modules = append(r.Modules, m)
	}
	r.Requests = len(l.sent)
	if len(r.Modules) == 0 {
		return r, fmt.Errorf("no module answered (%d addresses without answer): check the ENET cable, ignition and gateway IP", silent)
	}
	fmt.Fprintf(&log, "F20 Tools Headunit reader: module list (read only), %s\n\n", now().Format("2006-01-02 15:04:05"))
	for _, m := range r.Modules {
		fmt.Fprintf(&log, "%s  %-30s F150 %s\n", m.Address, m.Name, m.SGBD)
		for _, e := range m.SVK {
			fmt.Fprintf(&log, "      %s\n", e.Name)
		}
		if m.Note != "" {
			fmt.Fprintf(&log, "      %s\n", m.Note)
		}
	}
	fmt.Fprintf(&log, "\n%d UDS requests sent, every one 22 (ReadDataByIdentifier). Nothing on the car was changed.\n", r.Requests)
	saved, err := saveReport("headunit-reader-modules", tag, log.Bytes())
	if err != nil {
		return r, err
	}
	r.Saved = saved
	r.Message = fmt.Sprintf("%d modules answered. Nothing on the car was changed.", len(r.Modules))
	return r, nil
}

// readCoding reads one module's SVK, coding stamp and every coding block 3000..3FFF.
func readCoding(l *udsLink, ecu byte, tag string) (codingReport, error) {
	r := codingReport{Refused: map[string]int{}}
	m := moduleInfo{Address: fmt.Sprintf("%02X", ecu), Name: moduleName(ecu)}
	svk, err := l.read(ecu, didSVK, 3*time.Second)
	if err != nil {
		var nrc nrcError
		if !errors.As(err, &nrc) {
			return r, fmt.Errorf("module %02X did not answer: %v", ecu, err)
		}
		m.Note = "SVK: " + err.Error()
	} else {
		r.SVKRaw = hexOf(svk)
		m.SVK = decodeSVK(svk)
		m.CAFD = cafdNames(m.SVK)
	}
	if v, err := l.read(ecu, didCPS, 2*time.Second); err == nil {
		r.CPS = hexOf(v)
	} else {
		r.CPS = "(" + err.Error() + ")"
	}
	silent := 0
	last := codingLast
	if ecu == huAddress {
		last = huLast
	}
	for did := codingFirst; did <= last; did++ {
		if did == didCPS {
			continue
		}
		v, err := l.read(ecu, uint16(did), codingTimeout)
		r.Scanned++
		var nrc nrcError
		switch {
		case err == nil:
			silent = 0
			blk := codingBlock{DID: fmt.Sprintf("%04X", did), Size: len(v), Hex: hexOf(v)}
			if ecu == huAddress {
				blk.Name = huBlockNames[did]
			}
			r.Blocks = append(r.Blocks, blk)
		case errors.As(err, &nrc):
			silent = 0
			r.Refused[fmt.Sprintf("%02X %s", nrc.code, nrcText(nrc.code))]++
		case errors.Is(err, errNoAnswer):
			silent++
			if silent >= maxSilent {
				r.Stopped = fmt.Sprintf("stopped at %04X: %d DIDs in a row without any answer", did, silent)
			}
		default:
			r.Stopped = fmt.Sprintf("stopped at %04X: %v", did, err)
		}
		if r.Stopped != "" {
			break
		}
	}
	r.Module = &m
	r.Requests = len(l.sent)
	r.Params, r.CatalogNote = applyCatalogs(m.SVK, r.Blocks)
	r.Previous, r.Changes = compareWithPrevious(m.Address, tag, r.Blocks)
	var b bytes.Buffer
	fmt.Fprintf(&b, "F20 Tools Headunit reader (read only), %s\n\n", now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&b, "Module %s %s\nCAFD: %s\nSVK (F101): %s\n", m.Address, m.Name, list(m.CAFD), r.SVKRaw)
	for _, e := range m.SVK {
		fmt.Fprintf(&b, "  %s\n", e.Name)
	}
	if m.Note != "" {
		fmt.Fprintf(&b, "  %s\n", m.Note)
	}
	fmt.Fprintf(&b, "Coding stamp (37FE): %s\n\n", r.CPS)
	fmt.Fprintf(&b, "Named settings: %s\n", r.CatalogNote)
	for _, p := range r.Params {
		fmt.Fprintf(&b, "  %-45s %-10s %s\n", p.Name, p.Value, p.Coord)
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "Coding blocks %04X-%04X: %d read, %d DIDs tried\n", codingFirst, last, len(r.Blocks), r.Scanned)
	var keys []string
	for k := range r.Refused {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "  refused %s: %d\n", k, r.Refused[k])
	}
	if r.Stopped != "" {
		fmt.Fprintf(&b, "  %s\n", r.Stopped)
	}
	b.WriteString("\n")
	if r.Previous != "" {
		fmt.Fprintf(&b, "Changes since %s: %d\n", filepath.Base(r.Previous), len(r.Changes))
		for _, c := range r.Changes {
			fmt.Fprintf(&b, "  %s\n", c)
		}
		b.WriteString("\n")
	}
	for _, c := range r.Blocks {
		fmt.Fprintf(&b, "%s %s (%d bytes)\n", c.DID, c.Name, c.Size)
		h := strings.Fields(c.Hex)
		for i := 0; i < len(h); i += 16 {
			fmt.Fprintf(&b, "  %04X: %s\n", i, strings.Join(h[i:min(i+16, len(h))], " "))
		}
	}
	fmt.Fprintf(&b, "\n%d UDS requests sent, every one 22 (ReadDataByIdentifier). Nothing on the car was changed.\n", r.Requests)
	saved, err := saveReport("headunit-reader-"+m.Address, tag, b.Bytes())
	if err != nil {
		return r, err
	}
	r.Saved = saved
	if js, err := json.Marshal(r.Blocks); err == nil { // kept for the next read's comparison
		_ = os.WriteFile(strings.TrimSuffix(saved, ".txt")+".json", js, 0644)
	}
	r.Message = fmt.Sprintf("Module %s: %d coding blocks read. Nothing on the car was changed.", m.Address, len(r.Blocks))
	if len(r.Blocks) == 0 {
		r.Message = fmt.Sprintf("Module %s answered, but returned no coding block in %04X-%04X (it may only show coding in another session, which this reader does not open). Nothing on the car was changed.", m.Address, codingFirst, last)
	}
	return r, nil
}

func saveReport(kind, tag string, data []byte) (string, error) {
	if tag != "" { // the simulator
		data = append([]byte("SIMULATED CAR: made-up modules and coding, nothing was read from a real car.\n"), data...)
	}
	base := filepath.Join(downloadsDir(), "F20Tools-"+kind+"-"+tag+now().Format("20060102-150405"))
	p := base + ".txt"
	for i := 2; fileExists(p); i++ { // two reads in the same second must not overwrite each other
		p = fmt.Sprintf("%s-%d.txt", base, i)
	}
	if err := os.WriteFile(p, data, 0644); err != nil {
		return "", errors.New("could not save the report: " + err.Error())
	}
	return p, nil
}

// runCoding opens the gateway and does one coding operation. ecu < 0 means the module list.
func runCoding(local, gateway string, ecu int, tag string) answer {
	if ecu < -1 || ecu > 0x7F {
		return answer{Error: "pick a module address between 00 and 7F"}
	}
	conn, err := dialGateway(local, gateway)
	if err != nil {
		return answer{Error: "could not reach the gateway on port 6801: " + err.Error()}
	}
	defer conn.Close()
	l := &udsLink{conn: conn}
	var r codingReport
	if ecu < 0 {
		r, err = listModules(l, scanAddresses(), tag)
	} else {
		r, err = readCoding(l, byte(ecu), tag)
	}
	if err != nil {
		return answer{Error: err.Error()}
	}
	return answer{Coding: &r}
}

// compareWithPrevious finds the newest earlier read of the same module (F20Tools-headunit-reader-<addr>-<tag><time>.json in
// Downloads) and lists every byte that changed, so a setting changed in BimmerCode or E-Sys between two reads
// shows exactly which datagroup, byte and bits hold it.
func compareWithPrevious(addr, tag string, blocks []codingBlock) (string, []string) {
	files, _ := filepath.Glob(filepath.Join(downloadsDir(), "F20Tools-headunit-reader-"+addr+"-"+tag+"[0-9]*.json"))
	if len(files) == 0 {
		return "", nil
	}
	// newest first by time in the name (yyyymmdd-hhmmss), then by the -2, -3 ... suffix of reads in the same second
	key := func(f string) (string, int) {
		name := strings.TrimSuffix(filepath.Base(f), ".json")
		n := 1
		if i := strings.LastIndex(name, "-"); i > 0 && len(name)-i < 5 {
			if v, err := strconv.Atoi(name[i+1:]); err == nil && len(name[i+1:]) < 4 {
				n, name = v, name[:i]
			}
		}
		return name, n
	}
	sort.Slice(files, func(i, j int) bool {
		a, an := key(files[i])
		b, bn := key(files[j])
		if a != b {
			return a < b
		}
		return an < bn
	})
	prev := files[len(files)-1]
	data, err := os.ReadFile(prev)
	var old []codingBlock
	if err != nil || json.Unmarshal(data, &old) != nil {
		return "", nil
	}
	was := map[string]codingBlock{}
	for _, b := range old {
		was[b.DID] = b
	}
	var out []string
	seen := map[string]bool{}
	for _, b := range blocks {
		seen[b.DID] = true
		o, ok := was[b.DID]
		if !ok {
			out = append(out, b.DID+": new block")
			continue
		}
		ob, nb := strings.Fields(o.Hex), strings.Fields(b.Hex)
		for i := 0; i < len(ob) || i < len(nb); i++ {
			switch {
			case i >= len(ob):
				out = append(out, fmt.Sprintf("%s byte %d (0x%02X): added %s", b.DID, i, i, nb[i]))
			case i >= len(nb):
				out = append(out, fmt.Sprintf("%s byte %d (0x%02X): removed (was %s)", b.DID, i, i, ob[i]))
			case ob[i] != nb[i]:
				x, _ := strconv.ParseUint(ob[i], 16, 8)
				y, _ := strconv.ParseUint(nb[i], 16, 8)
				out = append(out, fmt.Sprintf("%s byte %d (0x%02X): %s -> %s (bits changed %02X)", b.DID, i, i, ob[i], nb[i], x^y))
			}
		}
	}
	for _, o := range old {
		if !seen[o.DID] {
			out = append(out, o.DID+": block no longer answers")
		}
	}
	return prev, out
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
