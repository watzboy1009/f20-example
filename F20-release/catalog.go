package main

// Catalogs turn raw coding bytes into named settings. A catalog is one JSON file per CAFD, in evocode's
// format (https://github.com/FreZZZeR/evocode, Apache-2.0, see Licenses/evocode-LICENSE): parameters with
// datagroup, byte, mask, shift and value labels. Positions differ between CAFD ids and versions, so a catalog
// is used only for its own CAFD id, and a version mismatch is reported. Read only: nothing here is sent anywhere.
//
// Built in: catalogs/cafd_00001EF6.json, evocode's starter catalog (5 settings, CAFD 00001EF6 006.031.014).
// More: put cafd_<id>.json files in Downloads/F20Tools-catalogs.

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

//go:embed catalogs/*.json
var builtinCatalogs embed.FS

type catalogParam struct {
	Name      string            `json:"name"`
	Datagroup string            `json:"datagroup"`
	Byte      int               `json:"byte"`
	Mask      string            `json:"mask"`
	Shift     int               `json:"shift"`
	Default   *int              `json:"default"`
	Values    map[string]string `json:"values"`
}

type catalog struct {
	CAFD       string         `json:"cafd"`
	Version    string         `json:"version"`
	Parameters []catalogParam `json:"parameters"`
	source     string
}

type paramValue struct {
	Name    string `json:"name"`
	Value   string `json:"value"` // label, or the number when the catalog has no label for it
	Raw     int    `json:"raw"`
	Coord   string `json:"coord"` // 3000 byte 107 mask 80
	Default string `json:"default,omitempty"`
}

func parseCatalog(data []byte, source string) (catalog, error) {
	var c catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("%s: %v", source, err)
	}
	c.CAFD, c.source = strings.ToUpper(strings.TrimSpace(c.CAFD)), source
	if len(c.CAFD) != 8 {
		return c, fmt.Errorf("%s: cafd must be 8 hex digits", source)
	}
	return c, nil
}

// catalogDir is replaced by tests.
var catalogDir = func() string { return filepath.Join(downloadsDir(), "F20Tools-catalogs") }

func loadCatalogs() ([]catalog, []string) {
	var out []catalog
	var problems []string
	ents, _ := builtinCatalogs.ReadDir("catalogs")
	for _, e := range ents {
		b, _ := builtinCatalogs.ReadFile("catalogs/" + e.Name())
		if c, err := parseCatalog(b, "built-in "+e.Name()); err == nil {
			out = append(out, c)
		} else {
			problems = append(problems, err.Error())
		}
	}
	files, _ := filepath.Glob(filepath.Join(catalogDir(), "cafd_*.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err == nil {
			var c catalog
			if c, err = parseCatalog(b, f); err == nil {
				out = append(out, c)
				continue
			}
		}
		problems = append(problems, err.Error())
	}
	return out, problems
}

func parseNum(s string) (int, error) {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "b") {
		v, err := strconv.ParseInt(strings.TrimSuffix(s, "b"), 2, 32)
		return int(v), err
	}
	v, err := strconv.ParseInt(s, 0, 32)
	return int(v), err
}

// applyCatalogs names the settings of the module's CAFD that a catalog knows. The note says which catalog
// was used, or why none was.
func applyCatalogs(svk []svkEntry, blocks []codingBlock) ([]paramValue, string) {
	var cafds []svkEntry
	for _, e := range svk {
		if e.Class == "CAFD" {
			cafds = append(cafds, e)
		}
	}
	if len(cafds) == 0 {
		return nil, "no CAFD in the SVK, so no names (raw bytes only)"
	}
	mem := map[int][]byte{}
	for _, b := range blocks {
		did, _ := strconv.ParseInt(b.DID, 16, 32)
		var bytes []byte
		for _, h := range strings.Fields(b.Hex) {
			v, _ := strconv.ParseUint(h, 16, 8)
			bytes = append(bytes, byte(v))
		}
		mem[int(did)] = bytes
	}
	cats, problems := loadCatalogs()
	var out []paramValue
	var used []string
	for _, cafd := range cafds {
		for _, c := range cats {
			if c.CAFD != cafd.ID {
				continue
			}
			note := c.source
			if c.Version != cafd.Version {
				note += fmt.Sprintf(" (made for version %s, the car has %s: positions may differ, check before trusting)", c.Version, cafd.Version)
			}
			used = append(used, note)
			for _, p := range c.Parameters {
				dg, err1 := parseNum(p.Datagroup)
				mask, err2 := parseNum(p.Mask)
				if err1 != nil || err2 != nil || mask <= 0 || mask > 0xFF || p.Shift < 0 || p.Shift > 7 {
					continue
				}
				data := mem[dg]
				if p.Byte < 0 || p.Byte >= len(data) {
					continue
				}
				raw := (int(data[p.Byte]) & mask) >> p.Shift
				v := paramValue{Name: p.Name, Raw: raw, Value: strconv.Itoa(raw),
					Coord: fmt.Sprintf("%04X byte %d (0x%02X) mask %02X", dg, p.Byte, p.Byte, mask)}
				if l, ok := p.Values[strconv.Itoa(raw)]; ok {
					v.Value = l
				}
				if p.Default != nil {
					v.Default = strconv.Itoa(*p.Default)
					if l, ok := p.Values[v.Default]; ok {
						v.Default = l
					}
				}
				out = append(out, v)
			}
		}
	}
	var ids []string
	for _, c := range cafds {
		ids = append(ids, c.Name)
	}
	if len(used) == 0 {
		msg := "no catalog for " + strings.Join(ids, ", ") + " yet, so the settings are shown as raw bytes. " +
			"BMW does not publish which byte holds which setting; a catalog (cafd_<id>.json) in Downloads/F20Tools-catalogs adds names."
		if len(problems) > 0 {
			msg += " Catalog problems: " + strings.Join(problems, "; ")
		}
		return nil, msg
	}
	return out, fmt.Sprintf("%d settings named from %s", len(out), strings.Join(used, "; "))
}
