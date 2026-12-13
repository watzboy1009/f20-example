package main

// Car picture finder: a READ-ONLY scan of the head unit's BMW interface files, to find which file is the car
// picture in My Vehicle (source/docs/Car picture plan.md, step 1). It never writes, moves or deletes anything on
// the car: it runs only `uname -a`, `cat /opt/sys/etc/nbt_version.txt`, `test -d <root>`, `find <root> -type f`
// and `cat <file>` for the candidate pictures, and saves what it found in a zip on this computer.

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Where BMW's interface files live (the first one that exists is scanned).
var scanRoots = []string{"/fs/sda0/opt/hmi/ID5/data/ro", "/opt/hmi/ID5/data/ro"}

var readOnlyPath = regexp.MustCompile(`^(/fs/sda0)?/opt/hmi/ID5/data/ro(/[A-Za-z0-9_.+-]+)*$`)

func checkReadOnlyPath(p string) error {
	if !readOnlyPath.MatchString(p) || strings.Contains(p, "/../") || strings.HasSuffix(p, "/..") {
		return fmt.Errorf("refusing unexpected path %q", p)
	}
	return nil
}

// pictureCar is all the finder needs: information commands and reading files below a scan root.
type pictureCar interface {
	Run(cmd string) (string, error)
	ReadSystemFile(path string) ([]byte, error)
}

const (
	maxCandidates     = 300
	maxCandidateBytes = 5 << 20
	maxTotalBytes     = 60 << 20
)

var pictureExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".bmp": true, ".tga": true, ".gif": true}
var pictureWords = []string{"car", "vehicle", "veh", "fzg", "auto", "model", "silhouette", "exterior", "body", "f20", "1er", "series"}

// isCandidate: an image whose path mentions the car (folder or file name).
func isCandidate(p string) bool {
	low := strings.ToLower(p)
	if !pictureExt[filepath.Ext(low)] {
		return false
	}
	for _, w := range pictureWords {
		if strings.Contains(low, w) {
			return true
		}
	}
	return false
}

type scanResult struct {
	Zip        string `json:"zip"`
	Root       string `json:"root"`
	Files      int    `json:"files"`
	Candidates int    `json:"candidates"`
	Copied     int    `json:"copied"`
	Message    string `json:"message"`
}

var downloadsDir = func() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	if d := filepath.Join(home, "Downloads"); dirExists(d) {
		return d
	}
	return home
}

func dirExists(p string) bool { st, err := os.Stat(p); return err == nil && st.IsDir() }

func findCarPicture(c pictureCar, tag string) (scanResult, error) {
	var r scanResult
	var report bytes.Buffer
	log := func(format string, a ...interface{}) { fmt.Fprintf(&report, format+"\n", a...) }
	log("F20 Tools car picture scan (read only), %s", now().Format("2006-01-02 15:04:05"))
	uname, err := c.Run("uname -a")
	if err != nil {
		return r, errors.New("could not run commands on the head unit: " + err.Error())
	}
	fw, _ := c.Run("cat /opt/sys/etc/nbt_version.txt")
	log("$ uname -a\n%s\n$ cat /opt/sys/etc/nbt_version.txt\n%s", strings.TrimSpace(uname), strings.TrimSpace(fw))
	for _, root := range scanRoots {
		if _, err := c.Run("test -d '" + root + "'"); err == nil {
			r.Root = root
			break
		}
		log("$ test -d '%s'  -> not there", root)
	}
	if r.Root == "" {
		return r, errors.New("BMW interface folder not found (tried " + strings.Join(scanRoots, ", ") + ")")
	}
	listing, err := c.Run("find '" + r.Root + "' -type f")
	if err != nil {
		return r, errors.New("find failed: " + err.Error())
	}
	log("$ find '%s' -type f", r.Root)
	var all, cands []string
	for _, line := range strings.Split(listing, "\n") {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		all = append(all, line)
		if isCandidate(line) && checkReadOnlyPath(line) == nil {
			cands = append(cands, line)
		}
	}
	sort.Strings(all)
	sort.Strings(cands)
	r.Files, r.Candidates = len(all), len(cands)
	log("%d files, %d candidate pictures (image files whose path mentions the car)", len(all), len(cands))

	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	add := func(name string, data []byte) error {
		w, err := z.Create(name)
		if err == nil {
			_, err = w.Write(data)
		}
		return err
	}
	if err := add("files-all.txt", []byte(strings.Join(all, "\n")+"\n")); err != nil {
		return r, err
	}
	var index bytes.Buffer
	total := 0
	for _, p := range cands {
		if r.Copied >= maxCandidates || total >= maxTotalBytes {
			log("stopped copying at %d files / %d bytes (limit)", r.Copied, total)
			break
		}
		log("$ cat '%s'", p)
		data, err := c.ReadSystemFile(p)
		if err != nil {
			fmt.Fprintf(&index, "%s\tread failed: %v\n", p, err)
			continue
		}
		if len(data) > maxCandidateBytes {
			fmt.Fprintf(&index, "%s\t%d bytes, too large, not copied\n", p, len(data))
			continue
		}
		name := "pictures/" + strings.ReplaceAll(strings.TrimPrefix(p, r.Root+"/"), "/", "__")
		if err := add(name, data); err != nil {
			return r, err
		}
		fmt.Fprintf(&index, "%s\t%d bytes\tsha256 %s\t%s\n", p, len(data), digest(data), name)
		r.Copied++
		total += len(data)
	}
	if err := add("candidates.txt", index.Bytes()); err != nil {
		return r, err
	}
	log("copied %d pictures, %d bytes. Nothing on the car was changed.", r.Copied, total)
	if err := add("report.txt", report.Bytes()); err != nil {
		return r, err
	}
	if err := z.Close(); err != nil {
		return r, err
	}
	r.Zip = filepath.Join(downloadsDir(), "F20Tools-car-picture-scan-"+tag+now().Format("20060102-150405")+".zip")
	if err := os.WriteFile(r.Zip, buf.Bytes(), 0644); err != nil {
		return r, errors.New("could not save the zip: " + err.Error())
	}
	r.Message = fmt.Sprintf("Read-only scan done: %d files, %d candidate pictures, %d copied. Saved %s. Nothing on the car was changed.",
		r.Files, r.Candidates, r.Copied, r.Zip)
	return r, nil
}

// ReadSystemFile reads one file below a scan root. Only `cat`.
func (c sshCar) ReadSystemFile(p string) ([]byte, error) {
	if err := checkReadOnlyPath(p); err != nil {
		return nil, err
	}
	return c.exec("cat '"+p+"'", nil)
}
