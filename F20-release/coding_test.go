package main

import (
	"bytes"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func demoLink(t *testing.T, g *simGateway) *udsLink {
	c, _ := g.dial("", "")
	t.Cleanup(func() { c.Close() })
	return &udsLink{conn: c}
}

// Every request that reached the (simulated) car is 22 + a 2-byte DID: nothing else can be sent.
func onlyReads(t *testing.T, g *simGateway) {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.requests) == 0 {
		t.Fatal("no request reached the gateway")
	}
	for _, u := range g.requests {
		if len(u) != 3 || u[0] != 0x22 {
			t.Fatalf("a non-read request reached the car: % X", u)
		}
	}
}

func TestCodingGuardRefusesEverythingButReads(t *testing.T) {
	for _, u := range [][]byte{{0x2E, 0x30, 0x00, 0x01}, {0x10, 0x03}, {0x31, 0x01, 0x0F, 0x0C}, {0x14, 0xFF, 0xFF, 0xFF},
		{0x11, 0x01}, {0x27, 0x01}, {0x22, 0x30}, {0x22, 0x30, 0x00, 0x30, 0x01}, {0x2F, 0x45, 0x01, 0x03}, {}} {
		if err := readOnlyUDS(u); err == nil {
			t.Errorf("% X must be refused", u)
		}
	}
	if err := readOnlyUDS([]byte{0x22, 0x30, 0x00}); err != nil {
		t.Error(err)
	}
}

func TestCodingReadHeadUnit(t *testing.T) {
	dir := t.TempDir()
	downloadsDir = func() string { return dir }
	g := newDemoGateway()
	g.alive = true // the gateway asks "are you there" first
	g.modules[0x63].pending = 1
	r, err := readCoding(demoLink(t, g), 0x63, "")
	if err != nil {
		t.Fatal(err)
	}
	onlyReads(t, g)
	if r.Module.Name != "HU (NBT Evo head unit)" || strings.Join(r.Module.CAFD, ",") != "CAFD_00001EF6_006_031_014" {
		t.Errorf("module %+v", r.Module)
	}
	if len(r.Module.SVK) != 4 || r.Module.SVK[1].Name != "BTLD_00001FFD_007_002_001" {
		t.Errorf("svk %+v", r.Module.SVK)
	}
	var dids []string
	for _, b := range r.Blocks {
		dids = append(dids, b.DID)
	}
	if strings.Join(dids, ",") != "3000,3001,3002,3003,3004,3005,3010" || r.Blocks[1].Hex != "00 00 00 01" {
		t.Errorf("blocks %+v", r.Blocks)
	}
	if r.CPS != "00 00 00 00 12 34" || r.Refused["33 security access denied"] != 1 || r.Stopped != "" {
		t.Errorf("cps %q refused %v stopped %q", r.CPS, r.Refused, r.Stopped)
	}
	if r.Scanned != 0x11 || r.Requests != 2+r.Scanned { // HU: 3000..3010 only
		t.Errorf("scanned %d requests %d", r.Scanned, r.Requests)
	}
	if r.Blocks[0].Name != "HMI" || r.Blocks[4].Name != "SYSTEM_EINSTELLUNGEN" || r.Blocks[6].Name != "coding signature (not a setting)" {
		t.Errorf("block names %+v", r.Blocks)
	}
	named := map[string]string{}
	for _, p := range r.Params {
		named[p.Name] = p.Value
	}
	if len(r.Params) != 5 || named["A4A (Android Auto / Apps)"] != "enabled" || named["A4A remote apps"] != "disabled" ||
		named["CarPlay enable (SWT coding gate)"] != "enabled" || !strings.Contains(r.CatalogNote, "5 settings named from built-in") {
		t.Errorf("params %+v note %q", r.Params, r.CatalogNote)
	}
	if strings.Contains(r.CatalogNote, "may differ") {
		t.Errorf("exact version must not warn: %q", r.CatalogNote)
	}
	rep, err := os.ReadFile(r.Saved)
	if err != nil || !bytes.Contains(rep, []byte("3003 TELEFON_TELEMATIK_ONLINE (6 bytes)\n  0000: FF 00 10 20 00 00")) ||
		!bytes.Contains(rep, []byte("Nothing on the car was changed")) || !bytes.Contains(rep, []byte("CarPlay full-screen")) {
		t.Errorf("report: %s", rep)
	}
}

func TestCodingModuleList(t *testing.T) {
	downloadsDir = func() string { return t.TempDir() }
	g := newDemoGateway()
	r, err := listModules(demoLink(t, g), scanAddresses(), "")
	if err != nil {
		t.Fatal(err)
	}
	onlyReads(t, g)
	var got []string
	for _, m := range r.Modules {
		got = append(got, m.Address)
	}
	if strings.Join(got, ",") != "10,12,40,60,63" {
		t.Fatalf("modules %v", got)
	}
	if r.Modules[2].SGBD != "0F 16 B0" || strings.Join(r.Modules[2].CAFD, ",") != "CAFD_00000F3C_000_026_002" {
		t.Errorf("FEM %+v", r.Modules[2])
	}
	if !strings.Contains(r.Modules[1].Note, "22 (conditions not correct)") {
		t.Errorf("DME refusing SVK: %q", r.Modules[1].Note)
	}
	if !strings.Contains(r.Modules[0].Note, "31") { // ZGW has no SVK in the demo
		t.Errorf("ZGW note %q", r.Modules[0].Note)
	}
}

func TestCodingSilentModuleStopsScan(t *testing.T) {
	downloadsDir = func() string { return t.TempDir() }
	codingTimeout = 50 * time.Millisecond
	defer func() { codingTimeout = 1500 * time.Millisecond }()
	g := newDemoGateway()
	g.modules[0x40].quietAt = 0x3011 // reads 3000 and 3010, then stops talking
	r, err := readCoding(demoLink(t, g), 0x40, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Blocks) != 2 || !strings.HasPrefix(r.Stopped, "stopped at 3018: 8 DIDs in a row") || r.Scanned != 0x19 {
		t.Fatalf("blocks %d stopped %q scanned %d", len(r.Blocks), r.Stopped, r.Scanned)
	}
	g.modules[0x30] = &simModule{silent: true}
	if _, err := readCoding(demoLink(t, g), 0x30, ""); err == nil || !strings.Contains(err.Error(), "did not answer") {
		t.Fatalf("silent module: %v", err)
	}
}

func TestCodingNoModules(t *testing.T) {
	downloadsDir = func() string { return t.TempDir() }
	g := &simGateway{modules: map[byte]*simModule{}}
	if _, err := listModules(demoLink(t, g), []byte{0x10, 0x63}, ""); err == nil || !strings.Contains(err.Error(), "no module answered") {
		t.Fatalf("%v", err)
	}
}

func TestCodingGatewayRejectsAddress(t *testing.T) {
	g := newDemoGateway()
	_, err := demoLink(t, g).read(0x7E, didSGBD, time.Second)
	var ge gatewayError
	if !errors.As(err, &ge) || ge.control != 0x41 {
		t.Fatalf("%v", err)
	}
}

func TestCodingIgnoresOtherModulesAndOversize(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	go func() {
		defer b.Close()
		buf := make([]byte, 11)
		_, _ = b.Read(buf)
		_, _ = b.Write(frame(1, []byte{0x12, 0xF4, 0x62, 0x30, 0x00, 0xAA}))       // another module: ignored
		_, _ = b.Write(frame(1, []byte{0x63, 0xF4, 0x62, 0x30, 0x01, 0xBB}))       // another DID: ignored
		_, _ = b.Write(frame(1, []byte{0x63, 0xF4, 0x62, 0x30, 0x00, 0x01, 0x02})) // ours
		_, _ = b.Read(buf)
		_, _ = b.Write([]byte{0, 1, 0, 1, 0, 1}) // 65537-byte frame
	}()
	l := &udsLink{conn: a}
	v, err := l.read(0x63, 0x3000, time.Second)
	if err != nil || !bytes.Equal(v, []byte{1, 2}) {
		t.Fatalf("%v % X", err, v)
	}
	if _, err := l.read(0x63, 0x3001, time.Second); err == nil || !strings.Contains(err.Error(), "oversized") {
		t.Fatalf("oversize: %v", err)
	}
}

func TestDecodeSVK(t *testing.T) {
	if decodeSVK(nil) != nil || decodeSVK([]byte{1, 1, 0, 0}) != nil {
		t.Error("empty SVK must not decode")
	}
	if e := decodeSVK([]byte{1, 1, 0, 1, 0x99, 0, 0, 0, 1, 1, 1, 1}); len(e) != 1 || e[0].Class != "C99" {
		t.Errorf("unknown process class is shown by number: %+v", e)
	}
	if e := decodeSVK([]byte{1, 1, 0, 1, 9, 9, 9, 0x05, 0, 0, 0x22, 0x6F, 5, 14, 4}); len(e) != 1 || e[0].ID != "0000226F" || e[0].Version != "005.014.004" {
		t.Errorf("fingerprint before the entries: %+v", e)
	}
	if decodeSVK([]byte{1, 1, 0, 5, 0x05, 0, 0, 0, 1, 1, 1, 1}) != nil {
		t.Error("count larger than the data must not decode")
	}
	e := decodeSVK([]byte{1, 1, 0, 1, 0x05, 0x00, 0x00, 0x22, 0x6F, 5, 14, 4})
	if len(e) != 1 || e[0].Name != "CAFD_0000226F_005_014_004" {
		t.Errorf("%+v", e)
	}
}

func TestCodingThroughInstaller(t *testing.T) {
	sim = newSimCar()
	old := dialGateway
	g := newDemoGateway()
	dialGateway = g.dial
	defer func() { sim = nil; dialGateway = old }()
	downloadsDir = func() string { return t.TempDir() }
	// no SSH fingerprint needed: the Headunit reader does not use SSH
	a := handle(request{Operation: "coding-modules", Gateway: "169.254.21.3"})
	if a.Error != "" || a.Coding == nil || len(a.Coding.Modules) != 5 || !strings.Contains(a.Coding.Message, "SIMULATED") {
		t.Fatalf("%+v", a)
	}
	a = handle(request{Operation: "coding-read", Gateway: "169.254.21.3", Module: 0x40})
	if a.Error != "" || a.Coding == nil || len(a.Coding.Blocks) != 2 || !strings.Contains(a.Coding.Message, "Module 40: 2 coding blocks") {
		t.Fatalf("%+v", a)
	}
	for _, m := range []int{-2, 0x80, 0xF4, 999} {
		if a := handle(request{Operation: "coding-read", Gateway: "x", Module: m}); a.Error == "" {
			t.Errorf("module %d must be refused", m)
		}
	}
	onlyReads(t, g)
}

func TestCodingNeedsGateway(t *testing.T) {
	if a := runCoding("", "", -1, ""); !strings.Contains(a.Error, "no gateway IP") {
		t.Fatalf("%+v", a)
	}
	if a := runCoding("", "8.8.8.8", -1, ""); !strings.Contains(a.Error, "private IPv4") {
		t.Fatalf("public address must be refused: %+v", a)
	}
}

func TestCatalogOtherCAFDAndUserCatalog(t *testing.T) {
	dir := t.TempDir()
	catalogDir = func() string { return dir }
	defer func() { catalogDir = func() string { return filepath.Join(downloadsDir(), "F20Tools-catalogs") } }()
	blocks := []codingBlock{{DID: "3000", Hex: "00 A5"}}
	svk := []svkEntry{{Class: "CAFD", ID: "0000226F", Version: "005.014.004", Name: "CAFD_0000226F_005_014_004"}}
	if p, note := applyCatalogs(svk, blocks); p != nil || !strings.Contains(note, "no catalog for CAFD_0000226F_005_014_004") {
		t.Fatalf("%v %q", p, note)
	}
	// a user catalog for an older version of the same CAFD: used, with a warning
	_ = os.WriteFile(filepath.Join(dir, "cafd_0000226f.json"), []byte(`{"cafd":"0000226f","version":"005.010.000","parameters":[
	 {"name":"Volume popup","datagroup":"0x3000","byte":1,"mask":"0x0C","shift":2,"default":0,"values":{"1":"active","0":"not active"}},
	 {"name":"Beyond the data","datagroup":"0x3000","byte":9,"mask":"0x01","shift":0},
	 {"name":"Bad mask","datagroup":"0x3000","byte":1,"mask":"0x100","shift":0}]}`), 0644)
	_ = os.WriteFile(filepath.Join(dir, "cafd_broken.json"), []byte(`{`), 0644)
	p, note := applyCatalogs(svk, blocks)
	if len(p) != 1 || p[0].Value != "active" || p[0].Raw != 1 || p[0].Default != "not active" || p[0].Coord != "3000 byte 1 (0x01) mask 0C" ||
		!strings.Contains(note, "made for version 005.010.000, the car has 005.014.004") {
		t.Fatalf("%+v %q", p, note)
	}
	if p, note := applyCatalogs(nil, blocks); p != nil || !strings.Contains(note, "no CAFD") {
		t.Fatalf("%v %q", p, note)
	}
}

func TestCodingComparesWithPreviousRead(t *testing.T) {
	dir := t.TempDir()
	downloadsDir = func() string { return dir }
	clock := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	now = func() time.Time { return clock }
	defer func() { now = time.Now }()
	g := newDemoGateway()
	r, err := readCoding(demoLink(t, g), 0x63, "")
	if err != nil || r.Previous != "" || r.Changes != nil {
		t.Fatalf("first read: %v %q %v", err, r.Previous, r.Changes)
	}
	// the owner changes a setting with another tool between the two reads
	g.modules[0x63].dids[0x3000][107] = 0x00
	g.modules[0x63].dids[0x3005] = []byte{0x02, 0x01}
	delete(g.modules[0x63].dids, 0x3001)
	clock = clock.Add(time.Minute)
	r, err = readCoding(demoLink(t, g), 0x63, "")
	if err != nil || !strings.HasSuffix(r.Previous, "F20Tools-headunit-reader-63-20261215-100000.json") {
		t.Fatalf("%v %q", err, r.Previous)
	}
	want := "3000 byte 107 (0x6B): 80 -> 00 (bits changed 80)|3005 byte 1 (0x01): added 01|3001: block no longer answers"
	if strings.Join(r.Changes, "|") != want {
		t.Fatalf("changes %q", r.Changes)
	}
	rep, _ := os.ReadFile(r.Saved)
	if !bytes.Contains(rep, []byte("Changes since F20Tools-headunit-reader-63-20261215-100000.json: 3")) {
		t.Errorf("report: %s", rep)
	}
	// a third read in the same second gets its own files and compares with the second
	r2, err := readCoding(demoLink(t, g), 0x63, "")
	if err != nil || !strings.HasSuffix(r2.Saved, "F20Tools-headunit-reader-63-20261215-100100-2.txt") ||
		!strings.HasSuffix(r2.Previous, "F20Tools-headunit-reader-63-20261215-100100.json") || len(r2.Changes) != 0 {
		t.Fatalf("%v saved %q previous %q changes %v", err, r2.Saved, r2.Previous, r2.Changes)
	}
	r3, err := readCoding(demoLink(t, g), 0x63, "")
	if err != nil || !strings.HasSuffix(r3.Saved, "100100-3.txt") || !strings.HasSuffix(r3.Previous, "100100-2.json") {
		t.Fatalf("%v saved %q previous %q", err, r3.Saved, r3.Previous)
	}
}
