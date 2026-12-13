package main

// Check, install and uninstall F20 Tools on an NBT Evo head unit. Same safety steps as the iDriveDeck
// desktop installer (MIT, see Licenses/iDriveDeck-LICENSE): framework hashes must match, connector must be
// free, files are staged outside Plugins and read back byte for byte, the old folder is kept as a backup,
// a lock folder stops two installs at once, and any failure puts the old folder back.
// It never restarts iDrive: the owner holds the volume knob afterwards.

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	root      = "/var/opt/hmi/data/ID5"
	plugins   = root + "/Plugins"
	backups   = root + "/PluginBackups"
	lockPath  = root + "/F20Tools-install-lock"
	appName   = "F20Tools"
	connector = "141"
	libDir    = "/opt/hmi/ID5/lib/"
)

//go:embed payload
var bundled embed.FS

// Files every F20 Tools payload must have, and which of them are programs.
// payload/F20Tools/ holds the parts shared by every choice; payload/variants/<choice>/ holds the page
// (F20Tools.xml + images) for each choice of features, made by make_f20tools.py --variants.
var required = []string{"F20Tools", "f20-restart-qnx", "F20Tools.manifest"}
var pageFiles = []string{"F20Tools.xml", "F20Tools_ALL_Images.zip"}
var executables = map[string]bool{"F20Tools": true, "f20-restart-qnx": true}

// The features the owner can tick, in tile order, and the file only that feature needs.
var features = []string{"restart", "hello"}
var featureFiles = map[string][]string{"restart": {"f20-restart-qnx"}}

// Names the owner sees.
var featureNames = map[string]string{"restart": "Restart iDrive", "hello": "Hello BMW"}

// Written into the plugin folder so the next check shows what is installed.
const featuresFile = "features.json"

type installedInfo struct {
	Version  string   `json:"version"`
	Features []string `json:"features"`
}

// build.json, written by stage-payload.py: the framework pair the payload was built against.
type buildInfo struct {
	Version string `json:"version"`
	App     string `json:"app"`
	Core    string `json:"core"`
	Effects bool   `json:"effects"`
}

type payloadFile struct {
	name string
	data []byte
	mode uint32
}

type payload struct {
	info     buildInfo
	files    []payloadFile            // shared parts (payload/F20Tools)
	variants map[string][]payloadFile // page for each choice, by variantKey
}

// variantKey turns a choice into its folder name, e.g. "restart+hello". It refuses an empty choice,
// an unknown feature and a feature named twice.
func variantKey(chosen []string) (string, error) {
	seen := map[string]bool{}
	for _, f := range chosen {
		known := false
		for _, k := range features {
			known = known || f == k
		}
		if !known {
			return "", fmt.Errorf("unknown feature %q", f)
		}
		if seen[f] {
			return "", fmt.Errorf("feature %q chosen twice", f)
		}
		seen[f] = true
	}
	var key []string
	for _, f := range features {
		if seen[f] {
			key = append(key, f)
		}
	}
	if len(key) == 0 {
		return "", errors.New("choose at least one feature (to remove everything, use Uninstall)")
	}
	return strings.Join(key, "+"), nil
}

// filesFor is exactly what goes into the plugin folder for this choice.
func (p payload) filesFor(chosen []string) ([]payloadFile, []string, error) {
	key, err := variantKey(chosen)
	if err != nil {
		return nil, nil, err
	}
	picked := strings.Split(key, "+")
	skip := map[string]bool{}
	for f, names := range featureFiles {
		if !strings.Contains("+"+key+"+", "+"+f+"+") {
			for _, n := range names {
				skip[n] = true
			}
		}
	}
	var out []payloadFile
	for _, f := range p.files {
		if !skip[f.name] {
			out = append(out, f)
		}
	}
	out = append(out, p.variants[key]...)
	info, _ := json.Marshal(installedInfo{Version: p.info.Version, Features: picked})
	out = append(out, payloadFile{featuresFile, append(info, '\n'), 0644})
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out, picked, nil
}

func readFlat(fsys fs.FS, dir string) ([]payloadFile, map[string]bool, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, nil, fmt.Errorf("%s is missing", dir)
	}
	var files []payloadFile
	have := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() {
			return nil, nil, fmt.Errorf("unexpected folder in payload: %s/%s", dir, e.Name())
		}
		data, err := fs.ReadFile(fsys, dir+"/"+e.Name())
		if err != nil {
			return nil, nil, err
		}
		mode := uint32(0644)
		if executables[e.Name()] {
			mode = 0755
		}
		files = append(files, payloadFile{e.Name(), data, mode})
		have[e.Name()] = true
	}
	return files, have, nil
}

func loadPayload(fsys fs.FS) (payload, error) {
	var p payload
	raw, err := fs.ReadFile(fsys, "payload/build.json")
	if err != nil {
		return p, errors.New("this installer has no F20 Tools payload; run stage-payload.py and build again")
	}
	if err := json.Unmarshal(raw, &p.info); err != nil || len(p.info.App) != 64 || len(p.info.Core) != 64 {
		return p, errors.New("payload/build.json is invalid")
	}
	files, have, err := readFlat(fsys, "payload/"+appName)
	if err != nil {
		return p, err
	}
	for _, name := range required {
		if !have[name] {
			return p, fmt.Errorf("payload is missing %s", name)
		}
	}
	for name := range have {
		if !executables[name] && name != "F20Tools.manifest" {
			return p, fmt.Errorf("unexpected file in payload/F20Tools: %s", name)
		}
	}
	p.files = files
	sort.Slice(p.files, func(i, j int) bool { return p.files[i].name < p.files[j].name })
	p.variants = map[string][]payloadFile{}
	for n := 1; n < 1<<len(features); n++ {
		var chosen []string
		for i, f := range features {
			if n>>i&1 == 1 {
				chosen = append(chosen, f)
			}
		}
		key, _ := variantKey(chosen)
		vf, vhave, err := readFlat(fsys, "payload/variants/"+key)
		if err != nil {
			return p, err
		}
		if len(vf) != len(pageFiles) || !vhave[pageFiles[0]] || !vhave[pageFiles[1]] {
			return p, fmt.Errorf("payload/variants/%s must hold exactly %s", key, strings.Join(pageFiles, " and "))
		}
		p.variants[key] = vf
	}
	return p, nil
}

func digest(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// ---------------------------------------------------------------- check

type report struct {
	Firmware  string `json:"firmware"`
	Screen    string `json:"screen"`
	AppHash   string `json:"app_hash"`
	CoreHash  string `json:"core_hash"`
	Installed bool   `json:"installed"`
	// What the car has now (empty if not installed, or installed by an installer older than v1.0.1),
	// and what this installer can install.
	InstalledVersion  string   `json:"installed_version,omitempty"`
	InstalledFeatures []string `json:"installed_features"`
	Features          []string `json:"features"`
	Ready             bool     `json:"ready"`
	Problems          []string `json:"problems"`
	Notes             []string `json:"notes"`
	Fingerprint       string   `json:"fingerprint,omitempty"`
}

var connectorID = regexp.MustCompile(`<id>\s*(\d+)\s*</id>`)
var screenSize = regexp.MustCompile(`(\d{3,4})\s*[x,]\s*(\d{3,4})`)

// check reads only. It never changes the car.
func check(c car, p payload) report {
	var r report
	fw, _ := c.Run("cat /opt/sys/etc/nbt_version.txt")
	r.Firmware = strings.TrimSpace(fw)
	uname, err := c.Run("uname -a")
	if err != nil {
		r.Problems = append(r.Problems, "could not run commands on the head unit: "+err.Error())
		return r
	}
	if strings.Contains(uname, "hu-jacinto") {
		r.Problems = append(r.Problems, "this is a split-node unit (hu-jacinto); F20 Tools does not support it yet")
		return r
	}
	if out, err := c.Run("/opt/sys/bin/LayerManagerControl get screen 0"); err == nil {
		if m := screenSize.FindStringSubmatch(out); m != nil {
			r.Screen = m[1] + "x" + m[2]
		}
	}
	if r.Screen != "1280x480" {
		r.Notes = append(r.Notes, fmt.Sprintf("screen is %q; the F20 Tools layout is made for 1280x480", r.Screen))
	}
	app, err1 := c.ReadFile(libDir + "libAppFramework.A.so")
	core, err2 := c.ReadFile(libDir + "libCoreFramework.A.so")
	if err1 != nil || err2 != nil || len(app) == 0 || len(core) == 0 {
		r.Problems = append(r.Problems, "could not read the two framework libraries")
		return r
	}
	r.AppHash, r.CoreHash = digest(app), digest(core)
	if r.AppHash != p.info.App || r.CoreHash != p.info.Core {
		r.Problems = append(r.Problems, "framework hashes differ from the ones F20 Tools was built against; build it for this firmware first")
	}
	if c.Exists(lockPath) {
		r.Problems = append(r.Problems, "an earlier F20 Tools install did not finish (lock folder exists): "+lockPath)
	}
	r.Features = features
	r.Installed = c.Exists(plugins + "/" + appName)
	if r.Installed {
		var in installedInfo
		if raw, err := c.ReadFile(plugins + "/" + appName + "/" + featuresFile); err == nil && json.Unmarshal(raw, &in) == nil {
			r.InstalledVersion, r.InstalledFeatures = in.Version, in.Features
		} else {
			r.Notes = append(r.Notes, "F20 Tools is installed, but without a feature list (older installer); installing replaces it")
		}
	}
	if owner, err := connectorOwner(c); err != nil {
		r.Problems = append(r.Problems, "could not read the Plugins folder: "+err.Error())
	} else if owner != "" {
		r.Problems = append(r.Problems, "connector "+connector+" is already used by "+owner)
	}
	r.Ready = len(r.Problems) == 0
	return r
}

// connectorOwner returns the other app whose manifest uses our connector ID, or "".
func connectorOwner(c car) (string, error) {
	if !c.Exists(plugins) {
		return "", nil
	}
	apps, err := c.List(plugins)
	if err != nil {
		return "", err
	}
	for _, app := range apps {
		if app == appName || checkPath(plugins+"/"+app) != nil {
			continue
		}
		files, err := c.List(plugins + "/" + app)
		if err != nil {
			continue
		}
		for _, f := range files {
			if !strings.HasSuffix(f, ".manifest") {
				continue
			}
			data, err := c.ReadFile(plugins + "/" + app + "/" + f)
			if err != nil {
				continue
			}
			for _, m := range connectorID.FindAllSubmatch(data, -1) {
				if string(m[1]) == connector {
					return app, nil
				}
			}
		}
	}
	return "", nil
}

// ---------------------------------------------------------------- install

type result struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
	Backup  string `json:"backup,omitempty"`
}

func nonce() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

var now = time.Now

func backupPath(c car) (string, error) {
	if !c.Exists(backups) {
		if err := c.Mkdir(backups); err != nil {
			return "", err
		}
	}
	base := backups + "/" + appName + "-" + now().Format("20060102-150405")
	path := base
	for i := 2; c.Exists(path); i++ {
		path = fmt.Sprintf("%s-%d", base, i)
	}
	return path, nil
}

// readBack compares every file in dir with what was sent.
func readBack(c car, dir string, files []payloadFile) error {
	for _, f := range files {
		got, err := c.ReadFile(dir + "/" + f.name)
		if err != nil || !bytes.Equal(got, f.data) {
			return fmt.Errorf("%s/%s did not read back correctly", dir, f.name)
		}
	}
	return nil
}

// install puts exactly the chosen features on the car. Installing with fewer features than before
// is how one feature is removed: the whole folder is replaced (old one kept as a backup).
func install(c car, p payload, chosen []string) (res result) {
	files, picked, err := p.filesFor(chosen)
	if err != nil {
		return result{Message: "Not installed: " + err.Error()}
	}
	if r := check(c, p); !r.Ready {
		return result{Message: "Not installed: " + strings.Join(r.Problems, "; ")}
	}
	if err := c.Mkdir(lockPath); err != nil {
		return result{Message: "Not installed: could not take the install lock"}
	}
	tx := root + "/F20Tools-tx-" + nonce()
	stage := tx + "/new-" + appName
	live := plugins + "/" + appName
	published, backup := false, ""
	defer func() {
		if !res.OK {
			// Put things back as they were: new folder out, old folder in.
			if published {
				_ = c.Move(live, stage)
			}
			if backup != "" && !c.Exists(live) {
				if c.Move(backup, live) != nil {
					res.Message += fmt.Sprintf(". Restoring the old version failed: it is in %s", backup)
				}
			}
		}
		if c.Exists(tx) {
			_ = c.RemoveTree(tx)
		}
		_ = c.Rmdir(lockPath)
	}()
	if err := c.Mkdir(tx); err != nil {
		return result{Message: "Not installed: could not create the staging folder"}
	}
	if err := c.Mkdir(stage); err != nil {
		return result{Message: "Not installed: could not create the staging folder"}
	}
	for _, f := range files {
		if err := c.WriteFile(stage+"/"+f.name, f.data, f.mode); err != nil {
			return result{Message: "Not installed: upload of " + f.name + " failed"}
		}
	}
	if err := readBack(c, stage, files); err != nil {
		return result{Message: "Not installed: " + err.Error()}
	}
	if !c.Exists(plugins) {
		if err := c.Mkdir(plugins); err != nil {
			return result{Message: "Not installed: could not create the Plugins folder"}
		}
	}
	if c.Exists(live) {
		path, err := backupPath(c)
		if err != nil {
			return result{Message: "Not installed: could not create the backup folder"}
		}
		if err := c.Move(live, path); err != nil {
			return result{Message: "Not installed: could not back up the installed version"}
		}
		backup = path
	}
	if err := c.Move(stage, live); err != nil {
		return result{Message: "Not installed: could not move F20 Tools into Plugins", Backup: backup}
	}
	published = true
	if err := readBack(c, live, files); err != nil {
		return result{Message: "Not installed: " + err.Error(), Backup: backup}
	}
	var shown []string
	for _, f := range picked {
		shown = append(shown, featureNames[f])
	}
	msg := "F20 Tools " + p.info.Version + " installed with " + strings.Join(shown, " + ") + ". Park, then hold the volume knob until iDrive restarts."
	if backup != "" {
		msg += " The previous version is in " + backup + "."
	}
	return result{OK: true, Message: msg, Backup: backup}
}

// ---------------------------------------------------------------- uninstall

func uninstall(c car) result {
	live := plugins + "/" + appName
	if !c.Exists(live) {
		return result{Message: "F20 Tools is not installed."}
	}
	if err := c.Mkdir(lockPath); err != nil {
		return result{Message: "Not removed: could not take the install lock"}
	}
	defer c.Rmdir(lockPath)
	path, err := backupPath(c)
	if err != nil {
		return result{Message: "Not removed: could not create the backup folder"}
	}
	if err := c.Move(live, path); err != nil {
		return result{Message: "Not removed: could not move the folder"}
	}
	return result{OK: true, Backup: path,
		Message: "F20 Tools moved to " + path + ". Hold the volume knob to restart iDrive; move the folder back to restore it."}
}
