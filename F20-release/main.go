package main

// F20 Tools installer: one program for Windows or macOS. It serves a page on 127.0.0.1 (random path)
// and opens it in the browser. Structure follows the iDriveDeck desktop installer (MIT).
//   f20-installer              open the page
//   f20-installer --no-browser print the URL only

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
	Local       string `json:"local"`
	Head        string `json:"head"`
	Password    string `json:"password"`
	Fingerprint string `json:"fingerprint"` // confirmed by the owner after "check"
	Operation   string `json:"operation"`   // check | install | uninstall
}

type answer struct {
	Endpoints   []endpoint `json:"endpoints,omitempty"`
	Fingerprint string     `json:"fingerprint,omitempty"`
	Report      *report    `json:"report,omitempty"`
	Result      *result    `json:"result,omitempty"`
	Version     string     `json:"version,omitempty"`
	Error       string     `json:"error,omitempty"`
}

func handle(in request, p payload, perr error) answer {
	if perr != nil {
		return answer{Error: perr.Error()}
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
		r := install(c, p)
		return answer{Result: &r}
	case "uninstall":
		r := uninstall(c)
		return answer{Result: &r}
	}
	return answer{Error: "unknown operation"}
}

func main() {
	noBrowser := flag.Bool("no-browser", false, "print the URL instead of opening the browser")
	flag.Parse()
	p, perr := loadPayload(bundled)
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
