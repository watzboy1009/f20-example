package main

// Background reader (v1.0.1.11): a READ-ONLY copy of the files that draw the iDrive 6 background, to this computer.
// iDrive's background is a 3D scene (sky, floor, glow and line textures, meshes, shaders), not one picture, so this
// step first finds out what is there: it saves the files, measures every PNG and makes a contact sheet.
// It never writes, moves or deletes anything on the car. It runs only `uname -a`, `cat /opt/sys/etc/nbt_version.txt`,
// `test -d <folder>`, `find <folder> -type f` and `cat <file>` below the BMW interface folder (source/docs/Background reader plan.md).

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The scene folders, relative to the BMW interface root (first scanRoots entry that exists).
var backgroundDirs = []string{
	"bmw/id6l/widgetasset/background",
	"bmwm/id6l/widgetasset/background",
	"bmw/id6l/widgetasset/backgroundAZList",
}

const (
	bgMaxFileBytes  = 5 << 20
	bgMaxTotalBytes = 20 << 20
	bgCell          = 256 // contact sheet: one PNG per 256x256 cell
	bgColumns       = 4
)

// carFilesDir is where files read from the car are saved on this computer: Downloads\BMW\F20-car-files.
var carFilesDir = func() string { return filepath.Join(downloadsDir(), "BMW", "F20-car-files") }

type bgResult struct {
	Dir     string `json:"dir"`
	Files   int    `json:"files"`
	Bytes   int    `json:"bytes"`
	Pngs    int    `json:"pngs"`
	Skipped int    `json:"skipped"`
	Report  string `json:"report"`
	Preview string `json:"preview,omitempty"`
	Message string `json:"message"`
}

type bgFile struct {
	Path   string // below the interface root, e.g. bmw/id6l/widgetasset/background/bitmaps/x.png
	Data   []byte
	Sum    string
	Format string // for a PNG: "256x128 NRGBA"
	Image  image.Image
}

// readBackground reads the scene folders. c needs only information commands and ReadSystemFile.
func readBackground(c pictureCar, tag string) (bgResult, error) {
	var r bgResult
	var report bytes.Buffer
	log := func(format string, a ...interface{}) { fmt.Fprintf(&report, format+"\n", a...) }
	log("F20 Tools background reader (read only), %s", now().Format("2006-01-02 15:04:05"))
	uname, err := c.Run("uname -a")
	if err != nil {
		return r, errors.New("could not run commands on the head unit: " + err.Error())
	}
	fw, _ := c.Run("cat /opt/sys/etc/nbt_version.txt")
	log("$ uname -a\n%s\n$ cat /opt/sys/etc/nbt_version.txt\n%s", strings.TrimSpace(uname), strings.TrimSpace(fw))
	rootDir := ""
	for _, d := range scanRoots {
		if _, err := c.Run("test -d '" + d + "'"); err == nil {
			rootDir = d
			break
		}
		log("$ test -d '%s'  -> not there", d)
	}
	if rootDir == "" {
		return r, errors.New("BMW interface folder not found (tried " + strings.Join(scanRoots, ", ") + ")")
	}

	var files []*bgFile
	total := 0
	for _, rel := range backgroundDirs {
		dir := rootDir + "/" + rel
		if checkReadOnlyPath(dir) != nil {
			continue
		}
		if _, err := c.Run("test -d '" + dir + "'"); err != nil {
			log("$ test -d '%s'  -> not there (skipped)", dir)
			continue
		}
		listing, err := c.Run("find '" + dir + "' -type f")
		if err != nil {
			log("$ find '%s' -type f  -> failed: %v", dir, err)
			r.Skipped++
			continue
		}
		log("$ find '%s' -type f", dir)
		var names []string
		for _, line := range strings.Split(listing, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				names = append(names, line)
			}
		}
		sort.Strings(names)
		for _, p := range names {
			if checkReadOnlyPath(p) != nil || !strings.HasPrefix(p, rootDir+"/") {
				log("skipped %q: unexpected path", p)
				r.Skipped++
				continue
			}
			if total >= bgMaxTotalBytes {
				log("skipped %s: total limit %d bytes reached", p, bgMaxTotalBytes)
				r.Skipped++
				continue
			}
			log("$ cat '%s'", p)
			data, err := c.ReadSystemFile(p)
			if err != nil {
				log("  read failed: %v", err)
				r.Skipped++
				continue
			}
			if len(data) > bgMaxFileBytes {
				log("  %d bytes, too large, not saved", len(data))
				r.Skipped++
				continue
			}
			f := &bgFile{Path: strings.TrimPrefix(p, rootDir+"/"), Data: data, Sum: digest(data)}
			if strings.EqualFold(filepath.Ext(p), ".png") {
				f.describePNG()
			}
			files = append(files, f)
			total += len(data)
		}
	}
	if len(files) == 0 {
		return r, errors.New("none of the background folders were found on the car")
	}

	out, err := newBackgroundDir(tag)
	if err != nil {
		return r, err
	}
	r.Dir = out
	for _, f := range files {
		dst := filepath.Join(out, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return r, errors.New("could not create a folder on this computer: " + err.Error())
		}
		if err := os.WriteFile(dst, f.Data, 0o644); err != nil {
			return r, errors.New("could not save " + f.Path + ": " + err.Error())
		}
		r.Files++
		r.Bytes += len(f.Data)
		if f.Image != nil {
			r.Pngs++
		}
	}
	log("saved %d files, %d bytes, to %s. Nothing on the car was changed.", r.Files, r.Bytes, out)

	rep := backgroundReport(files, report.String())
	r.Report = filepath.Join(out, "background-report.txt")
	if err := os.WriteFile(r.Report, []byte(rep), 0o644); err != nil {
		return r, errors.New("could not save the report: " + err.Error())
	}
	if sheet := contactSheet(files); sheet != nil {
		var buf bytes.Buffer
		if png.Encode(&buf, sheet) == nil {
			r.Preview = filepath.Join(out, "background-preview.png")
			if err := os.WriteFile(r.Preview, buf.Bytes(), 0o644); err != nil {
				return r, errors.New("could not save the preview: " + err.Error())
			}
		}
	}
	r.Message = fmt.Sprintf("Read-only copy done: %d files (%d PNG), %d skipped. Saved in %s. Nothing on the car was changed.",
		r.Files, r.Pngs, r.Skipped, r.Dir)
	return r, nil
}

// newBackgroundDir makes carFilesDir()/background-<tag><time>; a second read in the same second gets -2, -3...
func newBackgroundDir(tag string) (string, error) {
	base := carFilesDir()
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", errors.New("could not create " + base + ": " + err.Error())
	}
	name := "background-" + tag + now().Format("20060102-150405")
	for i := 1; i < 100; i++ {
		d := filepath.Join(base, name)
		if i > 1 {
			d = fmt.Sprintf("%s-%d", d, i)
		}
		if err := os.Mkdir(d, 0o755); err == nil {
			return d, nil
		}
	}
	return "", errors.New("could not make a new folder in " + base)
}

func (f *bgFile) describePNG() {
	img, err := png.Decode(bytes.NewReader(f.Data))
	if err != nil {
		f.Format = "PNG that this program cannot decode (" + err.Error() + ")"
		return
	}
	b := img.Bounds()
	f.Image = img
	f.Format = fmt.Sprintf("%dx%d %s", b.Dx(), b.Dy(), modelName(img.ColorModel()))
}

func modelName(m color.Model) string {
	switch m {
	case color.RGBAModel, color.NRGBAModel:
		return "RGBA (has alpha)"
	case color.RGBA64Model, color.NRGBA64Model:
		return "RGBA 16-bit (has alpha)"
	case color.GrayModel:
		return "gray"
	case color.Gray16Model:
		return "gray 16-bit"
	case color.AlphaModel:
		return "alpha only"
	}
	return "palette or other"
}

var colourName = regexp.MustCompile(`CO_[A-Za-z0-9_]+`)

func backgroundReport(files []*bgFile, commands string) string {
	var b strings.Builder
	b.WriteString(commands)
	b.WriteString("\n== Files (path, bytes, sha256, PNG size)\n")
	for _, f := range files {
		fmt.Fprintf(&b, "%s\t%d bytes\tsha256 %s", f.Path, len(f.Data), f.Sum)
		if f.Format != "" {
			b.WriteString("\t" + f.Format)
		}
		b.WriteString("\n")
	}
	for _, f := range files {
		if strings.HasSuffix(f.Path, "/scene.pbx") {
			names := colourName.FindAllString(string(f.Data), -1)
			sort.Strings(names)
			fmt.Fprintf(&b, "\n== Colour names in %s: %s\n", f.Path, strings.Join(dedupe(names), ", "))
		}
	}
	b.WriteString("\n== bmw/id6l compared with bmwm/id6l (same file name and sha256 = same)\n")
	b.WriteString(compareBrands(files))
	b.WriteString("\n== Contact sheet order (background-preview.png, left to right, top to bottom)\n")
	n := 0
	for _, f := range files {
		if f.Image != nil {
			n++
			fmt.Fprintf(&b, "%d. %s\n", n, f.Path)
		}
	}
	if n == 0 {
		b.WriteString("(no PNG)\n")
	}
	return b.String()
}

func dedupe(s []string) []string {
	var out []string
	for i, v := range s {
		if i == 0 || v != s[i-1] {
			out = append(out, v)
		}
	}
	return out
}

// compareBrands lists the background files of the BMW theme against the BMW M theme by file name (below the folder).
func compareBrands(files []*bgFile) string {
	const a, m = "bmw/id6l/widgetasset/background/", "bmwm/id6l/widgetasset/background/"
	sa, sm := map[string]string{}, map[string]string{}
	for _, f := range files {
		switch {
		case strings.HasPrefix(f.Path, a):
			sa[strings.TrimPrefix(f.Path, a)] = f.Sum
		case strings.HasPrefix(f.Path, m):
			sm[strings.TrimPrefix(f.Path, m)] = f.Sum
		}
	}
	if len(sa) == 0 || len(sm) == 0 {
		return "(only one of the two folders was read)\n"
	}
	seen := map[string]bool{}
	var names []string
	for k := range sa {
		seen[k] = true
		names = append(names, k)
	}
	for k := range sm {
		if !seen[k] {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	var b strings.Builder
	for _, k := range names {
		switch {
		case sa[k] == "":
			fmt.Fprintf(&b, "only in bmwm: %s\n", k)
		case sm[k] == "":
			fmt.Fprintf(&b, "only in bmw:  %s\n", k)
		case sa[k] == sm[k]:
			fmt.Fprintf(&b, "same:         %s\n", k)
		default:
			fmt.Fprintf(&b, "different:    %s\n", k)
		}
	}
	return b.String()
}

// contactSheet puts every decoded PNG on a checkerboard (so transparency shows), scaled down to fit one cell.
func contactSheet(files []*bgFile) image.Image {
	var imgs []image.Image
	for _, f := range files {
		if f.Image != nil {
			imgs = append(imgs, f.Image)
		}
	}
	if len(imgs) == 0 {
		return nil
	}
	cols := bgColumns
	if len(imgs) < cols {
		cols = len(imgs)
	}
	rows := (len(imgs) + cols - 1) / cols
	sheet := image.NewNRGBA(image.Rect(0, 0, cols*bgCell, rows*bgCell))
	for i, img := range imgs {
		cx, cy := (i%cols)*bgCell, (i/cols)*bgCell
		cell := image.Rect(cx, cy, cx+bgCell, cy+bgCell)
		for y := cell.Min.Y; y < cell.Max.Y; y++ {
			for x := cell.Min.X; x < cell.Max.X; x++ {
				v := uint8(0x55)
				if ((x-cx)/16+(y-cy)/16)%2 == 0 {
					v = 0x77
				}
				sheet.SetNRGBA(x, y, color.NRGBA{v, v, v, 255})
			}
		}
		b := img.Bounds()
		w, h := b.Dx(), b.Dy()
		if w == 0 || h == 0 {
			continue
		}
		dw, dh := w, h
		if w > bgCell-8 || h > bgCell-8 {
			if w >= h {
				dw, dh = bgCell-8, h*(bgCell-8)/w
			} else {
				dw, dh = w*(bgCell-8)/h, bgCell-8
			}
			if dh < 1 {
				dh = 1
			}
			if dw < 1 {
				dw = 1
			}
		}
		small := image.NewNRGBA(image.Rect(0, 0, dw, dh))
		for y := 0; y < dh; y++ {
			for x := 0; x < dw; x++ {
				small.Set(x, y, img.At(b.Min.X+x*w/dw, b.Min.Y+y*h/dh))
			}
		}
		ox, oy := cx+(bgCell-dw)/2, cy+(bgCell-dh)/2
		draw.Draw(sheet, image.Rect(ox, oy, ox+dw, oy+dh), small, image.Point{}, draw.Over)
	}
	return sheet
}
