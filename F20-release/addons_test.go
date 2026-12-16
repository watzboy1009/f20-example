package main

// iDriveDeck add-ons (v1.0.1.5): Hello BMW + Restart iDrive (asks first) in "iDrive Appearance".
// Apply, every tick combination, going back to the original, v1.0.1.4 migration, refusals, failures.
// The host files are iDriveDeck v0.7.20's packaged DeckAppearance (simhost/, MIT).

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func hostCar(t *testing.T) *simCar {
	t.Helper()
	dir := t.TempDir()
	downloadsDir = func() string { return dir }
	c := newSimCar()
	addDemoAppearance(c)
	return c
}

func snap(c *simCar) map[string][]byte {
	m := map[string][]byte{}
	for k, v := range c.files {
		m[k] = append([]byte{}, v...)
	}
	return m
}

func sameFiles(t *testing.T, before map[string][]byte, c *simCar) {
	t.Helper()
	if len(c.files) != len(before) {
		t.Errorf("file count %d -> %d", len(before), len(c.files))
	}
	for k, v := range before {
		if !bytes.Equal(c.files[k], v) {
			t.Error("changed:", k)
		}
	}
}

func zipContents(t *testing.T, data []byte) map[string][]byte {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	m := map[string][]byte{}
	for _, f := range z.File {
		r, _ := f.Open()
		m[f.Name], _ = io.ReadAll(r)
		r.Close()
	}
	return m
}

func clean(t *testing.T, c *simCar) {
	t.Helper()
	if c.Exists(addonsLock) {
		t.Error("lock left behind")
	}
	for k := range c.dirs {
		if strings.Contains(k, "F20Tools-tx-") {
			t.Error("staging folder left behind:", k)
		}
	}
}

// Every file outside the two host files and our backup folders must be untouched.
func onlyHostFilesChanged(t *testing.T, before map[string][]byte, c *simCar) {
	t.Helper()
	for k, v := range c.files {
		if k == hostXML || k == hostZip || strings.HasPrefix(k, backups+"/"+addonsBackup) {
			continue
		}
		if old, ok := before[k]; !ok || !bytes.Equal(old, v) {
			t.Error("unexpected change:", k)
		}
	}
	for k := range before {
		if _, ok := c.files[k]; !ok {
			t.Error("file disappeared:", k)
		}
	}
}

func apply(t *testing.T, c car, want bool, keys ...string) result {
	t.Helper()
	r := applyList(c, "1.0.1.5", "", oldList(t, keys...))
	if r.OK != want {
		t.Fatalf("apply %v: %+v", keys, r)
	}
	return r
}

// oldList picks add-ons the way the v1.0.1.5/1.0.1.6 installer did, legacy ones included, so tests can
// build cars that an older installer left behind (Restart iDrive asks first is legacy since v1.0.1.7).
func oldList(t *testing.T, keys ...string) []addon {
	t.Helper()
	want := map[string]bool{}
	for _, k := range keys {
		if _, ok := addonByKey(k); !ok || want[k] {
			t.Fatalf("bad test keys %v", keys)
		}
		want[k] = true
	}
	var out []addon
	for _, a := range addons {
		if want[a.key] {
			out = append(out, a)
		}
	}
	return out
}

// page returns the text of one hmiState.
func hmiPage(t *testing.T, doc []byte, id string) string {
	t.Helper()
	s := string(doc)
	i := strings.Index(s, `<hmiState id="`+id+`"`)
	if i < 0 {
		t.Fatalf("page %s missing", id)
	}
	return s[i : i+strings.Index(s[i:], "</hmiState>")]
}

func TestAddonsCheckReadyAndReadOnly(t *testing.T) {
	c := hostCar(t)
	before := snap(c)
	r := checkAddons(c)
	if !r.Ready || !r.Present || len(r.Installed) != 0 || len(r.Problems) > 0 || len(r.Notes) > 0 || len(r.Blocked) > 0 {
		t.Fatalf("check: %+v", r)
	}
	sameFiles(t, before, c)
	if len(c.ran) > 0 {
		t.Error("check ran commands")
	}
}

func TestApplyHelloOnly(t *testing.T) {
	c := hostCar(t)
	before := snap(c)
	origXML, origZip := before[hostXML], before[hostZip]
	r := apply(t, c, true, "hello")
	if !strings.HasPrefix(r.Backup, backups+"/"+addonsBackup) {
		t.Fatalf("backup %q", r.Backup)
	}
	clean(t, c)
	onlyHostFilesChanged(t, before, c)
	live := c.files[hostXML]
	if back, err := stripXML(live); err != nil || !bytes.Equal(back, origXML) {
		t.Error("host XML changed outside the Hello BMW parts")
	}
	for _, want := range []string{`<hmiAction id="141" target="140" />`, `<hmiAction id="143" target="100" />`,
		`<button id="451" action="141" text="Hello BMW">`, `<button id="520" action="143" text="Close">`, restartFrom} {
		if !strings.Contains(string(live), want) {
			t.Error("missing", want)
		}
	}
	got, orig := zipContents(t, c.files[hostZip]), zipContents(t, origZip)
	for n, d := range orig {
		if !bytes.Equal(got[n], d) {
			t.Error("host image changed:", n)
		}
	}
	art := addonImages([]addon{helloAddon})
	if len(got) != len(orig)+2 || !bytes.Equal(got["59101.png"], art["59101.png"]) || !bytes.Equal(got["59120.png"], art["59120.png"]) {
		t.Error("image zip should be the host's images plus 59101 and 59120")
	}
	if !bytes.Equal(c.files[r.Backup+"/"+hostFileNames[0]], origXML) || !bytes.Equal(c.files[r.Backup+"/"+hostFileNames[1]], origZip) {
		t.Error("car backup is not the original")
	}
	rec := string(c.files[r.Backup+"/"+addonsState])
	if !strings.Contains(rec, digest(origXML)) || !strings.Contains(rec, `"hello"`) {
		t.Error("backup record lacks the original hash or the feature list:", rec)
	}
	pc, _ := filepath.Glob(filepath.Join(downloadsDir(), "F20Tools-backups", "*", hostApp, hostApp+".xml"))
	if len(pc) != 1 {
		t.Fatal("no PC backup")
	}
	if d, _ := os.ReadFile(pc[0]); !bytes.Equal(d, origXML) {
		t.Error("PC backup is not the original")
	}
	if strings.Contains(string(live), "<!--") {
		t.Error("no XML comments: none of iDriveDeck's files has one")
	}
	if !strings.Contains(appearanceButtons(c), "Restart iDrive, Hello BMW") {
		t.Error(appearanceButtons(c))
	}
	if s := checkAddons(c); strings.Join(s.Installed, ",") != "hello" || s.Version != "1.0.1.5" || s.Backup != r.Backup || !s.Ready {
		t.Errorf("check after apply: %+v", s)
	}
}

func TestApplyRestartOnly(t *testing.T) {
	c := hostCar(t)
	before := snap(c)
	apply(t, c, true, "restart")
	clean(t, c)
	live := c.files[hostXML]
	if !bytes.Equal(c.files[hostZip], before[hostZip]) {
		t.Error("Restart iDrive needs no images: the image zip must stay byte for byte")
	}
	if back, err := stripXML(live); err != nil || !bytes.Equal(back, before[hostXML]) {
		t.Error("host XML changed outside the Restart iDrive parts")
	}
	// Page 100's Restart button now only opens the confirm page.
	if strings.Contains(string(live), restartFrom) || !strings.Contains(hmiPage(t, live, "100"), restartTo) {
		t.Error("button 450 was not pointed at the confirm page")
	}
	for _, want := range []string{`<hmiAction id="145" target="141" />`, `<hmiAction id="146" target="100" />`, `<raAction id="47" />`} {
		if !strings.Contains(string(live), want) {
			t.Error("missing", want)
		}
	}
	confirm := hmiPage(t, live, "141")
	for _, want := range []string{`text="Restart iDrive?"`, `<button id="531" action="47" text="Restart now">`,
		`<button id="532" action="146" text="Cancel">`, `<label id="533" model="50">`, `Park first. iDrive will restart.`} {
		if !strings.Contains(confirm, want) {
			t.Error("confirm page lacks", want)
		}
	}
	if strings.Index(confirm, `id="532"`) > strings.Index(confirm, `id="531"`) {
		t.Error("Cancel must come before Restart now, so the controller starts on Cancel")
	}
	// raAction 47 (the real restart) is sent only by the confirm page's button.
	if n := strings.Count(string(live), `action="47"`); n != 1 {
		t.Errorf("action 47 used by %d buttons, want only Restart now", n)
	}
	if !strings.HasSuffix(appearanceButtons(c), ", Restart iDrive (asks first)") {
		t.Error(appearanceButtons(c))
	}
}

func TestApplyBothAnyOrderSameBytes(t *testing.T) {
	c1, c2 := hostCar(t), hostCar(t)
	apply(t, c1, true, "hello", "restart")
	apply(t, c2, true, "restart", "hello")
	if !bytes.Equal(c1.files[hostXML], c2.files[hostXML]) {
		t.Error("tick order changed the XML")
	}
	h, err := parseHost(c1.files[hostXML])
	if err != nil {
		t.Fatal(err)
	}
	if !h.states[140] || !h.states[141] || !h.components[451] || !h.components[531] {
		t.Error("parts missing")
	}
	if s := checkAddons(c1); strings.Join(s.Installed, ",") != "hello,restart" {
		t.Errorf("%+v", s)
	}
}

// Every change starts from the original, so any path through the ticks ends in the same files.
func TestApplyTransitionsAlwaysFromOriginal(t *testing.T) {
	ref := map[string][2][]byte{}
	for _, k := range [][]string{{"hello"}, {"restart"}, {"hello", "restart"}} {
		c := hostCar(t)
		apply(t, c, true, k...)
		ref[strings.Join(k, ",")] = [2][]byte{c.files[hostXML], c.files[hostZip]}
	}
	c := hostCar(t)
	orig := snap(c)
	for _, step := range [][]string{{"hello"}, {"hello", "restart"}, {"restart"}, {"hello"}, {"restart", "hello"}, {}, {"restart"}, {}} {
		apply(t, c, true, step...)
		clean(t, c)
		key := strings.Join(keys(mustSort(t, step)), ",")
		if key == "" {
			if !bytes.Equal(c.files[hostXML], orig[hostXML]) || !bytes.Equal(c.files[hostZip], orig[hostZip]) {
				t.Fatal("nothing ticked did not give back the original bytes")
			}
			continue
		}
		if !bytes.Equal(c.files[hostXML], ref[key][0]) {
			t.Fatalf("after %v the XML differs from a fresh apply", step)
		}
		if got, want := zipContents(t, c.files[hostZip]), zipContents(t, ref[key][1]); len(got) != len(want) {
			t.Fatalf("after %v the image zip differs", step)
		}
	}
	// Every backup holds the original, never an add-on state.
	list, _ := c.List(backups)
	for _, n := range list {
		if !bytes.Equal(c.files[backups+"/"+n+"/"+hostFileNames[0]], orig[hostXML]) {
			t.Error("backup is not the original:", n)
		}
	}
	if len(list) != 6 {
		t.Errorf("%d backups, want one per apply that adds something (6)", len(list))
	}
}

func mustSort(t *testing.T, k []string) []addon {
	return oldList(t, k...)
}

func TestApplyNothingToChange(t *testing.T) {
	c := hostCar(t)
	before := snap(c)
	if r := apply(t, c, true); !strings.Contains(r.Message, "Nothing to change") {
		t.Error(r.Message)
	}
	sameFiles(t, before, c)
	apply(t, c, true, "hello", "restart")
	before = snap(c)
	if r := apply(t, c, true, "restart", "hello"); !strings.Contains(r.Message, "Nothing to change") {
		t.Error(r.Message)
	}
	sameFiles(t, before, c)
}

// A car with Hello BMW from v1.0.1.4 (backup F20-hello-<time>/f20-hello.json) is picked up as it is.
func TestMigrateFromHello1014(t *testing.T) {
	c := hostCar(t)
	orig := snap(c)
	r := apply(t, c, true, "hello")
	old := backups + "/" + oldBackup + strings.TrimPrefix(r.Backup, backups+"/"+addonsBackup)
	if err := c.Move(r.Backup, old); err != nil {
		t.Fatal(err)
	}
	if err := c.Move(old+"/"+addonsState, old+"/"+oldState); err != nil {
		t.Fatal(err)
	}
	s := checkAddons(c)
	if strings.Join(s.Installed, ",") != "hello" || s.Backup != old || !s.Ready {
		t.Fatalf("check: %+v", s)
	}
	apply(t, c, true, "hello", "restart")
	apply(t, c, true)
	if !bytes.Equal(c.files[hostXML], orig[hostXML]) || !bytes.Equal(c.files[hostZip], orig[hostZip]) {
		t.Error("not back to the original")
	}
	if !c.Exists(old + "/" + oldState) {
		t.Error("the v1.0.1.4 backup must be kept")
	}
}

func TestOriginalWithoutBackupCutsOut(t *testing.T) {
	c := hostCar(t)
	orig := snap(c)
	r := apply(t, c, true, "hello", "restart")
	delete(c.files, r.Backup+"/"+addonsState)
	s := checkAddons(c)
	if !s.Ready || s.Backup != "" || !strings.Contains(s.Original, "cut out") {
		t.Fatalf("check: %+v", s)
	}
	if r := apply(t, c, true); !strings.Contains(r.Message, "cut out") {
		t.Error(r.Message)
	}
	if !bytes.Equal(c.files[hostXML], orig[hostXML]) {
		t.Error("XML is not the original after cutting out")
	}
	got, want := zipContents(t, c.files[hostZip]), zipContents(t, orig[hostZip])
	if len(got) != len(want) {
		t.Error("image zip still has extra entries")
	}
	for n, d := range want {
		if !bytes.Equal(got[n], d) {
			t.Error("image changed:", n)
		}
	}
}

func TestTamperedBackupIsNotUsed(t *testing.T) {
	c := hostCar(t)
	orig := snap(c)
	r := apply(t, c, true, "restart")
	c.files[r.Backup+"/"+hostFileNames[0]] = []byte("<broken")
	if s := checkAddons(c); s.Backup != "" {
		t.Fatalf("damaged backup used: %+v", s)
	}
	apply(t, c, true)
	if !bytes.Equal(c.files[hostXML], orig[hostXML]) {
		t.Error("not the original")
	}
}

func TestEditedPartsRefused(t *testing.T) {
	for _, edit := range [][2]string{{`action="143" text="Close"`, `action="143" text="Back"`}, {`text="Restart now"`, `text="Restart"`}} {
		c := hostCar(t)
		r := apply(t, c, true, "hello", "restart")
		delete(c.files, r.Backup+"/"+addonsState)
		c.files[hostXML] = bytes.Replace(c.files[hostXML], []byte(edit[0]), []byte(edit[1]), 1)
		before := snap(c)
		if s := checkAddons(c); s.Ready || !strings.Contains(strings.Join(s.Problems, ";"), "changed by something else") {
			t.Fatalf("check: %+v", s)
		}
		if r := apply(t, c, false); !strings.Contains(r.Message, "changed by something else") {
			t.Error(r.Message)
		}
		sameFiles(t, before, c)
	}
}

func TestAddonsRefusals(t *testing.T) {
	cases := map[string]func(c *simCar){
		"not installed": func(c *simCar) {
			for k := range c.files {
				if strings.HasPrefix(k, hostDir+"/") {
					delete(c.files, k)
				}
			}
		},
		"no image zip in manifest": func(c *simCar) {
			c.files[hostManifest] = bytes.Replace(c.files[hostManifest], []byte("<ImageDBFile>"), []byte("<X>"), 1)
		},
		"broken XML": func(c *simCar) { c.files[hostXML] = c.files[hostXML][:500] },
		"broken zip": func(c *simCar) { c.files[hostZip] = []byte("not a zip") },
		"lock":       func(c *simCar) { c.dirs[addonsLock] = true },
		"old lock":   func(c *simCar) { c.dirs[oldHelloLock] = true },
	}
	for name, spoil := range cases {
		t.Run(name, func(t *testing.T) {
			c := hostCar(t)
			spoil(c)
			before := snap(c)
			if r := checkAddons(c); r.Ready || len(r.Problems) == 0 {
				t.Fatalf("check should refuse: %+v", r)
			}
			for _, k := range [][]string{{"hello"}, {"restart"}, {}} {
				apply(t, c, false, k...)
			}
			sameFiles(t, before, c)
			if pc, _ := filepath.Glob(filepath.Join(downloadsDir(), "F20Tools-backups", "*")); len(pc) > 0 {
				t.Error("refused apply wrote a PC backup")
			}
		})
	}
}

// One add-on that does not fit this host blocks only itself.
func TestBlockedAddonOnly(t *testing.T) {
	cases := []struct {
		name, blocked, ok string
		spoil             func(c *simCar)
	}{
		{"slot taken", "hello", "", func(c *simCar) {
			c.files[hostXML] = regexp.MustCompile(`(<button id="450" action="47" text="Restart iDrive">\s*<properties>\s*<property id="20" value=")20(")`).
				ReplaceAll(c.files[hostXML], []byte("${1}360${2}"))
		}},
		{"hello action id taken", "hello", "f20", func(c *simCar) {
			c.files[hostXML] = bytes.Replace(c.files[hostXML], []byte(`<hmiAction id="12" target="102" />`),
				[]byte(`<hmiAction id="12" target="102" /><hmiAction id="141" target="100" />`), 1)
		}},
		{"hello image in zip", "hello", "f20", func(c *simCar) {
			c.files[hostZip], _ = rezip(c.files[hostZip], map[string][]byte{"59101.png": []byte("x")}, nil)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := hostCar(t)
			tc.spoil(c)
			r := checkAddons(c)
			if !r.Ready || len(r.Blocked[tc.blocked]) == 0 || (tc.ok != "" && len(r.Blocked[tc.ok]) != 0) {
				t.Fatalf("check: %+v", r)
			}
			before := snap(c)
			apply(t, c, false, tc.blocked)
			apply(t, c, false, "hello", "f20")
			sameFiles(t, before, c)
			if tc.ok != "" {
				apply(t, c, true, tc.ok)
			}
		})
	}
}

func TestBadChoicesChangeNothing(t *testing.T) {
	c := hostCar(t)
	before := snap(c)
	for _, k := range [][]string{{"effects"}, {"hello", "hello"}, {"Hello BMW"}, {"restart"}, {"hello", "restart"}} {
		if r := applyAddons(c, "1.0.1.7", "", k); r.OK {
			t.Errorf("%v accepted: %+v", k, r)
		}
	}
	sameFiles(t, before, c)
}

// iDrive Appearance's own raActions are handled by its plugin code (accent colours, restart). None of our
// navigation ids may be one of them, or pressing an add-on button could recolour or restart iDrive.
func TestAddonIdsAvoidHostHandlers(t *testing.T) {
	handlers := map[int]bool{20: true, 26: true, 46: true, 47: true, 76: true}
	for _, r := range [][2]int{{30, 45}, {60, 75}, {80, 83}, {90, 93}} {
		for i := r[0]; i <= r[1]; i++ {
			handlers[i] = true
		}
	}
	for _, a := range addons {
		for _, id := range a.ids.actions {
			if handlers[id] {
				t.Errorf("%s: action %d is an iDrive Appearance handler", a.name, id)
			}
		}
	}
}

func TestCorruptUploadChangesNothing(t *testing.T) {
	c := hostCar(t)
	c.corruptOn = "new-" + hostApp + ".xml"
	before := snap(c)
	r := apply(t, c, false, "restart")
	if !strings.Contains(r.Message, "did not read back") {
		t.Fatal(r.Message)
	}
	clean(t, c)
	if !bytes.Equal(c.files[hostXML], before[hostXML]) || !bytes.Equal(c.files[hostZip], before[hostZip]) {
		t.Error("host files changed")
	}
}

func TestSwapFailurePutsFilesBack(t *testing.T) {
	for _, target := range []string{hostXML, hostZip} {
		c := hostCar(t)
		apply(t, c, true, "hello")
		before := snap(c)
		if r := applyList(&failingSwap{c, target}, "1.0.1.5", "", oldList(t, "hello", "restart")); r.OK {
			t.Fatalf("apply should fail: %+v", r)
		}
		clean(t, c)
		if !bytes.Equal(c.files[hostXML], before[hostXML]) || !bytes.Equal(c.files[hostZip], before[hostZip]) {
			t.Errorf("failMoveTo %s: live files not back", target)
		}
	}
}

func TestWithoutAccentModel(t *testing.T) {
	c := hostCar(t)
	c.files[hostXML] = regexp.MustCompile(`\s*<imageIdModel id="65300"[^>]*/>`).ReplaceAll(c.files[hostXML], nil)
	before := snap(c)
	apply(t, c, true, "hello", "restart")
	if strings.Contains(string(c.files[hostXML]), `id="65304"`) || strings.Contains(string(c.files[hostXML]), `id="65305"`) {
		t.Error("accent bar added although the host has no accent model")
	}
	delete(c.files, backups) // force the cut-out path too
	for k := range c.files {
		if strings.HasPrefix(k, backups+"/") {
			delete(c.files, k)
		}
	}
	apply(t, c, true)
	if !bytes.Equal(c.files[hostXML], before[hostXML]) {
		t.Fatal("not back to the original")
	}
}

func TestMergeNeedsLinePerTag(t *testing.T) {
	doc := []byte(`<pluginApps><pluginApp><actions></actions><models></models><hmiStates><hmiState id="100"><components></components></hmiState></hmiStates></pluginApp></pluginApps>`)
	if _, err := mergeXML(doc, addons, false); err == nil {
		t.Error("one-line XML should be refused, not mangled")
	}
}

func TestAddonsThroughInstaller(t *testing.T) {
	old := sim
	defer func() { sim = old }()
	sim = hostCar(t)
	op := func(o string, f ...string) answer {
		return handle(request{Operation: o, Fingerprint: simFingerprint, Features: f})
	}
	if a := handle(request{Operation: "addons-check"}); a.Error == "" {
		t.Error("check without a confirmed fingerprint must be refused")
	}
	if a := op("addons-check"); a.Error != "" || a.Addons == nil || !a.Addons.Ready || a.Version != installerVersion {
		t.Fatalf("addons-check: %+v", a)
	}
	if a := op("addons-apply", "hello", "restart"); a.Result == nil || a.Result.OK || !strings.Contains(a.Result.Message, "no longer offered") {
		t.Fatalf("restart must be refused since v1.0.1.7: %+v", a)
	}
	if a := op("addons-apply", "hello", "f20"); a.Result == nil || !a.Result.OK {
		t.Fatalf("addons-apply: %+v", a)
	}
	if a := op("addons-apply"); !a.Result.OK || !strings.Contains(a.Result.Message, "the original "+hostTitle) {
		t.Fatalf("restore: %+v", a.Result)
	}
}

// F20_DEMO_OUT=dir go test -run TestWriteAddonsDemo  writes the merged host files for the simulator mock-up.
func TestWriteAddonsDemo(t *testing.T) {
	out := os.Getenv("F20_DEMO_OUT")
	if out == "" {
		t.Skip("set F20_DEMO_OUT")
	}
	c := hostCar(t)
	if r := applyAddons(c, "1.0.1.7", "", []string{"f20", "hello"}); !r.OK {
		t.Fatal(r.Message)
	}
	_ = os.MkdirAll(out, 0755)
	_ = os.WriteFile(filepath.Join(out, hostApp+".xml"), c.files[hostXML], 0644)
	_ = os.WriteFile(filepath.Join(out, hostApp+"_ALL_Images.zip"), c.files[hostZip], 0644)
}

// failingSwap fails only the move of a new host file into place.
type failingSwap struct {
	*simCar
	target string
}

func (f *failingSwap) Move(from, to string) error {
	if to == f.target && strings.Contains(from, "/new-") {
		return os.ErrPermission
	}
	return f.simCar.Move(from, to)
}

// ---------------------------------------------------------------- F20 Tools page (v1.0.1.6)

func TestApplyF20PageWithAll(t *testing.T) {
	c := hostCar(t)
	before := snap(c)
	apply(t, c, true, "f20", "hello", "restart")
	clean(t, c)
	onlyHostFilesChanged(t, before, c)
	live := c.files[hostXML]
	if back, err := stripXML(live); err != nil || !bytes.Equal(back, before[hostXML]) {
		t.Fatal("host XML changed outside the add-on parts")
	}
	p100 := hmiPage(t, live, "100")
	if !strings.Contains(p100, f20Addon.signature) || strings.Contains(p100, helloAddon.signature) || !strings.Contains(p100, restartTo) {
		t.Error("page 100 should have F20 Tools in the free slot, no Hello button, and the retargeted Restart")
	}
	f20 := hmiPage(t, live, "142")
	for _, want := range []string{`text="F20 Tools"`, helloAddon.signature, `<button id="453" action="145" text="Restart iDrive">`,
		`<button id="454" action="20" text="Snow">`, `<button id="455" action="26" text="Rain">`,
		`<label id="456" text="Car picture: coming later">`, `<button id="458" action="148" text="Back">`, `<label id="457" model="50">`,
		`<image id="460" model="202">`} {
		if !strings.Contains(f20, want) {
			t.Error("F20 Tools page lacks", want)
		}
	}
	for _, want := range []string{`<hmiAction id="143" target="142" />`, `<hmiAction id="146" target="142" />`,
		`<hmiAction id="147" target="142" />`, `<hmiAction id="148" target="100" />`, `<imageIdModel id="202" imageId="59102" />`} {
		if !strings.Contains(string(live), want) {
			t.Error("missing", want)
		}
	}
	if n := strings.Count(string(live), `action="47"`); n != 1 {
		t.Errorf("action 47 used by %d buttons, want only Restart now", n)
	}
	z := zipContents(t, c.files[hostZip])
	art := addonImages([]addon{f20Addon})
	if !bytes.Equal(z["59102.png"], art["59102.png"]) || z["59101.png"] == nil || len(z) != len(zipContents(t, before[hostZip]))+3 {
		t.Error("image zip should be the host's images plus 59101, 59102, 59120")
	}
	if _, err := parseHost(live); err != nil {
		t.Fatal(err)
	}
	got := appearanceButtons(c)
	if !strings.Contains(got, "Restart iDrive (asks first), F20 Tools; F20 Tools page shows: Hello BMW, Restart iDrive, Snow, Rain, Back") {
		t.Error(got)
	}
}

func TestApplyF20PageAlone(t *testing.T) {
	c := hostCar(t)
	before := snap(c)
	apply(t, c, true, "f20")
	live := c.files[hostXML]
	f20 := hmiPage(t, live, "142")
	if strings.Contains(f20, `id="451"`) || strings.Contains(f20, `id="453"`) {
		t.Error("Hello / Restart tiles must only be there when ticked")
	}
	if !strings.Contains(string(live), restartFrom) {
		t.Error("iDrive Appearance's own Restart button must stay as it was")
	}
	if z := zipContents(t, c.files[hostZip]); len(z) != len(zipContents(t, before[hostZip]))+1 || z["59101.png"] != nil {
		t.Error("only 59102 is added")
	}
	if s := checkAddons(c); strings.Join(s.Installed, ",") != "f20" {
		t.Errorf("%+v", s)
	}
	apply(t, c, true)
	sameHost(t, before, c)
}

func sameHost(t *testing.T, before map[string][]byte, c *simCar) {
	t.Helper()
	if !bytes.Equal(c.files[hostXML], before[hostXML]) || !bytes.Equal(c.files[hostZip], before[hostZip]) {
		t.Fatal("not the original iDrive Appearance")
	}
}

// Adding or removing the F20 Tools page moves Hello BMW between page 100 and the F20 page; every step must still
// give the same files as a fresh apply, and nothing ticked the original. Starts from a v1.0.1.5 car.
func TestF20TransitionsAlwaysFromOriginal(t *testing.T) {
	steps := [][]string{{"hello", "restart"}, {"f20", "hello", "restart"}, {"f20"}, {"hello"}, {"f20", "hello"}, {"restart", "f20"}, {}}
	ref := map[string][]byte{}
	for _, k := range steps {
		c := hostCar(t)
		apply(t, c, true, k...)
		ref[strings.Join(keys(mustSort(t, k)), ",")] = c.files[hostXML]
	}
	c := hostCar(t)
	orig := snap(c)
	for _, k := range steps {
		apply(t, c, true, k...)
		clean(t, c)
		key := strings.Join(keys(mustSort(t, k)), ",")
		if key == "" {
			sameHost(t, orig, c)
			continue
		}
		if !bytes.Equal(c.files[hostXML], ref[key]) {
			t.Fatalf("after %v the XML differs from a fresh apply", k)
		}
		if s := checkAddons(c); strings.Join(s.Installed, ",") != key || !s.Ready {
			t.Fatalf("after %v: %+v", k, s)
		}
		// cutting out without a backup gives the original too
		if back, err := stripXML(c.files[hostXML]); err != nil || !bytes.Equal(back, orig[hostXML]) {
			t.Fatalf("after %v strip failed: %v", k, err)
		}
	}
}

func TestF20PageBlockedOnly(t *testing.T) {
	c := hostCar(t)
	c.files[hostXML] = bytes.Replace(c.files[hostXML], []byte(`<raAction id="20" />`), []byte(`<raAction id="19" />`), 1)
	r := checkAddons(c)
	if !r.Ready || len(r.Blocked["f20"]) == 0 || len(r.Blocked["hello"]) != 0 || len(r.Blocked["restart"]) != 0 {
		t.Fatalf("%+v", r)
	}
	before := snap(c)
	apply(t, c, false, "f20", "hello")
	sameFiles(t, before, c)
	apply(t, c, true, "hello", "restart")
}

func TestF20WithoutAccentModel(t *testing.T) {
	c := hostCar(t)
	c.files[hostXML] = regexp.MustCompile(`\s*<imageIdModel id="65300"[^>]*/>`).ReplaceAll(c.files[hostXML], nil)
	before := snap(c)
	apply(t, c, true, "f20", "hello", "restart")
	if strings.Contains(string(c.files[hostXML]), `id="65306"`) {
		t.Error("accent bar added although the host has no accent model")
	}
	if back, err := stripXML(c.files[hostXML]); err != nil || !bytes.Equal(back, before[hostXML]) {
		t.Fatal("strip without accent failed")
	}
}

// v1.0.1.7: Restart iDrive asks first is no longer offered. A host that would not fit it must not block
// anything any more, and the check must not list it as blocked.
func TestRestartNoLongerChecked(t *testing.T) {
	spoil := []func(c *simCar){
		func(c *simCar) {
			c.files[hostXML] = bytes.Replace(c.files[hostXML], []byte(`<hmiState id="101"`), []byte(`<hmiState id="141"`), 1)
		},
		func(c *simCar) {
			c.files[hostXML] = bytes.Replace(c.files[hostXML], []byte(restartFrom), []byte(`<button id="450" action="47" text="Reboot">`), 1)
		},
		func(c *simCar) {
			c.files[hostXML] = bytes.Replace(c.files[hostXML], []byte(`<raAction id="47" />`), []byte(`<raAction id="48" />`), 1)
		},
	}
	for i, f := range spoil {
		c := hostCar(t)
		f(c)
		r := checkAddons(c)
		if !r.Ready || len(r.Blocked) != 0 {
			t.Fatalf("case %d: %+v", i, r)
		}
		if a := applyAddons(c, "1.0.1.7", "", []string{"hello"}); !a.OK {
			t.Fatalf("case %d: %+v", i, a)
		}
	}
}

// A car that the v1.0.1.5/1.0.1.6 installer left with Restart iDrive asks first: the check says so, and Apply
// with any new choice takes it out and gives back iDrive Appearance's own Restart iDrive button.
func TestLegacyRestartIsCleanedOnApply(t *testing.T) {
	for _, old := range [][]string{{"restart"}, {"hello", "restart"}, {"f20", "hello", "restart"}} {
		for _, now := range [][]string{{}, {"hello"}, {"f20", "hello"}, {"f20"}} {
			c := hostCar(t)
			orig := snap(c)
			apply(t, c, true, old...)
			r := checkAddons(c)
			found := false
			for _, n := range r.Notes {
				if strings.Contains(n, "Restart iDrive asks first is on the car but removed in v1.0.1.7") {
					found = true
				}
			}
			if !found || !r.Ready {
				t.Fatalf("%v: check must name the legacy add-on: %+v", old, r)
			}
			if a := applyAddons(c, "1.0.1.7", "", now); !a.OK {
				t.Fatalf("%v -> %v: %+v", old, now, a)
			}
			x := string(c.files[hostXML])
			if !strings.Contains(x, restartFrom) || strings.Contains(x, `<hmiState id="141"`) || strings.Contains(x, `action="145"`) {
				t.Fatalf("%v -> %v: restart add-on still on the car", old, now)
			}
			ref := hostCar(t)
			if len(now) > 0 {
				applyAddons(ref, "1.0.1.7", "", now)
			}
			if !bytes.Equal(c.files[hostXML], ref.files[hostXML]) {
				t.Fatalf("%v -> %v: result differs from a fresh install of %v", old, now, now)
			}
			if len(now) == 0 && !bytes.Equal(c.files[hostXML], orig[hostXML]) {
				t.Fatal("nothing chosen must give back the original")
			}
			if c2 := checkAddons(c); len(c2.Notes) != 0 && strings.Contains(strings.Join(c2.Notes, " "), "asks first") {
				t.Fatalf("legacy note after clean-up: %v", c2.Notes)
			}
		}
	}
}
