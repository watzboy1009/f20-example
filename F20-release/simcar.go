package main

// simCar is a head unit kept in memory. The tests use it, and "--simulate" uses it so the whole installer
// can be tried on a PC without a car: nothing is sent over the network and nothing on any car changes.

import (
	"encoding/json"
	"errors"
	"path"
	"sort"
	"strings"
)

var appLib, coreLib = []byte("app-framework"), []byte("core-framework")

type simCar struct {
	files      map[string][]byte
	dirs       map[string]bool
	modes      map[string]uint32
	uname      string
	screen     string
	corruptOn  string   // a file name whose upload gets one byte flipped
	failMoveTo string   // a Move whose target equals this fails
	unknown    []string // commands the simulated car did not know (tests: nothing unexpected was run)
}

func newSimCar() *simCar {
	c := &simCar{files: map[string][]byte{}, dirs: map[string]bool{}, modes: map[string]uint32{},
		uname: "QNX hu-omap 6.5.0", screen: "screen 0: 1280x480"}
	for _, d := range []string{root, plugins, plugins + "/BoostDeck"} {
		c.dirs[d] = true
	}
	c.files[libDir+"libAppFramework.A.so"] = appLib
	c.files[libDir+"libCoreFramework.A.so"] = coreLib
	c.files[plugins+"/BoostDeck/BoostDeck.manifest"] = []byte("<id>115</id>")
	return c
}

func (c *simCar) Run(cmd string) (string, error) {
	switch {
	case strings.HasPrefix(cmd, "uname"):
		return c.uname, nil
	case strings.Contains(cmd, "LayerManagerControl"):
		return c.screen, nil
	case strings.Contains(cmd, "nbt_version"):
		return "NBTevo_N18032I", nil
	case strings.HasPrefix(cmd, "test -d '") && strings.HasSuffix(cmd, "'"):
		if c.dirs[strings.TrimSuffix(strings.TrimPrefix(cmd, "test -d '"), "'")] {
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

// demoPayload stands in for the real F20 Tools build in --simulate: the same files and choices, with
// placeholder contents, built for the simulated car's framework pair.
func demoPayload(version string) payload {
	p := payload{info: buildInfo{Version: version, App: digest(appLib), Core: digest(coreLib)},
		variants: map[string][]payloadFile{}}
	for _, n := range required {
		mode := uint32(0644)
		if executables[n] {
			mode = 0755
		}
		p.files = append(p.files, payloadFile{n, []byte("demo " + n + " " + version), mode})
	}
	sort.Slice(p.files, func(i, j int) bool { return p.files[i].name < p.files[j].name })
	for _, key := range []string{"restart", "hello", "restart+hello"} {
		for _, n := range pageFiles {
			p.variants[key] = append(p.variants[key], payloadFile{n, []byte("demo " + n + " for " + key), 0644})
		}
	}
	return p
}

// myVehicleTiles says what My Vehicle > F20 Tools would show on the simulated car.
func myVehicleTiles(c car) string {
	raw, err := c.ReadFile(plugins + "/" + appName + "/" + featuresFile)
	if err != nil {
		return "My Vehicle has no F20 Tools entry"
	}
	var in installedInfo
	_ = json.Unmarshal(raw, &in)
	var tiles []string
	for _, f := range in.Features {
		tiles = append(tiles, featureNames[f])
	}
	return "My Vehicle > F20 Tools shows: " + strings.Join(tiles, ", ")
}
