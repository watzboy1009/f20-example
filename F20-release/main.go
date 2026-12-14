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

type request struct {
	Local       string   `json:"local"`
	Head        string   `json:"head"`
	Password    string   `json:"password"`
	Fingerprint string   `json:"fingerprint"` // confirmed by the owner after "check"
	Operation   string   `json:"operation"`   // check | install | uninstall
	Features    []string `json:"features"`    // install: the ticked features, e.g. ["restart","hello"]
}

type answer struct {
	Endpoints   []endpoint     `json:"endpoints,omitempty"`
	Fingerprint string         `json:"fingerprint,omitempty"`
	Report      *report        `json:"report,omitempty"`
	Result      *result        `json:"result,omitempty"`
	Scan        *scanResult    `json:"scan,omitempty"`
	CarPlay     *carPlayReport `json:"carplay,omitempty"`
	Version     string         `json:"version,omitempty"`
	Error       string         `json:"error,omitempty"`
}

// sim is the simulated head unit used with --simulate (nil otherwise).
var sim *simCar

func handle(in request, p payload, perr error) answer {
	// The read-only picture finder (and finding / connecting to the car) work without an F20 Tools payload.
	if perr != nil && in.Operation != "discover" && in.Operation != "connect" && in.Operation != "find-picture" && in.Operation != "carplay-check" {
		return answer{Error: perr.Error()}
	}
	if sim != nil {
		return handleSim(in, p)
	}
	if in.Operation == "discover" {
		eps, err := discover()
		if err != nil {
			return answer{Error: err.Error()}
		}
		return answer{Endpoints: eps}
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
	c := sshCar{client}
	switch in.Operation {
	case "check":
		r := check(c, p)
		return answer{Report: &r, Version: p.info.Version}
	case "install":
		r := install(c, p, in.Features)
		return answer{Result: &r}
	case "uninstall":
		r := uninstall(c)
		return answer{Result: &r}
	case "find-picture": // read only
		r, err := findCarPicture(c, "")
		if err != nil {
			return answer{Error: err.Error()}
		}
		return answer{Scan: &r}
	case "carplay-check": // read only
		r, err := checkCarPlay(c, "")
		if err != nil {
			return answer{Error: err.Error()}
		}
		return answer{CarPlay: &r}
	}
	return answer{Error: "unknown operation"}
}

// handleSim answers like handle, but against the in-memory car. No SSH, no ENET broadcast.
func handleSim(in request, p payload) answer {
	switch in.Operation {
	case "discover":
		return answer{Endpoints: []endpoint{{Gateway: "169.254.21.3", Head: "169.254.199.119", Local: "169.254.10.2"}}}
	case "connect":
		return answer{Fingerprint: simFingerprint}
	}
	if in.Fingerprint != simFingerprint {
		return answer{Error: "confirm the fingerprint first"}
	}
	switch in.Operation {
	case "check":
		r := check(sim, p)
		r.Notes = append(r.Notes, "SIMULATED CAR: "+myVehicleTiles(sim))
		return answer{Report: &r, Version: p.info.Version}
	case "install":
		r := install(sim, p, in.Features)
		r.Message += " [SIMULATED CAR: " + myVehicleTiles(sim) + "]"
		return answer{Result: &r}
	case "uninstall":
		r := uninstall(sim)
		r.Message += " [SIMULATED CAR: " + myVehicleTiles(sim) + "]"
		return answer{Result: &r}
	case "find-picture":
		r, err := findCarPicture(sim, "SIMULATED-")
		if err != nil {
			return answer{Error: err.Error()}
		}
		r.Message = "[SIMULATED CAR] " + r.Message
		return answer{Scan: &r}
	case "carplay-check":
		r, err := checkCarPlay(sim, "SIMULATED-")
		if err != nil {
			return answer{Error: err.Error()}
		}
		r.Verdict = "[SIMULATED CAR] " + r.Verdict
		return answer{CarPlay: &r}
	}
	return answer{Error: "unknown operation"}
}

const simBanner = `<div style="background:#7a5a00;color:#fff;padding:8px 12px;border-radius:8px;margin:8px 0">` +
	`SIMULATION: this installer talks to a pretend car kept in memory. Nothing is sent to a real car.</div>`

func main() {
	noBrowser := flag.Bool("no-browser", false, "print the URL instead of opening the browser")
	simulate := flag.Bool("simulate", false, "use a simulated car in memory instead of a real one (for trying the installer)")
	flag.Parse()
	p, perr := loadPayload(bundled)
	if *simulate {
		sim = newSimCar()
		addDemoPictures(sim)
		addDemoCarPlay(sim)
		p, perr = demoPayload("1.0.1.3 (simulated)"), nil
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
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'")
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
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			_ = json.NewEncoder(w).Encode(answer{Error: "bad request"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(handle(in, p, perr))
	})
	srv := http.Server{Handler: mux, ReadHeaderTimeout: 4 * time.Second, WriteTimeout: 5 * time.Minute}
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
