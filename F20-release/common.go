package main

// Shared by the installer steps: where things live on the head unit, and small helpers.
// (v1.0.1.5: the F20 Tools plugin is no longer installed by this program; Hello BMW and Restart iDrive are
// iDriveDeck add-ons, see addons.go. The plugin installer is kept in git at tag v1.0.1.3.)

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"time"
)

const (
	root    = "/var/opt/hmi/data/ID5"
	plugins = root + "/Plugins"
	backups = root + "/PluginBackups"
)

var connectorID = regexp.MustCompile(`<id>\s*(\d+)\s*</id>`)

func digest(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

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

// headUnit is everything the installer steps use: file operations (remote.go) and read-only system reads.
type headUnit interface {
	car
	ReadSystemFile(path string) ([]byte, error)
}
