package main

// F20 Tools installer: one program for Windows or macOS. It serves a page on 127.0.0.1 (random path)
// and opens it in the browser. Structure follows the iDriveDeck desktop installer (MIT).
//   f20-installer              open the page
//   f20-installer --no-browser print the URL only
//   f20-installer --simulate   try everything against a simulated car kept in memory (no network, no car)

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page []byte

// installerVersion is the F20 Tools release; build-release.sh sets it with -ldflags "-X main.installerVersion=...".
var installerVersion = "1.0.1.11"

// maxRequest caps one request: a picture-preview carries a PNG as base64 (the My Vehicle picture is about 100 KB).
const maxRequest = 4 << 20

type request struct {
	Local       string   `json:"local"`
	Head        string   `json:"head"`
	Password    string   `json:"password"`
	Fingerprint string   `json:"fingerprint"` // confirmed by the owner after "connect"
	Operation   string   `json:"operation"`   // discover | connect | addons-check | addons-apply | find-picture | background-read | carplay-check | coding-modules | coding-read | picture-preview
	Features    []string `json:"features"`    // addons-apply: the ticked add-ons, e.g. ["hello","restart"]; none = original
	Gateway     string   `json:"gateway"`     // coding-*: the ENET gateway (HSFZ port 6801)
	Module      int      `json:"module"`      // coding-read: module address 0x00..0x7F
	Picture     string   `json:"picture"`     // picture-preview: the PNG as base64 (read on this computer, never sent to the car)
}

type answer struct {
	Endpoints   []endpoint     `json:"endpoints,omitempty"`
	Fingerprint string         `json:"fingerprint,omitempty"`
	Result      *result        `json:"result,omitempty"`
	Scan        *scanResult    `json:"scan,omitempty"`
	CarPlay     *carPlayReport `json:"carplay,omitempty"`
	Addons      *addonsReport  `json:"addons,omitempty"`
	Coding      *codingReport  `json:"coding,omitempty"`
	Picture     *pictureReport `json:"picture,omitempty"`
	Background  *bgResult      `json:"background,omitempty"`
	Version     string         `json:"version,omitempty"`
	Error       string         `json:"error,omitempty"`
}

// sim is the simulated head unit used with --simulate (nil otherwise).
var sim *simCar

func handle(in request) answer {
	if in.Operation == "picture-preview" { // UI only: no car, same with --simulate
		return previewOp(in.Picture)
	}
	if sim != nil {
		return handleSim(in)
	}
	if in.Operation == "discover" {
		eps, err := discover()
		if err != nil {
			return answer{Error: err.Error()}
		}
		return answer{Endpoints: eps}
	}
	if a, ok := codingOp(in, ""); ok { // read only, over HSFZ: needs no SSH
		return a
	}
	if in.Fingerprint == "" { // first contact: only learn the fingerprint
		_, fp, err := sshConnect(in.Local, in.Head, in.Password, "")
		if fp == "" {
			return answer{Error: "could not reach SSH on " + in.Head + ": " + fmt.Sprint(err)}
		}
		return answer{Fingerprint: fp}
	}
	client, _, err := sshConnect(in.Local, in.Head, in.Password, in.Fingerprint)
	if err != nil {
		return answer{Error: "SSH failed: " + err.Error()}
	}
	defer client.Close()
	return run(sshCar{client}, in, "")
}

// run does one operation on a connected car (real or simulated). tag marks files saved on this computer.
func run(c headUnit, in request, tag string) answer {
	switch in.Operation {
	case "addons-check": // read only
		r := checkAddons(c)
		return answer{Addons: &r, Version: installerVersion}
	case "addons-apply":
		r := applyAddons(c, installerVersion, tag, in.Features)
		return answer{Result: &r}
	case "find-picture": // read only
		r, err := findCarPicture(c, tag)
		if err != nil {
			return answer{Error: err.Error()}
		}
		return answer{Scan: &r}
	case "background-read": // read only
		r, err := readBackground(c, tag)
		if err != nil {
			return answer{Error: err.Error()}
		}
		return answer{Background: &r}
	case "carplay-check": // read only
		r, err := checkCarPlay(c, tag)
		if err != nil {
			return answer{Error: err.Error()}
		}
		return answer{CarPlay: &r}
	}
	return answer{Error: "unknown operation"}
}

// codingOp runs the read-only Headunit reader (coding.go) for coding-modules / coding-read.
func codingOp(in request, tag string) (answer, bool) {
	switch in.Operation {
	case "coding-modules":
		return runCoding(in.Local, in.Gateway, -1, tag), true
	case "coding-read":
		return runCoding(in.Local, in.Gateway, in.Module, tag), true
	}
	return answer{}, false
}

// handleSim answers like handle, but against the in-memory car. No SSH, no ENET broadcast.
func handleSim(in request) answer {
	switch in.Operation {
	case "discover":
		return answer{Endpoints: []endpoint{{Gateway: "169.254.21.3", Head: "169.254.199.119", Local: "169.254.10.2"}}}
	case "connect":
		return answer{Fingerprint: simFingerprint}
	}
	if a, ok := codingOp(in, "SIMULATED-"); ok {
		if a.Coding != nil {
			a.Coding.Message = "[SIMULATED CAR, made-up modules and coding] " + a.Coding.Message
		}
		return a
	}
	if in.Fingerprint != simFingerprint {
		return answer{Error: "confirm the fingerprint first"}
	}
	a := run(sim, in, "SIMULATED-")
	switch {
	case a.Addons != nil:
		a.Addons.Notes = append(a.Addons.Notes, "SIMULATED CAR: "+appearanceButtons(sim))
	case a.Result != nil:
		a.Result.Message += " [SIMULATED CAR: " + appearanceButtons(sim) + "]"
	case a.Scan != nil:
		a.Scan.Message = "[SIMULATED CAR] " + a.Scan.Message
	case a.Background != nil:
		a.Background.Message = "[SIMULATED CAR] " + a.Background.Message
	case a.CarPlay != nil:
		a.CarPlay.Verdict = "[SIMULATED CAR] " + a.CarPlay.Verdict
	}
	return a
}

const simBanner = `<div style="background:#7a5a00;color:#fff;padding:8px 12px;border-radius:8px;margin:8px 0">` +
	`SIMULATION: this installer talks to a pretend car kept in memory. Nothing is sent to a real car.</div>`

func main() {
	noBrowser := flag.Bool("no-browser", false, "print the URL instead of opening the browser")
	simulate := flag.Bool("simulate", false, "use a simulated car in memory instead of a real one (for trying the installer)")
	flag.Parse()
	if *simulate {
		sim = newSimCar()
		addDemoPictures(sim)
		addDemoBackground(sim)
		addDemoCarPlay(sim)
		addDemoAppearance(sim)
		demo := newDemoGateway()
		demo.demoFlip = true
		dialGateway = demo.dial
		page = []byte(strings.Replace(string(page), "<!--SIMULATION-->", simBanner, 1))
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var secret [24]byte
	_, _ = rand.Read(secret[:])
	prefix := "/" + hex.EncodeToString(secret[:]) + "/"
	host := ln.Addr().String()
	origin := "http://" + host
	var busy sync.Mutex
	mux := http.NewServeMux()
	mux.HandleFunc(prefix, func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "invalid host", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src data: blob:")
		if r.Method == "GET" && r.URL.Path == prefix {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(page)
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != origin ||
			!strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(w, "invalid request", 403)
			return
		}
		if strings.TrimPrefix(r.URL.Path, prefix) == "quit" {
			time.AfterFunc(300*time.Millisecond, func() { os.Exit(0) })
			return
		}
		if !busy.TryLock() {
			_ = json.NewEncoder(w).Encode(answer{Error: "another operation is running"})
			return
		}
		defer busy.Unlock()
		var in request
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequest))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			_ = json.NewEncoder(w).Encode(answer{Error: "bad request"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(handle(in))
	})
	srv := http.Server{Handler: mux, ReadHeaderTimeout: 4 * time.Second, WriteTimeout: 20 * time.Minute}
	url := origin + prefix
	if sim != nil {
		fmt.Println("SIMULATION: no real car is used.")
	}
	fmt.Println("F20 Tools installer:", url)
	if !*noBrowser {
		switch runtime.GOOS {
		case "darwin":
			_ = exec.Command("/usr/bin/open", url).Start()
		case "windows":
			_ = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
		default:
			_ = exec.Command("xdg-open", url).Start()
		}
	}
	_ = srv.Serve(ln)
}
