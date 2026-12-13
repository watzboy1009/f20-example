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
var required = []string{"F20Tools", "f20-restart-qnx", "F20Tools.manifest", "F20Tools.xml", "F20Tools_ALL_Images.zip"}
var executables = map[string]bool{"F20Tools": true, "f20-restart-qnx": true, "f20-effects-qnx": true}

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
	info  buildInfo
	files []payloadFile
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
	entries, err := fs.ReadDir(fsys, "payload/"+appName)
	if err != nil {
		return p, errors.New("payload/F20Tools is missing")
	}
	have := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() {
			return p, fmt.Errorf("unexpected folder in payload: %s", e.Name())
		}
		data, err := fs.ReadFile(fsys, "payload/"+appName+"/"+e.Name())
		if err != nil {
			return p, err
		}
		mode := uint32(0644)
		if executables[e.Name()] {
			mode = 0755
		}
		p.files = append(p.files, payloadFile{e.Name(), data, mode})
		have[e.Name()] = true
	}
	for _, name := range required {
		if !have[name] {
			return p, fmt.Errorf("payload is missing %s", name)
		}
	}
	sort.Slice(p.files, func(i, j int) bool { return p.files[i].name < p.files[j].name })
	return p, nil
}

func digest(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// ---------------------------------------------------------------- check

type report struct {
	Firmware    string   `json:"firmware"`
	Screen      string   `json:"screen"`
	AppHash     string   `json:"app_hash"`
	CoreHash    string   `json:"core_hash"`
	Installed   bool     `json:"installed"`
	Ready       bool     `json:"ready"`
	Problems    []string `json:"problems"`
	Notes       []string `json:"notes"`
	Fingerprint string   `json:"fingerprint,omitempty"`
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
	r.Installed = c.Exists(plugins + "/" + appName)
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

// readBack compares every file in dir with the payload.
func readBack(c car, dir string, p payload) error {
	for _, f := range p.files {
		got, err := c.ReadFile(dir + "/" + f.name)
		if err != nil || !bytes.Equal(got, f.data) {
			return fmt.Errorf("%s/%s did not read back correctly", dir, f.name)
		}
	}
	return nil
}

func install(c car, p payload) (res result) {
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
	for _, f := range p.files {
		if err := c.WriteFile(stage+"/"+f.name, f.data, f.mode); err != nil {
			return result{Message: "Not installed: upload of " + f.name + " failed"}
		}
	}
	if err := readBack(c, stage, p); err != nil {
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
	if err := readBack(c, live, p); err != nil {
		return result{Message: "Not installed: " + err.Error(), Backup: backup}
	}
	msg := "F20 Tools " + p.info.Version + " installed. Park, then hold the volume knob until iDrive restarts."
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
