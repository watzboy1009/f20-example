package main

// Background reader (read only) against an in-memory head unit. No car, no network.
// Case list: source/native/tests/BACKGROUND-TEST-CASES.md

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const bgRo = "/fs/sda0/opt/hmi/ID5/data/ro"

func bgSetup(t *testing.T) (*simCar, string) {
	t.Helper()
	dir := t.TempDir()
	carFilesDir = func() string { return filepath.Join(dir, "F20-car-files") }
	t.Cleanup(func() { carFilesDir = func() string { return filepath.Join(downloadsDir(), "BMW", "F20-car-files") } })
	c := newSimCar()
	addDemoBackground(c)
	return c, dir
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// B-H1: everything is found, saved in the same folder layout, and the bytes are the car's bytes.
func TestBackgroundSavesEverything(t *testing.T) {
	c, _ := bgSetup(t)
	r, err := readBackground(c, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Files != 15 || r.Pngs != 6 || r.Skipped != 0 {
		t.Fatalf("%+v", r)
	}
	got := readFile(t, filepath.Join(r.Dir, "bmw", "id6l", "widgetasset", "background", "scene.pbx"))
	if got != string(c.files[bgRo+"/bmw/id6l/widgetasset/background/scene.pbx"]) {
		t.Error("scene.pbx differs")
	}
	if _, err := os.Stat(filepath.Join(r.Dir, "bmw", "id6l", "widgetasset", "backgroundAZList", "scene.pbx")); err != nil {
		t.Error("A-Z list not saved")
	}
	if !strings.Contains(filepath.ToSlash(r.Dir), "F20-car-files/background-") {
		t.Error("wrong folder", r.Dir)
	}
}

// B-H2: read only. The car is unchanged and only the listed commands ran.
func TestBackgroundIsReadOnly(t *testing.T) {
	c, _ := bgSetup(t)
	before := snapshot(c)
	if _, err := readBackground(c, ""); err != nil {
		t.Fatal(err)
	}
	if snapshot(c) != before {
		t.Error("the reader changed the car")
	}
	if len(c.unknown) != 0 {
		t.Errorf("unexpected commands: %q", c.unknown)
	}
	for _, cmd := range c.ran {
		ok := cmd == "uname -a" || strings.HasPrefix(cmd, "cat /opt/sys/etc/nbt_version") ||
			strings.HasPrefix(cmd, "test -d '"+bgRo) || (strings.HasPrefix(cmd, "find '"+bgRo) && strings.HasSuffix(cmd, "' -type f")) ||
			strings.HasPrefix(cmd, "test -d '/opt/hmi")
		if !ok {
			t.Errorf("command not allowed: %q", cmd)
		}
	}
}

// B-H3: the report has sizes, PNG measures, colour names and the bmw / bmwm comparison.
func TestBackgroundReport(t *testing.T) {
	c, _ := bgSetup(t)
	r, err := readBackground(c, "")
	if err != nil {
		t.Fatal(err)
	}
	rep := readFile(t, r.Report)
	for _, want := range []string{"256x128 RGBA (has alpha)", "96x96 RGBA (has alpha)", "sha256 " + digest(c.files[bgRo+"/bmw/id6l/widgetasset/background/scene.pbx"]),
		"CO_GLOW, CO_SKY_BOTTOM, CO_SKY_TOP", "different:    shaders/mat_sky.frag.shd", "same:         scene.pbx",
		"only in bmwm: bitmaps/a96e81d033ba5de7tex_sky1_bitmap.png", "Nothing on the car was changed"} {
		if !strings.Contains(rep, want) {
			t.Errorf("report lacks %q", want)
		}
	}
}

// B-H4: the contact sheet is a real PNG with a cell for every PNG (6 -> 4 columns x 2 rows).
func TestBackgroundContactSheet(t *testing.T) {
	c, _ := bgSetup(t)
	r, err := readBackground(c, "")
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader([]byte(readFile(t, r.Preview))))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 4*bgCell || b.Dy() != 2*bgCell {
		t.Errorf("sheet %v", b)
	}
}

// B-N1 / B-N2: no interface folder, or no background folders.
func TestBackgroundMissingFolders(t *testing.T) {
	bgSetup(t)
	if _, err := readBackground(newSimCar(), ""); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("no interface folder: %v", err)
	}
	c := newSimCar()
	addDemoPictures(c) // has .../ro but no background folders
	if _, err := readBackground(c, ""); err == nil || !strings.Contains(err.Error(), "none of the background folders") {
		t.Errorf("no background folders: %v", err)
	}
	if entries, _ := os.ReadDir(carFilesDir()); len(entries) != 0 {
		t.Error("a folder was made although nothing was read")
	}
}

// B-N3: a car without the bmwm folder still works; the report says so.
func TestBackgroundWithoutBMWM(t *testing.T) {
	c, _ := bgSetup(t)
	for k := range c.files {
		if strings.Contains(k, "/bmwm/") {
			delete(c.files, k)
		}
	}
	delete(c.dirs, bgRo+"/bmwm/id6l/widgetasset/background")
	r, err := readBackground(c, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Files != 8 {
		t.Errorf("files %d", r.Files)
	}
	rep := readFile(t, r.Report)
	if !strings.Contains(rep, "not there (skipped)") || !strings.Contains(rep, "only one of the two folders was read") {
		t.Error("report does not say bmwm is missing")
	}
}

// B-N4 / B-N8: a file over 5 MB and the 20 MB total are skipped, the rest is saved.
func TestBackgroundSizeLimits(t *testing.T) {
	c, _ := bgSetup(t)
	dir := bgRo + "/bmw/id6l/widgetasset/background/"
	c.files[dir+"bitmaps/huge.png"] = make([]byte, bgMaxFileBytes+1)
	r, err := readBackground(c, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Skipped != 1 || r.Files != 15 {
		t.Errorf("%+v", r)
	}
	if _, err := os.Stat(filepath.Join(r.Dir, "bmw", "id6l", "widgetasset", "background", "bitmaps", "huge.png")); err == nil {
		t.Error("the huge file was saved")
	}
	c2, _ := bgSetup(t)
	for i := 0; i < 7; i++ {
		c2.files[fmt.Sprintf("%sdata_%d.bin", dir, i)] = make([]byte, 4<<20)
	}
	r2, err := readBackground(c2, "")
	if err != nil {
		t.Fatal(err)
	}
	if r2.Bytes > bgMaxTotalBytes+bgMaxFileBytes || r2.Skipped == 0 {
		t.Errorf("total limit not applied: %+v", r2)
	}
}

// B-N5: a path with a space, quote or .. is never read or saved.
func TestBackgroundRefusesStrangePaths(t *testing.T) {
	c, _ := bgSetup(t)
	dir := bgRo + "/bmw/id6l/widgetasset/background/"
	c.files[dir+"bad name.png"] = []byte("x")
	c.files[dir+"it's.png"] = []byte("x")
	r, err := readBackground(c, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Skipped != 2 || r.Files != 15 {
		t.Errorf("%+v", r)
	}
	for _, cmd := range c.ran {
		if strings.Contains(cmd, "bad name") || strings.Contains(cmd, "it's") {
			t.Errorf("ran %q", cmd)
		}
	}
}

// B-N6: a PNG that does not decode is saved and noted, and does not stop the read.
func TestBackgroundBrokenPNG(t *testing.T) {
	c, _ := bgSetup(t)
	c.files[bgRo+"/bmw/id6l/widgetasset/background/bitmaps/broken.png"] = []byte("not a png")
	r, err := readBackground(c, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Files != 16 || r.Pngs != 6 {
		t.Errorf("%+v", r)
	}
	if !strings.Contains(readFile(t, r.Report), "cannot decode") {
		t.Error("report does not mention the broken PNG")
	}
}

type failingCar struct {
	*simCar
	path string
}

func (f failingCar) ReadSystemFile(p string) ([]byte, error) {
	if p == f.path {
		return nil, errors.New("I/O error")
	}
	return f.simCar.ReadSystemFile(p)
}

// B-N7: one file that cannot be read is skipped and logged.
func TestBackgroundReadFailure(t *testing.T) {
	c, _ := bgSetup(t)
	bad := bgRo + "/bmw/id6l/widgetasset/background/scene.pbx"
	r, err := readBackground(failingCar{c, bad}, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Skipped != 1 || r.Files != 14 || !strings.Contains(readFile(t, r.Report), "read failed: I/O error") {
		t.Errorf("%+v", r)
	}
}

// B-N9: the connection fails at the first command.
func TestBackgroundNoConnection(t *testing.T) {
	bgSetup(t)
	if _, err := readBackground(deadCar{}, ""); err == nil || !strings.Contains(err.Error(), "could not run commands") {
		t.Errorf("%v", err)
	}
}

type deadCar struct{}

func (deadCar) Run(string) (string, error)            { return "", errors.New("closed") }
func (deadCar) ReadSystemFile(string) ([]byte, error) { return nil, errors.New("closed") }

// B-E1: two reads in the same second get different folders, the first is untouched.
func TestBackgroundSameSecond(t *testing.T) {
	c, _ := bgSetup(t)
	old := now
	now = func() time.Time { return time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC) }
	defer func() { now = old }()
	r1, err1 := readBackground(c, "")
	r2, err2 := readBackground(c, "")
	if err1 != nil || err2 != nil || r1.Dir == r2.Dir || !strings.HasSuffix(r2.Dir, "-2") {
		t.Fatalf("%v %v %q %q", err1, err2, r1.Dir, r2.Dir)
	}
	if r1.Files != r2.Files {
		t.Error("first read changed")
	}
}

// B-E2: the target folder F20-car-files does not exist yet (or already holds other files).
func TestBackgroundTargetFolder(t *testing.T) {
	c, dir := bgSetup(t)
	keep := filepath.Join(dir, "F20-car-files", "older.txt")
	if err := os.MkdirAll(filepath.Dir(keep), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keep, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readBackground(c, ""); err != nil {
		t.Fatal(err)
	}
	if readFile(t, keep) != "keep" {
		t.Error("an older file was touched")
	}
}

// B-E3: no PNG on the car -> no contact sheet, no error.
func TestBackgroundNoPNG(t *testing.T) {
	c, _ := bgSetup(t)
	for k := range c.files {
		if strings.HasSuffix(k, ".png") {
			delete(c.files, k)
		}
	}
	r, err := readBackground(c, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Preview != "" || r.Pngs != 0 || !strings.Contains(readFile(t, r.Report), "(no PNG)") {
		t.Errorf("%+v", r)
	}
}

// B-E4: a big PNG is scaled into its cell; the sheet keeps its size.
func TestBackgroundBigPNGFits(t *testing.T) {
	c, _ := bgSetup(t)
	c.files[bgRo+"/bmw/id6l/widgetasset/background/bitmaps/big.png"] = demoPNG(1024, 512, func(x, y int) color.NRGBA { return color.NRGBA{10, 20, 30, 255} })
	r, err := readBackground(c, "")
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader([]byte(readFile(t, r.Preview))))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 4*bgCell || b.Dy() != 2*bgCell { // 7 PNG: still 4 columns x 2 rows
		t.Errorf("sheet %v", b)
	}
}

// B-E5: every saved file stays inside the new folder (no path escapes), and the simulated tag is in the folder name.
func TestBackgroundSavedInsideFolder(t *testing.T) {
	c, _ := bgSetup(t)
	r, err := readBackground(c, "SIMULATED-")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(filepath.Base(r.Dir), "background-SIMULATED-") {
		t.Error("tag missing", r.Dir)
	}
	n := 0
	_ = filepath.Walk(filepath.Dir(r.Dir), func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			n++
			if !strings.HasPrefix(p, r.Dir) {
				t.Errorf("file outside the folder: %s", p)
			}
		}
		return nil
	})
	if n != r.Files+2 { // + report + preview
		t.Errorf("%d files on disk, want %d", n, r.Files+2)
	}
}
