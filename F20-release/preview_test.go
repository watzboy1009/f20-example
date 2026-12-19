package main

// Tests for the My Vehicle picture preview (step 6, UI only). Case ids match
// source/native/tests/PICTURE-PREVIEW-TEST-CASES.md. Nothing here talks to a car.

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

// heroPNG draws a solid "car" box (alpha 255) on a transparent 378x243 frame (or w x h).
func heroPNG(t *testing.T, w, h int, box image.Rectangle) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			img.SetNRGBA(x, y, color.NRGBA{220, 220, 215, 255})
		}
	}
	return encode(t, img)
}

func encode(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// withChunk inserts an ancillary chunk right after IHDR (like the caBX chunk some editors add).
func withChunk(b []byte, typ string, data []byte) []byte {
	c := make([]byte, 8, 12+len(data))
	binary.BigEndian.PutUint32(c, uint32(len(data)))
	copy(c[4:], typ)
	c = append(c, data...)
	crc := make([]byte, 4)
	binary.BigEndian.PutUint32(crc, crc32.ChecksumIEEE(c[4:]))
	c = append(c, crc...)
	at := 8 + 12 + 13
	out := append([]byte{}, b[:at]...)
	out = append(out, c...)
	return append(out, b[at:]...)
}

func has(list []string, part string) bool {
	for _, s := range list {
		if strings.Contains(s, part) {
			return true
		}
	}
	return false
}

// carBoxRect is the 90%, 20 px-gap night picture's box: x 24..352, y 58..222.
var carBoxRect = image.Rect(24, 58, 353, 223)

// P1 happy: a clean picture passes with no warnings and exact measurements.
func TestPreviewP1CleanPicture(t *testing.T) {
	r := analyzePicture(heroPNG(t, heroW, heroH, carBoxRect))
	if !r.OK || len(r.Problems) != 0 || len(r.Warnings) != 0 {
		t.Fatalf("want OK, no warnings: %+v", r)
	}
	if r.Width != 378 || r.Height != 243 || r.ColorType != "RGBA" || r.BitDepth != 8 || !r.Transparent {
		t.Fatalf("header: %+v", r)
	}
	if strings.Join(r.Chunks, " ") != "IHDR IDAT IEND" {
		t.Fatalf("chunks %v", r.Chunks)
	}
	c := r.Car
	want := carBox{Left: 24, Top: 58, Right: 352, Bottom: 222, Width: 329, Height: 165, WidthPct: 87, FactoryPct: 87.5,
		GapTop: 58, GapBottom: 20, GapLeft: 24, GapRight: 25, CenterOffset: -0.5, TextGap: 69, SolidBottom: 222, GapBody: 20}
	if *c != want {
		t.Fatalf("car\n got %+v\nwant %+v", *c, want)
	}
}

// P2 happy: the operation answers without any car, also in --simulate, and leaves the simulated car alone.
func TestPreviewP2NoCarNeeded(t *testing.T) {
	pic := base64.StdEncoding.EncodeToString(heroPNG(t, heroW, heroH, carBoxRect))
	sim = nil
	a := handle(request{Operation: "picture-preview", Picture: pic}) // no head IP, no password, no fingerprint
	if a.Error != "" || a.Picture == nil || !a.Picture.OK {
		t.Fatalf("real mode: %+v", a)
	}
	sim = newSimCar()
	defer func() { sim = nil }()
	before := len(sim.files)
	a = handle(request{Operation: "picture-preview", Picture: pic})
	if a.Error != "" || a.Picture == nil || !a.Picture.OK || len(sim.files) != before {
		t.Fatalf("sim mode: %+v", a)
	}
}

// P3 happy: a soft shadow under the car counts for the frame gap, solid_bottom shows where the body ends.
func TestPreviewP3Shadow(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, heroW, heroH))
	for y := 100; y < 200; y++ {
		for x := 50; x < 330; x++ {
			img.SetNRGBA(x, y, color.NRGBA{200, 200, 200, 255})
		}
	}
	for y := 200; y < 210; y++ { // shadow, alpha 60
		for x := 60; x < 320; x++ {
			img.SetNRGBA(x, y, color.NRGBA{0, 0, 0, 60})
		}
	}
	r := analyzePicture(encode(t, img))
	if r.Car.Bottom != 209 || r.Car.SolidBottom != 199 || r.Car.GapBottom != 33 || r.Car.GapBody != 43 {
		t.Fatalf("%+v", *r.Car)
	}
}

// N1..N9 negative cases.
func TestPreviewNegative(t *testing.T) {
	clean := heroPNG(t, heroW, heroH, carBoxRect)
	rgb := image.NewRGBA(image.Rect(0, 0, heroW, heroH)) // fully opaque: encodes as RGB
	for i := range rgb.Pix {
		rgb.Pix[i] = 255
	}
	pal := image.NewPaletted(image.Rect(0, 0, heroW, heroH), color.Palette{color.NRGBA{0, 0, 0, 0}, color.NRGBA{255, 255, 255, 255}})
	pal.SetColorIndex(100, 100, 1)
	deep := image.NewNRGBA64(image.Rect(0, 0, heroW, heroH))
	deep.SetNRGBA64(10, 10, color.NRGBA64{65535, 1, 1, 65535})
	cases := []struct {
		id, problem, warning string
		pic                  []byte
		ok                   bool
	}{
		{"N1 not a PNG", "not a PNG", "", []byte("GIF89a this is not a png at all, really not"), false},
		{"N3 wrong size", "size is 400x243", "", heroPNG(t, 400, 243, image.Rect(10, 10, 300, 200)), false},
		{"N4 RGB, no alpha", "RGBA 8-bit", "no transparent pixels", encode(t, rgb), false},
		{"N5 fully transparent", "empty", "", heroPNG(t, heroW, heroH, image.Rectangle{}), false},
		{"N6 cut short", "cut short", "", clean[:len(clean)/2], false},
		{"N7 extra chunk (caBX)", "", "extra PNG data [caBX]", withChunk(clean, "caBX", []byte("c2pa")), true},
		{"N8 palette", "colour is palette", "", encode(t, pal), false},
		{"N9 16-bit", "RGBA 16-bit", "", encode(t, deep), false},
	}
	for _, c := range cases {
		r := analyzePicture(c.pic)
		if r.OK != c.ok || (c.problem != "" && !has(r.Problems, c.problem)) || (c.warning != "" && !has(r.Warnings, c.warning)) {
			t.Errorf("%s: ok=%v problems=%q warnings=%q", c.id, r.OK, r.Problems, r.Warnings)
		}
	}
	// N2: nothing or bad base64 in the request.
	for _, p := range []string{"", "@@not base64@@"} {
		if a := previewOp(p); a.Error != "no picture received" {
			t.Errorf("N2 %q: %+v", p, a)
		}
	}
}

// E1..E6 edges.
func TestPreviewEdges(t *testing.T) {
	warn := func(box image.Rectangle) []string { return analyzePicture(heroPNG(t, heroW, heroH, box)).Warnings }
	// E1: the car touches the frame edge (under it, or on the left).
	if w := warn(image.Rect(24, 58, 353, heroH)); !has(w, "touches the edge") {
		t.Errorf("E1 bottom: %q", w)
	}
	if w := warn(image.Rect(0, 58, 353, 223)); !has(w, "touches the edge") {
		t.Errorf("E1 left: %q", w)
	}
	// E2: text gap = 121 + top - 110. top 29 -> 40 px: fine; top 28 -> 39 px: warns.
	if w := warn(image.Rect(24, 29, 353, 223)); has(w, "18.2 km/h") {
		t.Errorf("E2 40 px: %q", w)
	}
	if w := warn(image.Rect(24, 28, 353, 223)); !has(w, "only 39 px under") {
		t.Errorf("E2 39 px: %q", w)
	}
	// E3: frame centre is 188.5. Box 48..368 -> centre 208.5 (+20): fine. Box 49..369 -> +20.5: warns.
	if w := warn(image.Rect(48, 58, 369, 223)); has(w, "of centre") {
		t.Errorf("E3 +20: %q", w)
	}
	if w := warn(image.Rect(49, 58, 370, 223)); !has(w, "20.5 px right of centre") {
		t.Errorf("E3 +20.5: %q", w)
	}
	// E4: alpha threshold: 9 counts as car, 8 does not.
	img := image.NewNRGBA(image.Rect(0, 0, heroW, heroH))
	img.SetNRGBA(100, 100, color.NRGBA{0, 0, 0, 255})
	img.SetNRGBA(200, 150, color.NRGBA{0, 0, 0, 9})
	img.SetNRGBA(300, 200, color.NRGBA{0, 0, 0, 8})
	if c := analyzePicture(encode(t, img)).Car; c.Right != 200 || c.Bottom != 150 {
		t.Errorf("E4: %+v", *c)
	}
	// E5: bytes after IEND are listed.
	if r := analyzePicture(append(heroPNG(t, heroW, heroH, carBoxRect), "junk"...)); !has(r.Chunks, "+4 bytes after IEND") {
		t.Errorf("E5: %v", r.Chunks)
	}
	// E6: a request bigger than one PNG fits: 3 MB of base64 is under the request cap, and a 1x1 PNG still measures.
	if maxRequest < 3<<20 {
		t.Errorf("E6: request cap %d too small for a picture", maxRequest)
	}
	one := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	one.SetNRGBA(0, 0, color.NRGBA{1, 2, 3, 200})
	if r := analyzePicture(encode(t, one)); r.OK || r.Car == nil || r.Car.Width != 1 || !has(r.Problems, "size is 1x1") {
		t.Errorf("E6 1x1: %+v", r)
	}
}
