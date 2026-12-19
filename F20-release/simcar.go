package main

// simCar is a head unit kept in memory. The tests use it, and "--simulate" uses it so the whole installer
// can be tried on a PC without a car: nothing is sent over the network and nothing on any car changes.

import (
	"bytes"
	"embed"
	"errors"
	"image"
	"image/color"
	"image/png"
	"path"
	"regexp"
	"sort"
	"strings"
)

//go:embed simhost
var simHost embed.FS

type simCar struct {
	files      map[string][]byte
	dirs       map[string]bool
	modes      map[string]uint32
	uname      string
	screen     string
	corruptOn  string            // a file name whose upload gets one byte flipped
	failMoveTo string            // a Move whose target equals this fails
	unknown    []string          // commands the simulated car did not know (tests: nothing unexpected was run)
	ran        []string          // every command, in order
	outputs    map[string]string // fixed answers for read-only commands (CarPlay checker)
}

func newSimCar() *simCar {
	c := &simCar{files: map[string][]byte{}, dirs: map[string]bool{}, modes: map[string]uint32{},
		uname: "QNX hu-omap 6.5.0", screen: "screen 0: 1280x480"}
	for _, d := range []string{root, plugins, plugins + "/BoostDeck"} {
		c.dirs[d] = true
	}
	c.files[plugins+"/BoostDeck/BoostDeck.manifest"] = []byte("<id>115</id>")
	return c
}

func (c *simCar) Run(cmd string) (string, error) {
	c.ran = append(c.ran, cmd)
	if out, ok := c.outputs[cmd]; ok {
		return out, nil
	}
	switch {
	case strings.HasPrefix(cmd, "uname"):
		return c.uname, nil
	case strings.Contains(cmd, "LayerManagerControl"):
		return c.screen, nil
	case strings.Contains(cmd, "nbt_version"):
		return "NBTevo_N18032I", nil
	case strings.HasPrefix(cmd, "test -d "):
		if c.dirs[strings.Trim(strings.TrimPrefix(cmd, "test -d "), "'")] {
			return "", nil
		}
		return "", errors.New("no such folder")
	case strings.HasPrefix(cmd, "find '") && strings.HasSuffix(cmd, "' -type f"):
		dir := strings.TrimSuffix(strings.TrimPrefix(cmd, "find '"), "' -type f")
		var out []string
		for k := range c.files {
			if strings.HasPrefix(k, dir+"/") {
				out = append(out, k)
			}
		}
		sort.Strings(out)
		return strings.Join(out, "\n") + "\n", nil
	}
	c.unknown = append(c.unknown, cmd)
	return "", errors.New("unknown command")
}

// ReadSystemFile reads a BMW interface file (read only).
func (c *simCar) ReadSystemFile(p string) ([]byte, error) {
	if err := checkReadOnlyPath(p); err != nil {
		return nil, err
	}
	return c.ReadFile(p)
}

// addDemoPictures puts a few pretend BMW interface files on the simulated car.
func addDemoPictures(c *simCar) {
	base := "/fs/sda0/opt/hmi/ID5/data/ro/bmw/id6l"
	for _, d := range []string{"/fs/sda0", "/fs/sda0/opt", "/fs/sda0/opt/hmi", "/fs/sda0/opt/hmi/ID5", "/fs/sda0/opt/hmi/ID5/data",
		"/fs/sda0/opt/hmi/ID5/data/ro", "/fs/sda0/opt/hmi/ID5/data/ro/bmw", base, base + "/widgetasset", base + "/vehicle"} {
		c.dirs[d] = true
	}
	c.files[base+"/vehicle/car_exterior_f20.png"] = []byte("demo picture of an F20")
	c.files[base+"/vehicle/car_exterior_x5.png"] = []byte("demo picture of an X5")
	c.files[base+"/widgetasset/controller/scene.pbx"] = []byte("demo scene")
	c.files[base+"/widgetasset/icons/phone.png"] = []byte("demo icon")
}
func (c *simCar) ReadFile(p string) ([]byte, error) {
	d, ok := c.files[p]
	if !ok {
		return nil, errors.New("no such file")
	}
	return append([]byte{}, d...), nil
}
func (c *simCar) WriteFile(p string, data []byte, mode uint32) error {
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
func (c *simCar) Exists(p string) bool { _, f := c.files[p]; return f || c.dirs[p] }
func (c *simCar) Mkdir(p string) error {
	if c.Exists(p) || !c.dirs[path.Dir(p)] {
		return errors.New("mkdir failed")
	}
	c.dirs[p] = true
	return nil
}
func (c *simCar) Rmdir(p string) error {
	for k := range c.files {
		if strings.HasPrefix(k, p+"/") {
			return errors.New("not empty")
		}
	}
	delete(c.dirs, p)
	return nil
}
func (c *simCar) Move(from, to string) error {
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
	if d, ok := c.files[from]; ok { // a single file
		c.files[to], c.modes[to] = d, c.modes[from]
		delete(c.files, from)
		delete(c.modes, from)
	}
	for k, v := range c.files {
		if strings.HasPrefix(k, from+"/") {
			c.files[to+strings.TrimPrefix(k, from)] = v
			c.modes[to+strings.TrimPrefix(k, from)] = c.modes[k]
			delete(c.files, k)
		}
	}
	return nil
}
func (c *simCar) List(dir string) ([]string, error) {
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
func (c *simCar) RemoveTree(p string) error {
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

// ---------------------------------------------------------------- --simulate

// simFingerprint is what the simulated head unit shows instead of a real SSH host key.
const simFingerprint = "SHA256:SIMULATED-CAR-nothing-is-sent-to-a-real-car"

// addDemoCarPlay makes the simulated car look like one with wireless CarPlay, Wi-Fi and Bluetooth running.
func addDemoCarPlay(c *simCar) {
	c.outputs = map[string]string{
		cmdFirmware:   "NBTevo_N18092L\n",
		cmdCarPlayIni: "[General]\nEnabled=1\n[Audio]\nFormatSupport=Format:AAC;\n[Wireless]\nEnabled=1\n",
		cmdProcesses: "     pid Arguments\n       1 procnto-instr\n  4100 /opt/conn/bin/carplay_server -c /var/opt/conn/carplay/carplay.ini\n" +
			"  4101 /opt/conn/bin/iap2d\n  4200 io-bluetooth -d omap\n  4300 wpa_supplicant -i uap0\n  4301 io-pkt-v6-hc -d devnp-wifi.so\n",
		cmdInterfaces: "lo0: flags=8049<UP,LOOPBACK,RUNNING,MULTICAST> mtu 33192\n\tinet 127.0.0.1 netmask 0xff000000\n" +
			"en5: flags=8843<UP,BROADCAST,RUNNING,SIMPLEX,MULTICAST> mtu 1500\n\tinet 169.254.199.119 netmask 0xffff0000\n" +
			"uap0: flags=8843<UP,BROADCAST,RUNNING,SIMPLEX,MULTICAST> mtu 1500\n\tinet 192.168.100.1 netmask 0xffffff00\n",
		cmdFSC: "/var/opt/sys/fsc/demo_0x8F.fsc\n",
	}
}

// addDemoAppearance installs iDriveDeck's "iDrive Appearance" (the v0.7.20 package files, MIT) on the simulated car.
func addDemoAppearance(c *simCar) {
	c.dirs[hostDir] = true
	for _, n := range []string{hostApp + ".manifest", hostApp + ".xml", hostApp + "_ALL_Images.zip"} {
		data, err := simHost.ReadFile("simhost/" + n)
		if err != nil {
			panic(err)
		}
		c.files[hostDir+"/"+n] = data
	}
	c.files[hostDir+"/lib"+hostApp+".so"] = []byte("demo libDeckAppearance.so")
}

// appearanceButtons says which buttons My Vehicle > iDrive Appearance page 100 (and the F20 Tools page, when it is
// there) would show on the simulated car.
func appearanceButtons(c car) string {
	data, err := c.ReadFile(hostXML)
	if err != nil {
		return "My Vehicle has no " + hostTitle + " entry"
	}
	out := "My Vehicle > " + hostTitle + " shows: " + strings.Join(pageButtons(string(data), page100Open), ", ")
	if f20 := pageButtons(string(data), f20PageOpen); f20 != nil {
		out += "; F20 Tools page shows: " + strings.Join(f20, ", ")
	}
	return out
}

var f20PageOpen = regexp.MustCompile(`<hmiState\s+id="142"[\s>]`)

func pageButtons(doc string, open *regexp.Regexp) []string {
	i := open.FindStringIndex(doc)
	if i == nil {
		return nil
	}
	page := doc[i[0]:]
	page = page[:strings.Index(page, "</hmiState>")]
	var names []string
	for _, m := range buttonText.FindAllStringSubmatch(page, -1) {
		if strings.Contains(m[0], `id="450" action="145"`) {
			m[1] += " (asks first)" // opens the "Restart iDrive?" page instead of restarting at once
		}
		names = append(names, m[1])
	}
	return names
}

var buttonText = regexp.MustCompile(`<button [^>]*text="([^"]+)"`)


// addDemoBackground puts a pretend iDrive background scene on the simulated car: small generated PNGs (a sky
// gradient with alpha, a glow ring) and fake scene, mesh and shader files, for bmw, bmwm and the A-Z list.
func addDemoBackground(c *simCar) {
	ro := "/fs/sda0/opt/hmi/ID5/data/ro"
	for _, d := range []string{"/fs/sda0", "/fs/sda0/opt", "/fs/sda0/opt/hmi", "/fs/sda0/opt/hmi/ID5", "/fs/sda0/opt/hmi/ID5/data", ro} {
		c.dirs[d] = true
	}
	sky := demoPNG(256, 128, func(x, y int) color.NRGBA { return color.NRGBA{uint8(20 + y/2), uint8(40 + y/2), uint8(110 + y/2), 255} })
	glow := demoPNG(96, 96, func(x, y int) color.NRGBA {
		dx, dy := x-48, y-48
		d := dx*dx + dy*dy
		if d > 47*47 {
			return color.NRGBA{}
		}
		return color.NRGBA{255, 160, 40, uint8(255 - d*255/(47*47))}
	})
	for _, brand := range []string{"bmw", "bmwm"} {
		dir := ro + "/" + brand + "/id6l/widgetasset/background"
		c.dirs[dir] = true
		c.files[dir+"/bitmaps/c0cfda1da407a286tex_sky_bitmap.png"] = sky
		c.files[dir+"/bitmaps/43cd2c3a9e3cfb08tex_glow_bitmap.png"] = glow
		c.files[dir+"/scene.pbx"] = []byte("demo scene CO_SKY_TOP CO_SKY_BOTTOM CO_GLOW")
		c.files[dir+"/widget.pbw"] = []byte("demo widget")
		c.files[dir+"/meshes/9F6BB6507F3959A1skyShape.rsvi"] = []byte("demo mesh")
		c.files[dir+"/shaders/mat_sky.frag.shd"] = []byte("demo shader " + brand)
	}
	c.dirs[ro+"/bmw/id6l/widgetasset/backgroundAZList"] = true
	c.files[ro+"/bmwm/id6l/widgetasset/background/bitmaps/a96e81d033ba5de7tex_sky1_bitmap.png"] = sky
	c.files[ro+"/bmw/id6l/widgetasset/backgroundAZList/bitmaps/demo_az_bitmap.png"] = glow
	c.files[ro+"/bmw/id6l/widgetasset/backgroundAZList/scene.pbx"] = []byte("demo az scene")
}

func demoPNG(w, h int, at func(x, y int) color.NRGBA) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, at(x, y))
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}
