package main

// Install / uninstall against an in-memory head unit. No car, no network.
//   go test ./...

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func testPayload(t *testing.T, version string) payload {
	t.Helper()
	fsys := fstest.MapFS{
		"payload/build.json": {Data: []byte(`{"version":"` + version + `","app":"` + digest(appLib) + `","core":"` + digest(coreLib) + `"}`)},
	}
	for _, n := range required {
		fsys["payload/F20Tools/"+n] = &fstest.MapFile{Data: []byte(n + " " + version)}
	}
	for _, key := range []string{"restart", "hello", "restart+hello"} {
		for _, n := range pageFiles {
			fsys["payload/variants/"+key+"/"+n] = &fstest.MapFile{Data: []byte(n + " " + key + " " + version)}
		}
	}
	p, err := loadPayload(fsys)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

var all = []string{"restart", "hello"}

func noTemp(t *testing.T, c *simCar) {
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
	c, p := newSimCar(), testPayload(t, "0.1")
	r := install(c, p, all)
	if !r.OK || r.Backup != "" {
		t.Fatalf("install: %+v", r)
	}
	files, _, _ := p.filesFor(all)
	for _, f := range files {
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
	c := newSimCar()
	now = func() time.Time { return time.Date(2026, 12, 13, 17, 0, 0, 0, time.UTC) }
	install(c, testPayload(t, "0.1"), all)
	r := install(c, testPayload(t, "0.2"), all)
	if !r.OK || r.Backup != backups+"/F20Tools-20261213-170000" {
		t.Fatalf("upgrade: %+v", r)
	}
	if string(c.files[r.Backup+"/F20Tools.xml"]) != "F20Tools.xml restart+hello 0.1" || string(c.files[plugins+"/F20Tools/F20Tools.xml"]) != "F20Tools.xml restart+hello 0.2" {
		t.Error("backup or new version wrong")
	}
	if r2 := install(c, testPayload(t, "0.3"), all); r2.Backup != backups+"/F20Tools-20261213-170000-2" {
		t.Errorf("second backup in the same second must not overwrite: %+v", r2)
	}
	noTemp(t, c)
}

func TestRefusals(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*simCar)
		want  string
	}{
		{"framework mismatch", func(c *simCar) { c.files[libDir+"libCoreFramework.A.so"] = []byte("other") }, "framework hashes differ"},
		{"connector taken", func(c *simCar) { c.files[plugins+"/BoostDeck/BoostDeck.manifest"] = []byte("<id>141</id>") }, "connector 141 is already used by BoostDeck"},
		{"lock exists", func(c *simCar) { c.dirs[lockPath] = true }, "did not finish"},
		{"split node", func(c *simCar) { c.uname = "QNX hu-jacinto" }, "split-node"},
		{"framework unreadable", func(c *simCar) { delete(c.files, libDir+"libAppFramework.A.so") }, "could not read the two framework"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newSimCar()
			tc.setup(c)
			r := install(c, testPayload(t, "0.1"), all)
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
	c := newSimCar()
	c.screen = "screen 0: 1440x540"
	r := check(c, testPayload(t, "0.1"))
	if !r.Ready || len(r.Notes) == 0 {
		t.Fatalf("%+v", r)
	}
}

func TestCorruptUploadChangesNothing(t *testing.T) {
	c := newSimCar()
	install(c, testPayload(t, "0.1"), all)
	c.corruptOn = "F20Tools.xml"
	r := install(c, testPayload(t, "0.2"), all)
	if r.OK || !strings.Contains(r.Message, "did not read back") {
		t.Fatalf("%+v", r)
	}
	if string(c.files[plugins+"/F20Tools/F20Tools.xml"]) != "F20Tools.xml restart+hello 0.1" {
		t.Error("installed version changed")
	}
	noTemp(t, c)
}

func TestPublishFailureRestoresOldVersion(t *testing.T) {
	c := newSimCar()
	install(c, testPayload(t, "0.1"), all)
	fc := &failingPublish{simCar: c}
	r := install(fc, testPayload(t, "0.2"), all)
	if r.OK {
		t.Fatal("expected failure")
	}
	if string(c.files[plugins+"/F20Tools/F20Tools.xml"]) != "F20Tools.xml restart+hello 0.1" {
		t.Error("old version not restored")
	}
	noTemp(t, c)
}

// failingPublish fails only the move of the staged folder into Plugins.
type failingPublish struct{ *simCar }

func (f *failingPublish) Move(from, to string) error {
	if strings.Contains(from, "/new-F20Tools") && to == plugins+"/F20Tools" {
		return errors.New("disk full")
	}
	return f.simCar.Move(from, to)
}

func TestUninstall(t *testing.T) {
	c := newSimCar()
	if r := uninstall(c); r.OK {
		t.Fatal("uninstall without install must say not installed")
	}
	install(c, testPayload(t, "0.1"), all)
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

// ---------------------------------------------------------------- feature choice (v1.0.1)

func installed(c *simCar) []string {
	files, _ := c.List(plugins + "/F20Tools")
	return files
}

func TestInstallOnlyHello(t *testing.T) {
	c, p := newSimCar(), testPayload(t, "1.0.1")
	r := install(c, p, []string{"hello"})
	if !r.OK || !strings.Contains(r.Message, "installed with Hello BMW") {
		t.Fatalf("%+v", r)
	}
	if c.Exists(plugins + "/F20Tools/f20-restart-qnx") {
		t.Error("restart helper installed although Restart iDrive was not ticked")
	}
	if got := string(c.files[plugins+"/F20Tools/F20Tools.xml"]); got != "F20Tools.xml hello 1.0.1" {
		t.Errorf("page = %q", got)
	}
	if got := strings.Join(installed(c), ","); got != "F20Tools,F20Tools.manifest,F20Tools.xml,F20Tools_ALL_Images.zip,features.json" {
		t.Errorf("files = %s", got)
	}
	rep := check(c, p)
	if rep.InstalledVersion != "1.0.1" || strings.Join(rep.InstalledFeatures, ",") != "hello" {
		t.Errorf("check after install: %+v", rep)
	}
	noTemp(t, c)
}

func TestInstallOnlyRestart(t *testing.T) {
	c, p := newSimCar(), testPayload(t, "1.0.1")
	if r := install(c, p, []string{"restart"}); !r.OK {
		t.Fatalf("%+v", r)
	}
	if !c.Exists(plugins+"/F20Tools/f20-restart-qnx") || c.modes[plugins+"/F20Tools/f20-restart-qnx"] != 0755 {
		t.Error("restart helper missing or not executable")
	}
	if got := string(c.files[plugins+"/F20Tools/F20Tools.xml"]); got != "F20Tools.xml restart 1.0.1" {
		t.Errorf("page = %q", got)
	}
}

func TestOrderAndBothGiveSamePage(t *testing.T) {
	c, p := newSimCar(), testPayload(t, "1.0.1")
	if r := install(c, p, []string{"hello", "restart"}); !r.OK {
		t.Fatalf("%+v", r)
	}
	if got := string(c.files[plugins+"/F20Tools/F20Tools.xml"]); got != "F20Tools.xml restart+hello 1.0.1" {
		t.Errorf("page = %q", got)
	}
	if got := strings.Join(check(c, p).InstalledFeatures, ","); got != "restart,hello" {
		t.Errorf("features = %s", got)
	}
}

func TestUntickRemovesFeatureAndKeepsBackup(t *testing.T) {
	c, p := newSimCar(), testPayload(t, "1.0.1")
	now = func() time.Time { return time.Date(2026, 12, 14, 1, 0, 0, 0, time.UTC) }
	install(c, p, all)
	r := install(c, p, []string{"hello"})
	if !r.OK || r.Backup == "" {
		t.Fatalf("%+v", r)
	}
	if c.Exists(plugins + "/F20Tools/f20-restart-qnx") {
		t.Error("Restart iDrive still installed after unticking it")
	}
	if !c.Exists(r.Backup + "/f20-restart-qnx") {
		t.Error("backup does not hold the earlier choice")
	}
	if got := strings.Join(check(c, p).InstalledFeatures, ","); got != "hello" {
		t.Errorf("features = %s", got)
	}
	noTemp(t, c)
}

func TestBadChoicesChangeNothing(t *testing.T) {
	for _, chosen := range [][]string{nil, {}, {"effects"}, {"hello", "hello"}, {"Restart"}, {"../x"}} {
		c, p := newSimCar(), testPayload(t, "1.0.1")
		install(c, p, all)
		before := string(c.files[plugins+"/F20Tools/F20Tools.xml"])
		r := install(c, p, chosen)
		if r.OK {
			t.Errorf("%q accepted", chosen)
		}
		if string(c.files[plugins+"/F20Tools/F20Tools.xml"]) != before || !c.Exists(plugins+"/F20Tools/f20-restart-qnx") {
			t.Errorf("%q changed the car", chosen)
		}
		noTemp(t, c)
	}
}

func TestOldInstallWithoutFeatureList(t *testing.T) {
	c, p := newSimCar(), testPayload(t, "1.0.1")
	c.dirs[plugins+"/F20Tools"] = true
	c.files[plugins+"/F20Tools/F20Tools"] = []byte("old")
	r := check(c, p)
	if !r.Ready || !r.Installed || len(r.InstalledFeatures) != 0 || len(r.Notes) == 0 {
		t.Fatalf("%+v", r)
	}
}

func TestUninstallAfterPartialInstall(t *testing.T) {
	c, p := newSimCar(), testPayload(t, "1.0.1")
	install(c, p, []string{"hello"})
	r := uninstall(c)
	if !r.OK || c.Exists(plugins+"/F20Tools") || !c.Exists(r.Backup+"/features.json") {
		t.Fatalf("%+v", r)
	}
	if rep := check(c, p); rep.Installed || len(rep.InstalledFeatures) != 0 {
		t.Errorf("check after uninstall: %+v", rep)
	}
	noTemp(t, c)
}

func TestPayloadNeedsEveryVariant(t *testing.T) {
	fsys := fstest.MapFS{"payload/build.json": {Data: []byte(`{"version":"x","app":"` + digest(appLib) + `","core":"` + digest(coreLib) + `"}`)}}
	for _, n := range required {
		fsys["payload/F20Tools/"+n] = &fstest.MapFile{Data: []byte(n)}
	}
	for _, key := range []string{"restart", "hello"} { // restart+hello missing
		for _, n := range pageFiles {
			fsys["payload/variants/"+key+"/"+n] = &fstest.MapFile{Data: []byte(n)}
		}
	}
	if _, err := loadPayload(fsys); err == nil || !strings.Contains(err.Error(), "restart+hello") {
		t.Errorf("payload without restart+hello: %v", err)
	}
}

// ---------------------------------------------------------------- --simulate

func TestSimulateWholeFlow(t *testing.T) {
	sim = newSimCar()
	defer func() { sim = nil }()
	p := demoPayload("1.0.1.3 (simulated)")
	op := func(o string, feats ...string) answer {
		return handle(request{Operation: o, Fingerprint: simFingerprint, Features: feats}, p, nil)
	}
	if a := handle(request{Operation: "discover"}, p, nil); len(a.Endpoints) != 1 {
		t.Fatalf("discover: %+v", a)
	}
	if a := handle(request{Operation: "connect"}, p, nil); a.Fingerprint != simFingerprint {
		t.Fatalf("connect: %+v", a)
	}
	if a := handle(request{Operation: "check"}, p, nil); a.Error == "" {
		t.Error("check without a confirmed fingerprint must be refused")
	}
	if a := op("check"); !a.Report.Ready || a.Report.Installed {
		t.Fatalf("check: %+v", a.Report)
	}
	if a := op("install", "hello"); !a.Result.OK || !strings.Contains(a.Result.Message, "shows: Hello BMW]") {
		t.Fatalf("install hello: %+v", a.Result)
	}
	if a := op("install", "restart", "hello"); !strings.Contains(a.Result.Message, "shows: Restart iDrive, Hello BMW]") {
		t.Fatalf("install both: %+v", a.Result)
	}
	if a := op("check"); strings.Join(a.Report.InstalledFeatures, ",") != "restart,hello" {
		t.Fatalf("check: %+v", a.Report)
	}
	if a := op("install"); a.Result.OK {
		t.Error("nothing ticked must be refused")
	}
	if a := op("uninstall"); !a.Result.OK || !strings.Contains(a.Result.Message, "no F20 Tools entry") {
		t.Fatalf("uninstall: %+v", a.Result)
	}
}

func TestDemoPayloadMatchesRealLayout(t *testing.T) {
	p := demoPayload("x")
	for _, key := range []string{"restart", "hello", "restart+hello"} {
		if len(p.variants[key]) != len(pageFiles) {
			t.Error("demo payload misses", key)
		}
	}
	if c := newSimCar(); !check(c, p).Ready {
		t.Error("demo payload does not fit the simulated car")
	}
}

// ---------------------------------------------------------------- car picture finder (read only)

func snapshot(c *simCar) string {
	var keys []string
	for k, v := range c.files {
		keys = append(keys, k+"="+string(v))
	}
	for k := range c.dirs {
		keys = append(keys, k+"/")
	}
	sort.Strings(keys)
	return strings.Join(keys, "\n")
}

func scanZip(t *testing.T, path string) map[string]string {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	out := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		out[f.Name] = string(b)
	}
	return out
}

func TestFindPictureIsReadOnly(t *testing.T) {
	dir := t.TempDir()
	downloadsDir = func() string { return dir }
	c := newSimCar()
	addDemoPictures(c)
	before := snapshot(c)
	r, err := findCarPicture(c, "")
	if err != nil {
		t.Fatal(err)
	}
	if snapshot(c) != before {
		t.Error("the finder changed the car")
	}
	if len(c.unknown) != 0 {
		t.Errorf("unexpected commands: %q", c.unknown)
	}
	if r.Files != 4 || r.Candidates != 2 || r.Copied != 2 || !strings.HasPrefix(r.Zip, dir) {
		t.Fatalf("%+v", r)
	}
	z := scanZip(t, r.Zip)
	if z["pictures/bmw__id6l__vehicle__car_exterior_f20.png"] != "demo picture of an F20" {
		t.Error("candidate picture not in the zip")
	}
	if _, ok := z["pictures/bmw__id6l__widgetasset__icons__phone.png"]; ok {
		t.Error("an unrelated icon was copied")
	}
	if !strings.Contains(z["files-all.txt"], "widgetasset/controller/scene.pbx") || !strings.Contains(z["report.txt"], "Nothing on the car was changed") {
		t.Error("listing or report missing")
	}
}

func TestFindPictureWithoutFolder(t *testing.T) {
	downloadsDir = func() string { return t.TempDir() }
	if _, err := findCarPicture(newSimCar(), ""); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("got %v", err)
	}
}

func TestFindPictureLimits(t *testing.T) {
	downloadsDir = func() string { return t.TempDir() }
	c := newSimCar()
	addDemoPictures(c)
	base := "/fs/sda0/opt/hmi/ID5/data/ro/bmw/id6l/vehicle/"
	c.files[base+"huge_car.png"] = make([]byte, maxCandidateBytes+1)
	c.files[base+"bad name car.png"] = []byte("x") // space: refused by the path check, never read
	for i := 0; i < maxCandidates+20; i++ {
		c.files[fmt.Sprintf("%scar_%03d.png", base, i)] = []byte("p")
	}
	r, err := findCarPicture(c, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Copied > maxCandidates {
		t.Errorf("copied %d", r.Copied)
	}
	z := scanZip(t, r.Zip)
	if _, ok := z["pictures/bmw__id6l__vehicle__huge_car.png"]; ok {
		t.Error("a file over the size limit was copied")
	}
}

func TestReadOnlyPathCheck(t *testing.T) {
	for _, p := range []string{"/fs/sda0/opt/hmi/ID5/data/ro/bmw/a.png", "/opt/hmi/ID5/data/ro/x"} {
		if checkReadOnlyPath(p) != nil {
			t.Error("rejected", p)
		}
	}
	for _, p := range []string{"/etc/passwd", "/fs/sda0/opt/hmi/ID5/data/ro/../../../etc/shadow", "/fs/sda0/opt/hmi/ID5/data/ro/a'b", "/fs/sda0/opt/hmi/ID5/data/rw/x"} {
		if checkReadOnlyPath(p) == nil {
			t.Error("accepted", p)
		}
	}
}

func TestFindPictureWorksWithoutPayload(t *testing.T) {
	sim = newSimCar()
	addDemoPictures(sim)
	defer func() { sim = nil }()
	downloadsDir = func() string { return t.TempDir() }
	a := handle(request{Operation: "find-picture", Fingerprint: simFingerprint}, payload{}, errors.New("no payload"))
	if a.Error != "" || a.Scan == nil || a.Scan.Copied != 2 {
		t.Fatalf("%+v", a)
	}
	if a := handle(request{Operation: "install", Fingerprint: simFingerprint, Features: all}, payload{}, errors.New("no payload")); a.Error == "" {
		t.Error("install without payload must be refused")
	}
}

// ---------------------------------------------------------------- CarPlay checker (read only)

func TestCarPlayCheckReadOnlyAndAllowlisted(t *testing.T) {
	dir := t.TempDir()
	downloadsDir = func() string { return dir }
	c := newSimCar()
	addDemoCarPlay(c)
	before := snapshot(c)
	r, err := checkCarPlay(c, "")
	if err != nil {
		t.Fatal(err)
	}
	if snapshot(c) != before {
		t.Error("the checker changed the car")
	}
	allowed := map[string]bool{}
	for _, cmd := range carPlayCommands {
		allowed[cmd] = true
	}
	for _, cmd := range c.ran {
		if !allowed[cmd] {
			t.Errorf("command outside the allowlist: %q", cmd)
		}
	}
	if len(c.ran) != len(carPlayCommands) {
		t.Errorf("ran %d commands, want %d", len(c.ran), len(carPlayCommands))
	}
	if r.Firmware != "NBTevo_N18092L" || !r.CarPlayConfig || !strings.HasPrefix(r.Verdict, "CarPlay looks active") {
		t.Fatalf("%+v", r)
	}
	if strings.Join(r.ConfigSections, ",") != "General,Audio,Wireless" {
		t.Errorf("sections %q", r.ConfigSections)
	}
	if len(r.CarPlayProcs) != 2 || len(r.BluetoothProcs) != 1 || len(r.WifiProcs) != 2 {
		t.Errorf("processes: cp %q bt %q wifi %q", r.CarPlayProcs, r.BluetoothProcs, r.WifiProcs)
	}
	if strings.Join(r.Interfaces, ",") != "lo0,en5,uap0" || len(r.FSCFiles) != 1 {
		t.Errorf("interfaces %q fsc %q", r.Interfaces, r.FSCFiles)
	}
	rep, err := os.ReadFile(r.Saved)
	if err != nil || !strings.Contains(string(rep), "nothing on the car was changed") || strings.Contains(string(rep), "192.168.100.1") {
		t.Errorf("report missing, or it leaks addresses: %s", rep)
	}
}

func TestCarPlayCheckNoCarPlay(t *testing.T) {
	downloadsDir = func() string { return t.TempDir() }
	c := newSimCar() // no carplay.ini, no processes
	r, err := checkCarPlay(c, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.CarPlayConfig || !strings.HasPrefix(r.Verdict, "No CarPlay settings") {
		t.Fatalf("%+v", r)
	}
}

func TestCarPlayCheckNotRunningYet(t *testing.T) {
	downloadsDir = func() string { return t.TempDir() }
	c := newSimCar()
	addDemoCarPlay(c)
	c.outputs[cmdProcesses] = "     pid Arguments\n       1 procnto-instr\n"
	r, _ := checkCarPlay(c, "")
	if !strings.HasPrefix(r.Verdict, "CarPlay settings exist, but no CarPlay process") {
		t.Fatalf("%+v", r)
	}
}

func TestCarPlayCheckWorksWithoutPayload(t *testing.T) {
	sim = newSimCar()
	addDemoCarPlay(sim)
	defer func() { sim = nil }()
	downloadsDir = func() string { return t.TempDir() }
	a := handle(request{Operation: "carplay-check", Fingerprint: simFingerprint}, payload{}, errors.New("no payload"))
	if a.Error != "" || a.CarPlay == nil || !strings.Contains(a.CarPlay.Verdict, "SIMULATED") {
		t.Fatalf("%+v", a)
	}
	if a := handle(request{Operation: "carplay-check"}, payload{}, errors.New("no payload")); a.Error == "" {
		t.Error("must need the confirmed fingerprint")
	}
}
