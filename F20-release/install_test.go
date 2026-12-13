package main

// Install / uninstall against an in-memory head unit. No car, no network.
//   go test ./...

import (
	"errors"
	"path"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

var appLib, coreLib = []byte("app-framework"), []byte("core-framework")

type memCar struct {
	files      map[string][]byte
	dirs       map[string]bool
	modes      map[string]uint32
	uname      string
	screen     string
	corruptOn  string // a file name whose upload gets one byte flipped
	failMoveTo string // a Move whose target equals this fails
}

func newCar() *memCar {
	c := &memCar{files: map[string][]byte{}, dirs: map[string]bool{}, modes: map[string]uint32{},
		uname: "QNX hu-omap 6.5.0", screen: "screen 0: 1280x480"}
	for _, d := range []string{root, plugins, plugins + "/BoostDeck"} {
		c.dirs[d] = true
	}
	c.files[libDir+"libAppFramework.A.so"] = appLib
	c.files[libDir+"libCoreFramework.A.so"] = coreLib
	c.files[plugins+"/BoostDeck/BoostDeck.manifest"] = []byte("<id>115</id>")
	return c
}

func (c *memCar) Run(cmd string) (string, error) {
	switch {
	case strings.HasPrefix(cmd, "uname"):
		return c.uname, nil
	case strings.Contains(cmd, "LayerManagerControl"):
		return c.screen, nil
	case strings.Contains(cmd, "nbt_version"):
		return "NBTevo_N18032I", nil
	}
	return "", errors.New("unknown command")
}
func (c *memCar) ReadFile(p string) ([]byte, error) {
	d, ok := c.files[p]
	if !ok {
		return nil, errors.New("no such file")
	}
	return append([]byte{}, d...), nil
}
func (c *memCar) WriteFile(p string, data []byte, mode uint32) error {
	if !c.dirs[path.Dir(p)] {
		return errors.New("no folder")
	}
	d := append([]byte{}, data...)
	if path.Base(p) == c.corruptOn && len(d) > 0 {
		d[0] ^= 0xff
	}
	c.files[p], c.modes[p] = d, mode
	return nil
}
func (c *memCar) Exists(p string) bool { _, f := c.files[p]; return f || c.dirs[p] }
func (c *memCar) Mkdir(p string) error {
	if c.Exists(p) || !c.dirs[path.Dir(p)] {
		return errors.New("mkdir failed")
	}
	c.dirs[p] = true
	return nil
}
func (c *memCar) Rmdir(p string) error {
	for k := range c.files {
		if strings.HasPrefix(k, p+"/") {
			return errors.New("not empty")
		}
	}
	delete(c.dirs, p)
	return nil
}
func (c *memCar) Move(from, to string) error {
	if to == c.failMoveTo || c.Exists(to) || !c.Exists(from) {
		return errors.New("move failed")
	}
	move := func(m map[string]bool) {
		for k := range m {
			if k == from || strings.HasPrefix(k, from+"/") {
				m[to+strings.TrimPrefix(k, from)] = true
				delete(m, k)
			}
		}
	}
	move(c.dirs)
	for k, v := range c.files {
		if strings.HasPrefix(k, from+"/") {
			c.files[to+strings.TrimPrefix(k, from)] = v
			c.modes[to+strings.TrimPrefix(k, from)] = c.modes[k]
			delete(c.files, k)
		}
	}
	return nil
}
func (c *memCar) List(dir string) ([]string, error) {
	seen := map[string]bool{}
	add := func(k string) {
		if strings.HasPrefix(k, dir+"/") {
			seen[strings.SplitN(strings.TrimPrefix(k, dir+"/"), "/", 2)[0]] = true
		}
	}
	for k := range c.files {
		add(k)
	}
	for k := range c.dirs {
		add(k)
	}
	var out []string
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, nil
}
func (c *memCar) RemoveTree(p string) error {
	if !strings.HasPrefix(p, root+"/F20Tools-tx-") {
		return errors.New("refused")
	}
	for k := range c.files {
		if strings.HasPrefix(k, p+"/") {
			delete(c.files, k)
		}
	}
	for k := range c.dirs {
		if k == p || strings.HasPrefix(k, p+"/") {
			delete(c.dirs, k)
		}
	}
	return nil
}

func testPayload(t *testing.T, version string) payload {
	t.Helper()
	fsys := fstest.MapFS{
		"payload/build.json": {Data: []byte(`{"version":"` + version + `","app":"` + digest(appLib) + `","core":"` + digest(coreLib) + `"}`)},
	}
	for _, n := range required {
		fsys["payload/F20Tools/"+n] = &fstest.MapFile{Data: []byte(n + " " + version)}
	}
	p, err := loadPayload(fsys)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func noTemp(t *testing.T, c *memCar) {
	t.Helper()
	if c.Exists(lockPath) {
		t.Error("lock left behind")
	}
	for k := range c.dirs {
		if strings.Contains(k, "F20Tools-tx-") {
			t.Error("staging folder left behind:", k)
		}
	}
}

func TestHappyInstall(t *testing.T) {
	c, p := newCar(), testPayload(t, "0.1")
	r := install(c, p)
	if !r.OK || r.Backup != "" {
		t.Fatalf("install: %+v", r)
	}
	for _, f := range p.files {
		if got := string(c.files[plugins+"/F20Tools/"+f.name]); got != string(f.data) {
			t.Errorf("%s = %q", f.name, got)
		}
	}
	if c.modes[plugins+"/F20Tools/F20Tools"] != 0755 || c.modes[plugins+"/F20Tools/F20Tools.xml"] != 0644 {
		t.Error("wrong file modes")
	}
	if string(c.files[plugins+"/BoostDeck/BoostDeck.manifest"]) != "<id>115</id>" {
		t.Error("another app was touched")
	}
	noTemp(t, c)
}

func TestUpgradeKeepsBackup(t *testing.T) {
	c := newCar()
	now = func() time.Time { return time.Date(2026, 12, 13, 17, 0, 0, 0, time.UTC) }
	install(c, testPayload(t, "0.1"))
	r := install(c, testPayload(t, "0.2"))
	if !r.OK || r.Backup != backups+"/F20Tools-20261213-170000" {
		t.Fatalf("upgrade: %+v", r)
	}
	if string(c.files[r.Backup+"/F20Tools.xml"]) != "F20Tools.xml 0.1" || string(c.files[plugins+"/F20Tools/F20Tools.xml"]) != "F20Tools.xml 0.2" {
		t.Error("backup or new version wrong")
	}
	if r2 := install(c, testPayload(t, "0.3")); r2.Backup != backups+"/F20Tools-20261213-170000-2" {
		t.Errorf("second backup in the same second must not overwrite: %+v", r2)
	}
	noTemp(t, c)
}

func TestRefusals(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*memCar)
		want  string
	}{
		{"framework mismatch", func(c *memCar) { c.files[libDir+"libCoreFramework.A.so"] = []byte("other") }, "framework hashes differ"},
		{"connector taken", func(c *memCar) { c.files[plugins+"/BoostDeck/BoostDeck.manifest"] = []byte("<id>141</id>") }, "connector 141 is already used by BoostDeck"},
		{"lock exists", func(c *memCar) { c.dirs[lockPath] = true }, "did not finish"},
		{"split node", func(c *memCar) { c.uname = "QNX hu-jacinto" }, "split-node"},
		{"framework unreadable", func(c *memCar) { delete(c.files, libDir+"libAppFramework.A.so") }, "could not read the two framework"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newCar()
			tc.setup(c)
			r := install(c, testPayload(t, "0.1"))
			if r.OK || !strings.Contains(r.Message, tc.want) {
				t.Fatalf("got %+v, want refusal containing %q", r, tc.want)
			}
			if c.Exists(plugins + "/F20Tools") {
				t.Error("installed despite refusal")
			}
		})
	}
}

func TestOtherScreenIsOnlyANote(t *testing.T) {
	c := newCar()
	c.screen = "screen 0: 1440x540"
	r := check(c, testPayload(t, "0.1"))
	if !r.Ready || len(r.Notes) == 0 {
		t.Fatalf("%+v", r)
	}
}

func TestCorruptUploadChangesNothing(t *testing.T) {
	c := newCar()
	install(c, testPayload(t, "0.1"))
	c.corruptOn = "F20Tools.xml"
	r := install(c, testPayload(t, "0.2"))
	if r.OK || !strings.Contains(r.Message, "did not read back") {
		t.Fatalf("%+v", r)
	}
	if string(c.files[plugins+"/F20Tools/F20Tools.xml"]) != "F20Tools.xml 0.1" {
		t.Error("installed version changed")
	}
	noTemp(t, c)
}

func TestPublishFailureRestoresOldVersion(t *testing.T) {
	c := newCar()
	install(c, testPayload(t, "0.1"))
	fc := &failingPublish{memCar: c}
	r := install(fc, testPayload(t, "0.2"))
	if r.OK {
		t.Fatal("expected failure")
	}
	if string(c.files[plugins+"/F20Tools/F20Tools.xml"]) != "F20Tools.xml 0.1" {
		t.Error("old version not restored")
	}
	noTemp(t, c)
}

// failingPublish fails only the move of the staged folder into Plugins.
type failingPublish struct{ *memCar }

func (f *failingPublish) Move(from, to string) error {
	if strings.Contains(from, "/new-F20Tools") && to == plugins+"/F20Tools" {
		return errors.New("disk full")
	}
	return f.memCar.Move(from, to)
}

func TestUninstall(t *testing.T) {
	c := newCar()
	if r := uninstall(c); r.OK {
		t.Fatal("uninstall without install must say not installed")
	}
	install(c, testPayload(t, "0.1"))
	r := uninstall(c)
	if !r.OK || c.Exists(plugins+"/F20Tools") || !c.Exists(r.Backup+"/F20Tools") {
		t.Fatalf("%+v", r)
	}
	if !c.Exists(plugins + "/BoostDeck") {
		t.Error("another app removed")
	}
	noTemp(t, c)
}

func TestPayloadChecks(t *testing.T) {
	if _, err := loadPayload(fstest.MapFS{}); err == nil {
		t.Error("empty payload accepted")
	}
	fsys := fstest.MapFS{"payload/build.json": {Data: []byte(`{"version":"x","app":"` + digest(appLib) + `","core":"` + digest(coreLib) + `"}`)},
		"payload/F20Tools/F20Tools": {Data: []byte("x")}}
	if _, err := loadPayload(fsys); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Errorf("incomplete payload: %v", err)
	}
}

func TestSafePath(t *testing.T) {
	for _, p := range []string{"/var/opt/hmi/data/ID5/Plugins/F20Tools", root + "/F20Tools-tx-abc/new-F20Tools/F20Tools.xml"} {
		if checkPath(p) != nil {
			t.Error("rejected", p)
		}
	}
	for _, p := range []string{"/etc/passwd", root + "/Plugins/../../x", root + "/a b", root + "/x';rm -rf /'"} {
		if checkPath(p) == nil {
			t.Error("accepted", p)
		}
	}
}
