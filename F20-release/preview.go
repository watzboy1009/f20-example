package main

// My Vehicle picture preview (step 6, UI only). The owner loads a nbt-hero.png made on this computer; the page
// draws it on a simulated My Vehicle tile and this file checks the PNG and measures how the car sits in the frame.
// Nothing is sent to the car: the operation needs no connection and works the same with --simulate.

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
)

// The My Vehicle picture on the F20 (hero_myvehicle_F20/id6hero_f20.png): 378x243, 8-bit RGBA, only IHDR/IDAT/IEND.
const (
	heroW = 378
	heroH = 243
	// Simulated tile body (below the red title) is 378x364; the picture sits at its bottom, so its top is at y=121.
	tileBodyH   = 364
	heroTop     = tileBodyH - heroH
	textBottom  = 110 // bottom of the "18.2 km/h" line in tile-body pixels (measured on Tobi's photo, approximate)
	alphaSeen   = 8   // alpha above this counts as car (or shadow)
	alphaSolid  = 128 // alpha above this counts as solid car body
	minTextGap  = 40  // warn when the car top comes closer than this to the "18.2 km/h" line (factory: 64)
	maxOffset   = 20  // warn when the car centre is further than this from the frame centre
	factoryCarW = 376 // car width in the factory F20 picture (measured on the backup, alpha > 8)
	factoryCarH = 189
)

type carBox struct {
	Left         int     `json:"left"`
	Top          int     `json:"top"`
	Right        int     `json:"right"`  // inclusive
	Bottom       int     `json:"bottom"` // inclusive
	Width        int     `json:"width"`
	Height       int     `json:"height"`
	WidthPct     float64 `json:"width_pct"`     // of the 378 px frame
	FactoryPct   float64 `json:"factory_pct"`   // of the factory car width (376 px)
	GapTop       int     `json:"gap_top"`       // free rows above the car inside the frame
	GapBottom    int     `json:"gap_bottom"`    // free rows under the car
	GapLeft      int     `json:"gap_left"`      // free columns left of the car
	GapRight     int     `json:"gap_right"`     // free columns right of the car
	CenterOffset float64 `json:"center_offset"` // car centre minus frame centre, px (+ = right)
	TextGap      int     `json:"text_gap"`      // rows between the "18.2 km/h" line and the car top (approximate)
	SolidBottom  int     `json:"solid_bottom"`  // lowest row of solid car body (alpha > 128), shadow excluded
	GapBody      int     `json:"gap_body"`      // free rows under the solid car body (the soft shadow may reach lower)
}

type pictureReport struct {
	OK          bool     `json:"ok"` // false when the picture cannot be used as is
	Width       int      `json:"width"`
	Height      int      `json:"height"`
	BitDepth    int      `json:"bit_depth"`
	ColorType   string   `json:"color_type"`
	Chunks      []string `json:"chunks"`
	Bytes       int      `json:"bytes"`
	Transparent bool     `json:"transparent"` // some pixels have alpha < 255
	Car         *carBox  `json:"car,omitempty"`
	Problems    []string `json:"problems"` // must fix before using on the car
	Warnings    []string `json:"warnings"` // worth a look
}

var colorTypes = map[byte]string{0: "grey", 2: "RGB", 3: "palette", 4: "grey+alpha", 6: "RGBA"}

// pngChunks walks the chunk list without decoding pixels.
func pngChunks(b []byte) (w, h, depth int, ctype byte, chunks []string, err error) {
	if len(b) < 33 || !bytes.Equal(b[:8], []byte("\x89PNG\r\n\x1a\n")) {
		return 0, 0, 0, 0, nil, errors.New("not a PNG file")
	}
	for i := 8; i < len(b); {
		if i+12 > len(b) {
			return 0, 0, 0, 0, nil, errors.New("PNG is cut short")
		}
		n := int(binary.BigEndian.Uint32(b[i:]))
		if n < 0 || i+12+n > len(b) {
			return 0, 0, 0, 0, nil, errors.New("PNG chunk is cut short")
		}
		t := string(b[i+4 : i+8])
		if len(chunks) == 0 {
			if t != "IHDR" || n != 13 {
				return 0, 0, 0, 0, nil, errors.New("PNG does not start with IHDR")
			}
			w = int(binary.BigEndian.Uint32(b[i+8:]))
			h = int(binary.BigEndian.Uint32(b[i+12:]))
			depth, ctype = int(b[i+16]), b[i+17]
		}
		if len(chunks) == 0 || chunks[len(chunks)-1] != t {
			chunks = append(chunks, t)
		}
		i += 12 + n
		if t == "IEND" {
			if i != len(b) {
				chunks = append(chunks, fmt.Sprintf("+%d bytes after IEND", len(b)-i))
			}
			break
		}
	}
	return w, h, depth, ctype, chunks, nil
}

// analyzePicture checks a candidate nbt-hero.png and measures the car in it.
func analyzePicture(b []byte) pictureReport {
	r := pictureReport{Bytes: len(b), Problems: []string{}, Warnings: []string{}, Chunks: []string{}}
	w, h, depth, ctype, chunks, err := pngChunks(b)
	if err != nil {
		r.Problems = append(r.Problems, err.Error())
		return r
	}
	r.Width, r.Height, r.BitDepth, r.Chunks = w, h, depth, chunks
	r.ColorType = colorTypes[ctype]
	if r.ColorType == "" {
		r.ColorType = fmt.Sprintf("type %d", ctype)
	}
	if w != heroW || h != heroH {
		r.Problems = append(r.Problems, fmt.Sprintf("size is %dx%d, My Vehicle needs %dx%d", w, h, heroW, heroH))
	}
	if ctype != 6 || depth != 8 {
		r.Problems = append(r.Problems, fmt.Sprintf("colour is %s %d-bit, My Vehicle needs RGBA 8-bit", r.ColorType, depth))
	}
	var extra []string
	for _, c := range chunks {
		if c != "IHDR" && c != "IDAT" && c != "IEND" {
			extra = append(extra, c)
		}
	}
	if len(extra) > 0 {
		r.Warnings = append(r.Warnings, fmt.Sprintf("extra PNG data %v: the factory picture has only IHDR/IDAT/IEND; save it again as a clean PNG", extra))
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		r.Problems = append(r.Problems, "cannot read the picture: "+err.Error())
		return r
	}
	r.Car = measureCar(img, &r)
	if r.Car == nil {
		r.Problems = append(r.Problems, "the picture is empty (fully transparent)")
	}
	r.OK = len(r.Problems) == 0
	return r
}

func measureCar(img image.Image, r *pictureReport) *carBox {
	bd := img.Bounds()
	left, top, right, bottom, solid := bd.Dx(), bd.Dy(), -1, -1, -1
	for y := 0; y < bd.Dy(); y++ {
		for x := 0; x < bd.Dx(); x++ {
			_, _, _, a := img.At(bd.Min.X+x, bd.Min.Y+y).RGBA()
			a >>= 8
			if a < 255 {
				r.Transparent = true
			}
			if a > alphaSeen {
				left, right = min(left, x), max(right, x)
				top, bottom = min(top, y), max(bottom, y)
			}
			if a > alphaSolid {
				solid = max(solid, y)
			}
		}
	}
	if !r.Transparent {
		r.Warnings = append(r.Warnings, "no transparent pixels: the tile background will not show around the car")
	}
	if right < 0 {
		return nil
	}
	W, H := bd.Dx(), bd.Dy()
	c := &carBox{Left: left, Top: top, Right: right, Bottom: bottom, Width: right - left + 1, Height: bottom - top + 1,
		GapTop: top, GapBottom: H - 1 - bottom, GapLeft: left, GapRight: W - 1 - right, SolidBottom: solid}
	c.WidthPct = round1(100 * float64(c.Width) / float64(W))
	c.FactoryPct = round1(100 * float64(c.Width) / factoryCarW)
	c.CenterOffset = round1(float64(left+right)/2 - float64(W-1)/2)
	c.TextGap = heroTop + top - textBottom
	c.GapBody = H - 1 - solid
	if solid < 0 {
		c.GapBody = H
	}
	if W == heroW && H == heroH {
		if c.GapLeft == 0 || c.GapRight == 0 || c.GapBottom == 0 {
			r.Warnings = append(r.Warnings, "the car touches the edge of the frame: it will look cut off")
		}
		if c.TextGap < minTextGap {
			r.Warnings = append(r.Warnings, fmt.Sprintf("the car top is only %d px under the \"18.2 km/h\" line (approximate): it may look crowded", c.TextGap))
		}
		if math.Abs(c.CenterOffset) > maxOffset {
			side := "right"
			if c.CenterOffset < 0 {
				side = "left"
			}
			r.Warnings = append(r.Warnings, fmt.Sprintf("the car is %g px %s of centre", math.Abs(c.CenterOffset), side))
		}
	}
	return c
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }

// previewOp answers the "picture-preview" operation. pic is the PNG as base64 (the page reads the file locally).
func previewOp(pic string) answer {
	b, err := base64.StdEncoding.DecodeString(pic)
	if err != nil || len(b) == 0 {
		return answer{Error: "no picture received"}
	}
	r := analyzePicture(b)
	return answer{Picture: &r}
}
