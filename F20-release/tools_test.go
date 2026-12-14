package main

// Read-only steps (car picture finder, CarPlay checker) against an in-memory head unit. No car, no network.
//   go test ./...

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"testing"
)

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

func TestFindPictureThroughInstaller(t *testing.T) {
	sim = newSimCar()
	addDemoPictures(sim)
	defer func() { sim = nil }()
	downloadsDir = func() string { return t.TempDir() }
	a := handle(request{Operation: "find-picture", Fingerprint: simFingerprint})
	if a.Error != "" || a.Scan == nil || a.Scan.Copied != 2 || !strings.Contains(a.Scan.Message, "SIMULATED") {
		t.Fatalf("%+v", a)
	}
	for _, op := range []string{"install", "uninstall", "check"} { // the v1.0.1.4 plugin steps are gone
		if a := handle(request{Operation: op, Fingerprint: simFingerprint}); a.Error != "unknown operation" {
			t.Errorf("%s: %+v", op, a)
		}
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

func TestCarPlayCheckThroughInstaller(t *testing.T) {
	sim = newSimCar()
	addDemoCarPlay(sim)
	defer func() { sim = nil }()
	downloadsDir = func() string { return t.TempDir() }
	a := handle(request{Operation: "carplay-check", Fingerprint: simFingerprint})
	if a.Error != "" || a.CarPlay == nil || !strings.Contains(a.CarPlay.Verdict, "SIMULATED") {
		t.Fatalf("%+v", a)
	}
	if a := handle(request{Operation: "carplay-check"}); a.Error == "" {
		t.Error("must need the confirmed fingerprint")
	}
}
