package main

// CarPlay checker: a READ-ONLY look at how CarPlay, Wi-Fi and Bluetooth are set up on the head unit.
// It changes nothing on the car. Every command it may run is in carPlayCommands; nothing else is sent.
// Paths come from the iDriveDeck desktop installer (MIT): /var/opt/conn/carplay/carplay.ini (CarPlay settings),
// /var/opt/hmi/data/rw/Plugins/CarPlayMenu (CarPlay Advanced), Plugins/WiredCarPlay (iDriveDeck wired CarPlay).
// FSC files are only counted and named: their contents (tied to the car's VIN) are never read.

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	cmdUname      = "uname -a"
	cmdFirmware   = "cat /opt/sys/etc/nbt_version.txt"
	cmdCarPlayIni = "cat /var/opt/conn/carplay/carplay.ini"
	cmdAdvanced   = "test -d /var/opt/hmi/data/rw/Plugins/CarPlayMenu"
	cmdWired      = "test -d /var/opt/hmi/data/ID5/Plugins/WiredCarPlay"
	cmdProcesses  = "pidin -f a"
	cmdInterfaces = "ifconfig -a"
	cmdFSC        = "find /var/opt -name '*.fsc' -o -name '*FSC*' -o -name '*fsc*'"
)

// The only commands the checker sends, in order.
var carPlayCommands = []string{cmdUname, cmdFirmware, cmdCarPlayIni, cmdAdvanced, cmdWired, cmdProcesses, cmdInterfaces, cmdFSC}

type carPlayReport struct {
	Firmware       string   `json:"firmware"`
	CarPlayConfig  bool     `json:"carplay_config"`  // carplay.ini exists
	ConfigSections []string `json:"config_sections"` // [Section] names in carplay.ini
	CarPlayProcs   []string `json:"carplay_processes"`
	BluetoothProcs []string `json:"bluetooth_processes"`
	WifiProcs      []string `json:"wifi_processes"`
	Interfaces     []string `json:"interfaces"` // network interface names (no addresses)
	FSCFiles       []string `json:"fsc_files"`  // names only
	Advanced       bool     `json:"carplay_advanced"`
	Wired          bool     `json:"wired_carplay"`
	Verdict        string   `json:"verdict"`
	Saved          string   `json:"saved"`
}

var (
	iniSection  = regexp.MustCompile(`(?m)^\s*\[([^\]\r\n]{1,64})\]`)
	ifaceName   = regexp.MustCompile(`(?m)^([A-Za-z][A-Za-z0-9_.-]{0,15}):\s`)
	carPlayWord = []string{"carplay", "airplay", "iap2", "iap", "mfi", "projection"}
	btWord      = []string{"bluetooth", "bt_", "btd", "bthost", "io-bluetooth"}
	wifiWord    = []string{"wifi", "wlan", "wpa_supplicant", "hostapd", "devnp-", "io-wifi"}
)

func matching(lines []string, words []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range lines {
		low := strings.ToLower(l)
		for _, w := range words {
			if strings.Contains(low, w) {
				f := strings.Fields(l)
				name := l
				if len(f) >= 2 {
					name = strings.Join(f[1:], " ") // pidin -f a: "pid  /path/arg ..."
				}
				if len(name) > 120 {
					name = name[:120]
				}
				if !seen[name] {
					seen[name] = true
					out = append(out, name)
				}
				break
			}
		}
	}
	return out
}

func checkCarPlay(c pictureCar, tag string) (carPlayReport, error) {
	var r carPlayReport
	var log bytes.Buffer
	run := func(cmd string) (string, error) {
		out, err := c.Run(cmd)
		fmt.Fprintf(&log, "$ %s\n", cmd)
		if err != nil {
			fmt.Fprintf(&log, "  (no result: %v)\n", err)
		}
		return out, err
	}
	if _, err := run(cmdUname); err != nil {
		return r, errors.New("could not run commands on the head unit: " + err.Error())
	}
	fw, _ := run(cmdFirmware)
	r.Firmware = strings.TrimSpace(fw)
	if ini, err := run(cmdCarPlayIni); err == nil {
		r.CarPlayConfig = true
		for _, m := range iniSection.FindAllStringSubmatch(ini, 50) {
			r.ConfigSections = append(r.ConfigSections, m[1])
		}
	}
	_, err := run(cmdAdvanced)
	r.Advanced = err == nil
	_, err = run(cmdWired)
	r.Wired = err == nil
	if ps, err := run(cmdProcesses); err == nil {
		lines := strings.Split(ps, "\n")
		r.CarPlayProcs = matching(lines, carPlayWord)
		r.BluetoothProcs = matching(lines, btWord)
		r.WifiProcs = matching(lines, wifiWord)
	}
	if ifc, err := run(cmdInterfaces); err == nil {
		for _, m := range ifaceName.FindAllStringSubmatch(ifc, 32) {
			r.Interfaces = append(r.Interfaces, m[1])
		}
	}
	if fsc, err := run(cmdFSC); err == nil {
		for _, l := range strings.Split(fsc, "\n") {
			if l = strings.TrimSpace(l); l != "" && len(r.FSCFiles) < 50 {
				r.FSCFiles = append(r.FSCFiles, l)
			}
		}
		sort.Strings(r.FSCFiles)
	}
	switch {
	case r.CarPlayConfig && len(r.CarPlayProcs) > 0:
		r.Verdict = "CarPlay looks active: its settings file exists and CarPlay processes are running."
	case r.CarPlayConfig:
		r.Verdict = "CarPlay settings exist, but no CarPlay process is running right now (connect the phone and check again)."
	default:
		r.Verdict = "No CarPlay settings file found: CarPlay does not look enabled on this head unit."
	}

	var rep bytes.Buffer
	fmt.Fprintf(&rep, "F20 Tools CarPlay check (read only), %s\n\n", now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&rep, "Firmware: %s\nVerdict: %s\n\n", r.Firmware, r.Verdict)
	fmt.Fprintf(&rep, "CarPlay settings (/var/opt/conn/carplay/carplay.ini): %v, sections: %s\n", r.CarPlayConfig, strings.Join(r.ConfigSections, ", "))
	fmt.Fprintf(&rep, "CarPlay Advanced installed: %v\niDriveDeck Wired CarPlay installed: %v\n", r.Advanced, r.Wired)
	fmt.Fprintf(&rep, "CarPlay processes: %s\nBluetooth processes: %s\nWi-Fi processes: %s\n", list(r.CarPlayProcs), list(r.BluetoothProcs), list(r.WifiProcs))
	fmt.Fprintf(&rep, "Network interfaces: %s\nFSC files (names only, contents not read): %s\n\n", list(r.Interfaces), list(r.FSCFiles))
	fmt.Fprintf(&rep, "Commands run (nothing on the car was changed):\n%s", log.String())
	r.Saved = filepath.Join(downloadsDir(), "F20Tools-carplay-check-"+tag+now().Format("20060102-150405")+".txt")
	if err := os.WriteFile(r.Saved, rep.Bytes(), 0644); err != nil {
		return r, errors.New("could not save the report: " + err.Error())
	}
	return r, nil
}

func list(s []string) string {
	if len(s) == 0 {
		return "none"
	}
	return strings.Join(s, "; ")
}
