package main

// iDriveDeck add-ons (v1.0.1.5): Hello BMW and Restart iDrive (asks first) inside iDriveDeck's
// "iDrive Appearance" app. Needs no QNX build: the add-ons are only RHMI XML (+ two images for Hello BMW).
// iDriveDeck's plugin loads its XML and image zip through the BMW framework (manifest <DescFile> /
// <ImageDBFile>); its code only handles its own raAction ids, so pages reached with hmiActions need no code.
// iDriveDeck itself added its Exhaust Flap page this way (source/tools/merge_exhaust_flap_page.py, MIT).
//
//   Hello BMW       a "Hello BMW" button on page 100 opens a full page with a Close button.
//   Restart iDrive  iDrive Appearance's own "Restart iDrive" button (raAction 47, which runs
//                   deck-accent-qnx --restart) is pointed at a new "Restart iDrive?" page first.
//                   Only that page's "Restart now" button sends raAction 47. Cancel goes back.
//
// What changes on the car: Plugins/DeckAppearance/DeckAppearance.xml and, for Hello BMW,
// DeckAppearance_ALL_Images.zip. Nothing else (no .so, manifest or worker).
// Apply always starts from the ORIGINAL host files (the saved backup, or the live files with our exact
// parts cut out) and adds the ticked add-ons, so any tick combination gives the same files every time.
// Nothing ticked = put the original back. Before writing, the originals are saved on this computer
// (Downloads/F20Tools-backups/...) and on the car (PluginBackups/F20-addons-<time>/ with f20-addons.json).
// New files are uploaded under temporary names, read back, then swapped in; any failure puts the old ones back.
// Plans: source/docs/Hello BMW via iDriveDeck plan.md, source/docs/iDriveDeck add-ons plan.md.

import (
	"archive/zip"
	"bytes"
	"embed"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

//go:embed hostpage/59101.png hostpage/59102.png hostpage/59120.png
var hostArt embed.FS

const (
	hostApp       = "DeckAppearance"
	hostTitle     = "iDrive Appearance"
	hostConnector = "243"
	hostDir       = plugins + "/" + hostApp
	hostXML       = hostDir + "/" + hostApp + ".xml"
	hostZip       = hostDir + "/" + hostApp + "_ALL_Images.zip"
	hostManifest  = hostDir + "/" + hostApp + ".manifest"
	addonsLock    = root + "/F20Tools-addons-lock"
	oldHelloLock  = root + "/F20Tools-hello-lock" // v1.0.1.4
	addonsBackup  = "F20-addons-"
	addonsState   = "f20-addons.json"
	oldBackup     = "F20-hello-" // v1.0.1.4 backups: same record format, Hello BMW only
	oldState      = "f20-hello.json"
	paneWidth     = 700 // iDriveDeck's standard NBT Evo pane; the art is drawn for it
)

// An add-on is exact text put into the host XML. No XML comments are used as markers: none of iDriveDeck's
// XML files has one, and it is not known whether the head unit's parser accepts them. Each add-on is
// recognised by its signature, and cut out again by its exact text.
type addon struct {
	key, name string
	signature string // present in the host XML only when the add-on is there
	ids       idSet  // must all be free in the original host
	images    []int  // image files added to the host's image zip
	// retarget: an existing host line changed in place (from -> to). Empty for none.
	retargetFrom, retargetTo string
	parts                    func(c ctx) addonParts
	needs                    func(h hostInfo, doc string) []string // what the original host must have
	// legacy: no longer offered (cannot be ticked), but still recognised on the car so that Apply cuts it out
	// and puts the original back. Restart iDrive asks first is legacy since v1.0.1.7.
	legacy string
}

type idSet struct{ actions, models, states, components, images []int }

// ctx is what an add-on's text depends on: whether the host has the accent bar model, and which add-ons go in
// together (with the F20 Tools page, Hello BMW and Restart iDrive sit on that page instead of page 100).
type ctx struct{ accent, hello, restart, f20 bool }

func ctxFor(list []addon, accent bool) ctx {
	c := ctx{accent: accent}
	for _, a := range list {
		switch a.key {
		case "hello":
			c.hello = true
		case "restart":
			c.restart = true
		case "f20":
			c.f20 = true
		}
	}
	return c
}

// home is the page that Close / Cancel go back to: the F20 Tools page when it is there, else page 100.
func (c ctx) home() string {
	if c.f20 {
		return "142"
	}
	return "100"
}

// addonParts is the text inserted before each closing tag; "" = nothing there.
type addonParts struct{ actions, models, page100, states string }

// The add-ons in the order their parts go into the XML. This order is fixed so every Apply gives the same bytes.
var addons = []addon{helloAddon, restartAddon, f20Addon}

func addonByKey(k string) (addon, bool) {
	for _, a := range addons {
		if a.key == k {
			return a, true
		}
	}
	return addon{}, false
}

// ---------------------------------------------------------------- Hello BMW
// (F20 Tools' own page used hmiAction 41/43 and state 102: in iDrive Appearance those are accent buttons and
// the "iDriveDeck UI" page, so they are renumbered.)

// The Hello BMW button on page 100: the free slot next to "Restart iDrive".
var helloTile = rect{360, 241, 320, 54}

var helloAddon = addon{
	key: "hello", name: "Hello BMW",
	signature: `<button id="451" action="141" text="Hello BMW">`,
	ids: idSet{actions: []int{141, 143}, models: []int{200, 201}, states: []int{140},
		components: []int{451, 500, 510, 520, 65304}, images: []int{59101, 59120}},
	images: []int{59101, 59120},
	parts: func(x ctx) addonParts {
		a, c, s := "      ", "          ", "      "
		var p addonParts
		p.actions = block(a + `<hmiAction id="141" target="140" />` + "\n" + a + `<hmiAction id="143" target="` + x.home() + `" />` + "\n")
		p.models = block(a + `<imageIdModel id="200" imageId="59101" />` + "\n" + a + `<imageIdModel id="201" imageId="59120" />` + "\n")
		if !x.f20 { // with the F20 Tools page, its tile is on that page (f20Addon)
			p.page100 = block(helloButton(c, helloTile))
		}
		body := s + `<hmiState id="140" text="Hello BMW">` + "\n" + s + "  <components>\n"
		if x.accent {
			body += c + `<image id="65304" model="65300">` + "\n" + props(c+"  ", rect{0, 2, 700, 3}, true) + c + "</image>\n"
		}
		body += c + `<image id="500" model="200">` + "\n" + props(c+"  ", rect{0, 8, 700, 440}, true) + c + "</image>\n"
		body += c + `<image id="510" model="201">` + "\n" + props(c+"  ", rect{0, 100, 700, 160}, true) + c + "</image>\n"
		body += c + `<button id="520" action="143" text="Close">` + "\n" + props(c+"  ", rect{240, 330, 220, 56}, false) + c + "</button>\n"
		p.states = block(body + s + "  </components>\n" + s + "</hmiState>\n")
		return p
	},
	needs: func(h hostInfo, doc string) []string {
		for _, r := range h.page100 {
			if r.overlaps(helloTile) {
				return []string{fmt.Sprintf("the free slot on page 100 (x %d, y %d) is taken in this version of %s", helloTile.x, helloTile.y, hostTitle)}
			}
		}
		return nil
	},
}

func helloButton(indent string, r rect) string {
	return indent + `<button id="451" action="141" text="Hello BMW">` + "\n" + props(indent+"  ", r, false) + indent + "</button>\n"
}

// ---------------------------------------------------------------- Restart iDrive (asks first)

// restartFrom is iDrive Appearance's own Restart button: raAction 47 -> deck-accent-qnx --restart
// (sync() + sysmgr_reboot()). The add-on points it at the confirm page instead.
const (
	restartFrom = `<button id="450" action="47" text="Restart iDrive">`
	restartTo   = `<button id="450" action="145" text="Restart iDrive">`
)

var restartAddon = addon{
	key: "restart", name: "Restart iDrive asks first",
	legacy:       "removed in v1.0.1.7 (iDrive Appearance already has its own Restart iDrive button)",
	signature:    restartTo,
	ids:          idSet{actions: []int{145, 146}, states: []int{141}, components: []int{530, 531, 532, 533, 65305}},
	retargetFrom: restartFrom, retargetTo: restartTo,
	parts: func(x ctx) addonParts {
		a, c, s := "      ", "          ", "      "
		var p addonParts
		p.actions = block(a + `<hmiAction id="145" target="141" />` + "\n" + a + `<hmiAction id="146" target="` + x.home() + `" />` + "\n")
		body := s + `<hmiState id="141" text="Restart iDrive?">` + "\n" + s + "  <components>\n"
		if x.accent {
			body += c + `<image id="65305" model="65300">` + "\n" + props(c+"  ", rect{0, 2, 700, 3}, true) + c + "</image>\n"
		}
		body += c + `<label id="530" text="Park first. iDrive will restart.">` + "\n" + props(c+"  ", rect{20, 40, 660, 54}, false) + c + "</label>\n"
		// Cancel comes first, so the controller starts on it.
		body += c + `<button id="532" action="146" text="Cancel">` + "\n" + props(c+"  ", rect{20, 174, 320, 54}, false) + c + "</button>\n"
		body += c + `<button id="531" action="47" text="Restart now">` + "\n" + props(c+"  ", rect{360, 174, 320, 54}, false) + c + "</button>\n"
		body += c + `<label id="533" model="50">` + "\n" + props(c+"  ", rect{20, 330, 660, 42}, false) + c + "</label>\n"
		p.states = block(body + s + "  </components>\n" + s + "</hmiState>\n")
		return p
	},
	needs: func(h hostInfo, doc string) []string {
		var out []string
		if !h.actions[47] {
			out = append(out, hostTitle+" has no restart action (raAction 47) in this version")
		}
		if !h.models[50] {
			out = append(out, hostTitle+" has no status model 50 in this version")
		}
		if strings.Count(doc, restartFrom) != 1 {
			out = append(out, hostTitle+"'s Restart iDrive button is not the expected one ("+restartFrom+")")
		}
		return out
	},
}

// ---------------------------------------------------------------- F20 Tools page (v1.0.1.6)
// A "F20 Tools" button in the free slot of page 100 opens page 142: starry background with the title and version
// (image 59102), and tiles laid out like iDrive Appearance's own buttons (two columns of 320 x 54):
//   Hello BMW (if ticked) | Restart iDrive (if ticked, opens "Restart iDrive?")
//   Snow                  | Rain            (iDrive Appearance's own raActions 20 / 26: the same effect code
//                                            F20 Tools' snow.c was copied from)
//   "Car picture: coming later" (label) | Back
//   status line (model 50: what iDrive Appearance reports, e.g. snow on/off, restart refused)
// Meteor shower has no handler in iDriveDeck, so it needs the F20 plugin (QNX) and is not here.

var f20Rows = [3]int{70, 137, 204}

var f20Addon = addon{
	key: "f20", name: "F20 Tools page",
	signature: `<button id="452" action="147" text="F20 Tools">`,
	ids: idSet{actions: []int{147, 148}, models: []int{202}, states: []int{142},
		components: []int{452, 453, 454, 455, 456, 457, 458, 460, 65306}, images: []int{59102}},
	images: []int{59102},
	parts: func(x ctx) addonParts {
		a, c, s := "      ", "          ", "      "
		var p addonParts
		p.actions = block(a + `<hmiAction id="147" target="142" />` + "\n" + a + `<hmiAction id="148" target="100" />` + "\n")
		p.models = block(a + `<imageIdModel id="202" imageId="59102" />` + "\n")
		p.page100 = block(c + `<button id="452" action="147" text="F20 Tools">` + "\n" + props(c+"  ", helloTile, false) + c + "</button>\n")
		btn := func(id, action int, text string, r rect) string {
			return c + fmt.Sprintf(`<button id="%d" action="%d" text="%s">`, id, action, text) + "\n" + props(c+"  ", r, false) + c + "</button>\n"
		}
		left := func(row int) rect { return rect{20, f20Rows[row], 320, 54} }
		right := func(row int) rect { return rect{360, f20Rows[row], 320, 54} }
		body := s + `<hmiState id="142" text="F20 Tools">` + "\n" + s + "  <components>\n"
		if x.accent {
			body += c + `<image id="65306" model="65300">` + "\n" + props(c+"  ", rect{0, 2, 700, 3}, true) + c + "</image>\n"
		}
		body += c + `<image id="460" model="202">` + "\n" + props(c+"  ", rect{0, 8, 700, 440}, true) + c + "</image>\n"
		if x.hello {
			body += helloButton(c, left(0))
		}
		if x.restart {
			body += btn(453, 145, "Restart iDrive", right(0))
		}
		body += btn(454, 20, "Snow", left(1)) + btn(455, 26, "Rain", right(1))
		body += c + `<label id="456" text="Car picture: coming later">` + "\n" + props(c+"  ", left(2), false) + c + "</label>\n"
		body += btn(458, 148, "Back", right(2))
		body += c + `<label id="457" model="50">` + "\n" + props(c+"  ", rect{20, 330, 660, 42}, false) + c + "</label>\n"
		p.states = block(body + s + "  </components>\n" + s + "</hmiState>\n")
		return p
	},
	needs: func(h hostInfo, doc string) []string {
		var out []string
		for _, r := range h.page100 {
			if r.overlaps(helloTile) {
				out = append(out, fmt.Sprintf("the free slot on page 100 (x %d, y %d) is taken in this version of %s", helloTile.x, helloTile.y, hostTitle))
				break
			}
		}
		for _, id := range []int{20, 26} {
			if !h.actions[id] {
				out = append(out, fmt.Sprintf("%s has no snow / rain action %d in this version", hostTitle, id))
			}
		}
		if !h.models[50] {
			out = append(out, hostTitle+" has no status model 50 in this version")
		}
		return out
	},
}

// ---------------------------------------------------------------- reading the host XML

type rect struct{ x, y, w, h int }

func (a rect) overlaps(b rect) bool {
	return a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h
}

type hostInfo struct {
	actions, models, states, components, images map[int]bool
	page100                                     []rect
	paneWidth                                   int
	accentModel                                 bool // the host has iDriveDeck's accent bar model 65300
	page100Comps                                bool
}

func atoiAttr(se xml.StartElement, name string) (int, bool) {
	for _, a := range se.Attr {
		if a.Name.Local == name {
			n, err := strconv.Atoi(strings.TrimSpace(a.Value))
			return n, err == nil
		}
	}
	return 0, false
}

// parseHost reads every id the host uses. It fails on XML that is not one pluginApp.
func parseHost(data []byte) (hostInfo, error) {
	h := hostInfo{actions: map[int]bool{}, models: map[int]bool{}, states: map[int]bool{},
		components: map[int]bool{}, images: map[int]bool{}}
	d := xml.NewDecoder(bytes.NewReader(data))
	var stack []string
	apps, state := 0, -1
	var comp *rect // component of page 100 whose properties are being read
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return h, fmt.Errorf("host XML does not parse: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			parent := ""
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			stack = append(stack, t.Name.Local)
			id, hasID := atoiAttr(t, "id")
			switch {
			case t.Name.Local == "pluginApp":
				apps++
			case parent == "actions" && hasID:
				h.actions[id] = true
			case parent == "models" && hasID:
				h.models[id] = true
				if img, ok := atoiAttr(t, "imageId"); ok {
					h.images[img] = true
				}
				if id == 65300 {
					h.accentModel = true
				}
			case t.Name.Local == "hmiState" && hasID:
				h.states[id] = true
				state = id
			case (parent == "components" || parent == "optionComponents") && hasID:
				h.components[id] = true
				if state == 100 {
					comp = &rect{}
				}
			case t.Name.Local == "components" && state == 100:
				h.page100Comps = true
			case t.Name.Local == "property" && comp != nil:
				pid, _ := atoiAttr(t, "id")
				v, _ := atoiAttr(t, "value")
				switch pid {
				case 20:
					comp.x = v
				case 21:
					comp.y = v
				case 9:
					comp.w = v
				case 10:
					comp.h = v
				}
			}
		case xml.EndElement:
			name := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if comp != nil && len(stack) > 0 && (stack[len(stack)-1] == "components" || stack[len(stack)-1] == "optionComponents") &&
				name != "properties" && name != "property" {
				h.page100 = append(h.page100, *comp)
				if comp.x+comp.w > h.paneWidth {
					h.paneWidth = comp.x + comp.w
				}
				comp = nil
			}
			if name == "hmiState" {
				state = -1
			}
		}
	}
	if apps != 1 {
		return h, fmt.Errorf("host XML has %d pluginApp elements, expected 1", apps)
	}
	if !h.states[100] || !h.page100Comps {
		return h, errors.New("host XML has no page 100 with components")
	}
	return h, nil
}

func zipNames(data []byte) (map[string]bool, error) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, f := range z.File {
		names[f.Name] = true
	}
	return names, nil
}

// clashes lists every id of the add-on that the original host already uses, and what the host lacks.
func clashes(a addon, h hostInfo, doc string, images map[string]bool) []string {
	var out []string
	check := func(kind string, used map[int]bool, ours []int) {
		for _, id := range ours {
			if used[id] {
				out = append(out, fmt.Sprintf("%s %d is already used by %s", kind, id, hostTitle))
			}
		}
	}
	check("action", h.actions, a.ids.actions)
	check("model", h.models, a.ids.models)
	check("page", h.states, a.ids.states)
	check("component", h.components, a.ids.components)
	check("image", h.images, a.ids.images)
	for _, id := range a.images {
		if images[strconv.Itoa(id)+".png"] {
			out = append(out, fmt.Sprintf("image %d.png is already in %s's image zip", id, hostTitle))
		}
	}
	return append(out, a.needs(h, doc)...)
}

// ---------------------------------------------------------------- building the new files

func props(indent string, r rect, image bool) string {
	s := indent + "<properties>\n"
	for _, p := range [][2]int{{20, r.x}, {21, r.y}, {9, r.w}, {10, r.h}} {
		s += fmt.Sprintf("%s  <property id=\"%d\" value=\"%d\" />\n", indent, p[0], p[1])
	}
	if image {
		s += indent + "  <property id=\"2\" value=\"false\" />\n" + indent + "  <property id=\"3\" value=\"true\" />\n"
	}
	return s + indent + "</properties>\n"
}

// block turns lines into the exact text inserted right before the newline that precedes a closing tag,
// so cutting the same text out again gives back the original bytes.
func block(body string) string { return "\n" + strings.TrimSuffix(body, "\n") }

// insertBefore puts text right before the newline that comes before the closing tag at index end.
func insertBefore(doc string, end int, text string) (string, error) {
	nl := strings.LastIndex(doc[:end], "\n")
	if nl < 0 || strings.TrimSpace(doc[nl:end]) != "" {
		return "", errors.New("host XML layout is not the expected one (closing tag not on its own line)")
	}
	return doc[:nl] + text + doc[nl:], nil
}

func uniqueIndex(doc, s string) (int, error) {
	i := strings.Index(doc, s)
	if i < 0 || strings.Count(doc, s) != 1 {
		return 0, fmt.Errorf("host XML must have exactly one %s", s)
	}
	return i, nil
}

var page100Open = regexp.MustCompile(`<hmiState\s+id="100"[\s>]`)

// sortKeys checks the chosen add-on keys and puts them in the fixed order.
func sortKeys(chosen []string) ([]addon, error) {
	want := map[string]bool{}
	for _, k := range chosen {
		a, ok := addonByKey(k)
		if !ok {
			return nil, fmt.Errorf("unknown add-on %q", k)
		}
		if a.legacy != "" {
			return nil, fmt.Errorf("%s is no longer offered: %s", a.name, a.legacy)
		}
		if want[k] {
			return nil, fmt.Errorf("add-on %q chosen twice", k)
		}
		want[k] = true
	}
	var out []addon
	for _, a := range addons {
		if want[a.key] {
			out = append(out, a)
		}
	}
	return out, nil
}

// mergeXML adds the chosen add-ons to the ORIGINAL host XML. Everything already there stays byte for byte,
// except the one line a retarget changes.
func mergeXML(orig []byte, chosen []addon, accent bool) ([]byte, error) {
	doc := string(orig)
	for _, a := range chosen {
		if strings.Contains(doc, a.signature) {
			return nil, errors.New(a.name + " is already in this " + hostTitle + " XML")
		}
	}
	all := combined(chosen, accent)
	// Insert from the end of the file backwards so earlier positions stay valid.
	var err error
	if all.states != "" {
		i, err := uniqueIndex(doc, "</hmiStates>")
		if err != nil {
			return nil, err
		}
		if doc, err = insertBefore(doc, i, all.states); err != nil {
			return nil, err
		}
	}
	if all.page100 != "" {
		loc := page100Open.FindStringIndex(doc)
		if loc == nil || len(page100Open.FindAllStringIndex(doc, -1)) != 1 {
			return nil, errors.New("host XML must have exactly one page 100")
		}
		stEnd := strings.Index(doc[loc[0]:], "</hmiState>")
		if stEnd < 0 {
			return nil, errors.New("host page 100 is not closed")
		}
		page := doc[loc[0] : loc[0]+stEnd]
		ci := strings.Index(page, "</components>")
		if ci < 0 || strings.Count(page, "</components>") != 1 {
			return nil, errors.New("host page 100 must have one <components> list")
		}
		if doc, err = insertBefore(doc, loc[0]+ci, all.page100); err != nil {
			return nil, err
		}
	}
	for _, p := range []struct{ tag, text string }{{"</models>", all.models}, {"</actions>", all.actions}} {
		if p.text == "" {
			continue
		}
		i, err := uniqueIndex(doc, p.tag)
		if err != nil {
			return nil, err
		}
		if doc, err = insertBefore(doc, i, p.text); err != nil {
			return nil, err
		}
	}
	for _, a := range chosen {
		if a.retargetFrom == "" {
			continue
		}
		if strings.Count(doc, a.retargetFrom) != 1 {
			return nil, errors.New("host XML must have exactly one " + a.retargetFrom)
		}
		doc = strings.Replace(doc, a.retargetFrom, a.retargetTo, 1)
	}
	return []byte(doc), nil
}

// combined is the text of the chosen add-ons together, per closing tag, in the fixed order. mergeXML inserts each
// piece as one block, so stripXML can cut each one out again exactly.
func combined(chosen []addon, accent bool) addonParts {
	x := ctxFor(chosen, accent)
	var all addonParts
	for _, a := range chosen {
		p := a.parts(x)
		all.actions += p.actions
		all.models += p.models
		all.page100 += p.page100
		all.states += p.states
	}
	return all
}

// installedAddons lists the add-ons whose signature is in the XML, in the fixed order.
func installedAddons(data []byte) []addon {
	var out []addon
	for _, a := range addons {
		if bytes.Contains(data, []byte(a.signature)) {
			out = append(out, a)
		}
	}
	return out
}

func keys(list []addon) []string {
	out := []string{}
	for _, a := range list {
		out = append(out, a.key)
	}
	return out
}

func names(list []addon) string {
	var out []string
	for _, a := range list {
		out = append(out, a.name)
	}
	return strings.Join(out, " + ")
}

// stripXML cuts the exact add-on text out again and gives back the original XML. It fails if any part is not
// there exactly once (the file was changed by something else); then the backup or the iDriveDeck installer
// must be used. The result is checked by merging again: it must give exactly the live bytes.
func stripXML(data []byte) ([]byte, error) {
	present := installedAddons(data)
	if len(present) == 0 {
		return data, nil
	}
	for _, accent := range []bool{true, false} {
		out, ok := data, true
		all := combined(present, accent)
		for _, part := range []string{all.actions, all.models, all.page100, all.states} {
			if part == "" {
				continue
			}
			if bytes.Count(out, []byte(part)) != 1 {
				ok = false
				break
			}
			out = bytes.Replace(out, []byte(part), nil, 1)
		}
		for _, a := range present {
			if !ok || a.retargetTo == "" {
				continue
			}
			if bytes.Count(out, []byte(a.retargetTo)) != 1 {
				ok = false
			} else {
				out = bytes.Replace(out, []byte(a.retargetTo), []byte(a.retargetFrom), 1)
			}
		}
		if !ok {
			continue
		}
		if again, err := mergeXML(out, present, accent); err == nil && bytes.Equal(again, data) {
			return out, nil
		}
	}
	return nil, errors.New("the add-on parts in " + hostTitle + " were changed by something else")
}

// rezip copies the host's image entries unchanged (compressed bytes as they are) and adds or drops ours.
func rezip(orig []byte, add map[string][]byte, drop map[string]bool) ([]byte, error) {
	in, err := zip.NewReader(bytes.NewReader(orig), int64(len(orig)))
	if err != nil {
		return nil, fmt.Errorf("host image zip does not open: %w", err)
	}
	var buf bytes.Buffer
	out := zip.NewWriter(&buf)
	for _, f := range in.File {
		if drop[f.Name] {
			continue
		}
		if err := out.Copy(f); err != nil {
			return nil, err
		}
	}
	names := make([]string, 0, len(add))
	for n := range add {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		w, err := out.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate, Modified: now()})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(add[n]); err != nil {
			return nil, err
		}
	}
	if err := out.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func addonImages(chosen []addon) map[string][]byte {
	m := map[string][]byte{}
	for _, a := range chosen {
		for _, id := range a.images {
			n := strconv.Itoa(id) + ".png"
			data, err := hostArt.ReadFile("hostpage/" + n)
			if err != nil {
				panic("installer built without hostpage/" + n)
			}
			m[n] = data
		}
	}
	return m
}

func addonDrop() map[string]bool {
	m := map[string]bool{}
	for _, a := range addons {
		for _, id := range a.images {
			m[strconv.Itoa(id)+".png"] = true
		}
	}
	return m
}

// ---------------------------------------------------------------- check (read only)

type hostFiles struct {
	xml, zip []byte
	info     hostInfo
	names    map[string]bool
}

// readHost reads the host's files from the car, or says why it cannot be used.
func readHost(c car) (hostFiles, []string, []string) {
	var f hostFiles
	var problems, notes []string
	man, err := c.ReadFile(hostManifest)
	if err != nil {
		return f, []string{hostTitle + " (iDriveDeck) is not installed: " + hostManifest + " not found"}, nil
	}
	m := string(man)
	if !strings.Contains(m, "<name>"+hostApp+"</name>") {
		problems = append(problems, hostManifest+" does not name "+hostApp)
	}
	if !strings.Contains(m, "<ImageDBFile>{pluginDir}/"+hostApp+"_ALL_Images.zip</ImageDBFile>") {
		problems = append(problems, "this "+hostTitle+" has no image zip in its manifest (older iDriveDeck?); update iDriveDeck first")
	}
	if ids := connectorID.FindAllStringSubmatch(m, -1); len(ids) != 1 || ids[0][1] != hostConnector {
		notes = append(notes, hostTitle+" uses an unexpected connector (expected "+hostConnector+"); it is not changed")
	}
	if f.xml, err = c.ReadFile(hostXML); err != nil {
		return f, append(problems, "could not read "+hostXML), notes
	}
	if f.zip, err = c.ReadFile(hostZip); err != nil {
		return f, append(problems, "could not read "+hostZip), notes
	}
	if f.names, err = zipNames(f.zip); err != nil {
		return f, append(problems, hostZip+" is not a valid zip"), notes
	}
	if f.info, err = parseHost(f.xml); err != nil {
		return f, append(problems, err.Error()), notes
	}
	if f.info.paneWidth != paneWidth {
		notes = append(notes, fmt.Sprintf("%s's page is %d px wide here (expected %d); the Hello page is drawn for %d", hostTitle, f.info.paneWidth, paneWidth, paneWidth))
	}
	return f, problems, notes
}

type addonsReport struct {
	Host      string              `json:"host"`
	Present   bool                `json:"present"`
	Installed []string            `json:"installed"`         // add-on keys on the car now
	Version   string              `json:"version,omitempty"` // F20 Tools version that added them
	Backup    string              `json:"backup,omitempty"`  // the car backup that holds the original files
	Original  string              `json:"original,omitempty"`
	Ready     bool                `json:"ready"`    // Apply can run
	Blocked   map[string][]string `json:"blocked"`  // add-on key -> why it cannot be added to this host
	Problems  []string            `json:"problems"` // why nothing can be applied
	Notes     []string            `json:"notes"`
}

type addonsBackupInfo struct {
	Version  string   `json:"version"`
	Host     string   `json:"host"`
	Time     string   `json:"time"`
	Features []string `json:"features,omitempty"` // empty in v1.0.1.4 records (Hello BMW only)
	OrigXML  string   `json:"orig_xml"`
	OrigZip  string   `json:"orig_zip"`
	NewXML   string   `json:"new_xml"`
	NewZip   string   `json:"new_zip"`
	PCCopy   string   `json:"pc_copy"`
}

// matchingBackup finds the newest car backup (v1.0.1.5 F20-addons- or v1.0.1.4 F20-hello-) whose "new" files are
// what is live now, and whose saved originals are intact.
func matchingBackup(c car, liveXML, liveZip []byte) (string, []byte, []byte, addonsBackupInfo) {
	list, err := c.List(backups)
	if err != nil {
		return "", nil, nil, addonsBackupInfo{}
	}
	sort.Slice(list, func(i, j int) bool { return backupTime(list[i]) > backupTime(list[j]) })
	for _, n := range list {
		state := addonsState
		if strings.HasPrefix(n, oldBackup) {
			state = oldState
		} else if !strings.HasPrefix(n, addonsBackup) {
			continue
		}
		dir := backups + "/" + n
		raw, err := c.ReadFile(dir + "/" + state)
		var b addonsBackupInfo
		if err != nil || json.Unmarshal(raw, &b) != nil || b.NewXML != digest(liveXML) || b.NewZip != digest(liveZip) {
			continue
		}
		x, err1 := c.ReadFile(dir + "/" + hostFileNames[0])
		z, err2 := c.ReadFile(dir + "/" + hostFileNames[1])
		if err1 == nil && err2 == nil && digest(x) == b.OrigXML && digest(z) == b.OrigZip {
			return dir, x, z, b
		}
	}
	return "", nil, nil, addonsBackupInfo{}
}

// backupTime is the time part of a backup folder name, so old and new prefixes sort together.
func backupTime(n string) string {
	return strings.TrimPrefix(strings.TrimPrefix(n, addonsBackup), oldBackup)
}

// original works out the host's files as iDriveDeck installed them: the live files when no add-on is there,
// else the matching backup, else the live files with our exact parts cut out.
type original struct {
	xml, zip []byte
	backup   string // car backup used, "" if none
	version  string
	how      string
}

func findOriginal(c car, live hostFiles) (original, error) {
	if len(installedAddons(live.xml)) == 0 {
		return original{xml: live.xml, zip: live.zip, how: "the live files (no add-on yet)"}, nil
	}
	if dir, x, z, b := matchingBackup(c, live.xml, live.zip); dir != "" {
		return original{xml: x, zip: z, backup: dir, version: b.Version, how: "the backup " + dir}, nil
	}
	x, err := stripXML(live.xml)
	if err != nil {
		return original{}, errors.New(err.Error() + "; reinstall " + hostTitle + " with the iDriveDeck installer, or put back the saved files")
	}
	z := live.zip
	names, _ := zipNames(live.zip)
	for n := range addonDrop() {
		if names[n] {
			if z, err = rezip(live.zip, nil, addonDrop()); err != nil {
				return original{}, err
			}
			break
		}
	}
	return original{xml: x, zip: z, how: "the live files with only the add-on parts cut out (no matching backup on the car)"}, nil
}

func checkAddons(c car) addonsReport {
	r := addonsReport{Host: hostTitle, Installed: []string{}, Blocked: map[string][]string{}}
	for _, l := range []string{addonsLock, oldHelloLock} {
		if c.Exists(l) {
			r.Problems = append(r.Problems, "an earlier add-on change did not finish (lock folder exists): "+l)
		}
	}
	live, problems, notes := readHost(c)
	r.Present = live.xml != nil
	r.Notes = append(r.Notes, notes...)
	r.Problems = append(r.Problems, problems...)
	if live.xml == nil || len(problems) > 0 {
		return r
	}
	r.Installed = keys(installedAddons(live.xml))
	for _, a := range installedAddons(live.xml) {
		if a.legacy != "" {
			r.Notes = append(r.Notes, a.name+" is on the car but "+a.legacy+". Apply takes it out and puts "+hostTitle+"'s own button back.")
		}
	}
	orig, err := findOriginal(c, live)
	if err != nil {
		r.Problems = append(r.Problems, err.Error())
		return r
	}
	r.Backup, r.Version, r.Original = orig.backup, orig.version, orig.how
	info, err := parseHost(orig.xml)
	if err != nil {
		r.Problems = append(r.Problems, "original "+err.Error())
		return r
	}
	names, err := zipNames(orig.zip)
	if err != nil {
		r.Problems = append(r.Problems, "original image zip is not a valid zip")
		return r
	}
	for _, a := range addons {
		if a.legacy != "" {
			continue
		}
		if p := clashes(a, info, string(orig.xml), names); len(p) > 0 {
			r.Blocked[a.key] = p
		}
	}
	r.Ready = len(r.Problems) == 0
	return r
}

// ---------------------------------------------------------------- apply

var hostFileNames = [2]string{hostApp + ".xml", hostApp + "_ALL_Images.zip"}

// buildHost gives the host files for the chosen add-ons, built from the original files.
func buildHost(orig original, chosen []addon) ([]byte, []byte, error) {
	if len(chosen) == 0 {
		return orig.xml, orig.zip, nil
	}
	info, err := parseHost(orig.xml)
	if err != nil {
		return nil, nil, err
	}
	newXML, err := mergeXML(orig.xml, chosen, info.accentModel)
	if err != nil {
		return nil, nil, err
	}
	newZip := orig.zip
	if add := addonImages(chosen); len(add) > 0 {
		if newZip, err = rezip(orig.zip, add, nil); err != nil {
			return nil, nil, err
		}
	}
	// Self-check: the new XML parses, and cutting the add-ons out again gives the original.
	back, err := stripXML(newXML)
	if _, perr := parseHost(newXML); perr != nil || err != nil || !bytes.Equal(back, orig.xml) {
		return nil, nil, errors.New("the merged XML failed its own check; nothing changed")
	}
	return newXML, newZip, nil
}

// applyAddons makes the host have exactly the chosen add-ons. Nothing chosen = the original files go back.
func applyAddons(c car, version, tag string, chosenKeys []string) result {
	chosen, err := sortKeys(chosenKeys)
	if err != nil {
		return result{Message: "Nothing changed: " + err.Error()}
	}
	return applyList(c, version, tag, chosen)
}

// applyList applies add-ons already checked by sortKeys (tests also use it to build cars of older versions).
func applyList(c car, version, tag string, chosen []addon) result {
	r := checkAddons(c)
	if !r.Ready {
		return result{Message: "Nothing changed: " + strings.Join(r.Problems, "; ")}
	}
	for _, a := range chosen {
		if p := r.Blocked[a.key]; len(p) > 0 {
			return result{Message: "Nothing changed: " + a.name + " cannot be added: " + strings.Join(p, "; ")}
		}
	}
	if err := c.Mkdir(addonsLock); err != nil {
		return result{Message: "Nothing changed: could not take the lock"}
	}
	defer func() { _ = c.Rmdir(addonsLock) }()
	live, problems, _ := readHost(c)
	if len(problems) > 0 {
		return result{Message: "Nothing changed: " + strings.Join(problems, "; ")}
	}
	orig, err := findOriginal(c, live)
	if err != nil {
		return result{Message: "Nothing changed: " + err.Error()}
	}
	newXML, newZip, err := buildHost(orig, chosen)
	if err != nil {
		return result{Message: "Nothing changed: " + err.Error()}
	}
	want := "the original " + hostTitle
	if len(chosen) > 0 {
		want = hostTitle + " with " + names(chosen)
	}
	if bytes.Equal(newXML, live.xml) && bytes.Equal(newZip, live.zip) {
		return result{OK: true, Backup: orig.backup, Message: "Nothing to change: the car already has " + want + "."}
	}
	bdir, pc := orig.backup, ""
	if len(chosen) > 0 {
		// Keep the original files on this computer and on the car, with a record of what goes live.
		if pc, err = savePC(tag, orig.xml, orig.zip); err != nil {
			return result{Message: "Nothing changed: could not save the backup on this computer: " + err.Error()}
		}
		if bdir, err = writeCarBackup(c, version, chosen, orig, newXML, newZip, pc); err != nil {
			return result{Message: "Nothing changed: " + err.Error()}
		}
	}
	if err := swapHostFiles(c, newXML, newZip); err != nil {
		return result{Message: "Not changed: " + err.Error(), Backup: bdir}
	}
	msg := "Done: the car now has " + want + " (built from " + orig.how + ")."
	if len(chosen) > 0 {
		msg += " Backups of the original: " + bdir + " (car) and " + pc + " (this computer)."
	} else if bdir != "" {
		msg += " The backup folder is kept."
	}
	return result{OK: true, Backup: bdir, Message: msg + " Park, then hold the volume knob until iDrive restarts."}
}

func writeCarBackup(c car, version string, chosen []addon, orig original, newXML, newZip []byte, pc string) (string, error) {
	if !c.Exists(backups) {
		if err := c.Mkdir(backups); err != nil {
			return "", errors.New("could not create the backup folder on the car")
		}
	}
	base := backups + "/" + addonsBackup + now().Format("20060102-150405")
	bdir := base
	for i := 2; c.Exists(bdir); i++ {
		bdir = fmt.Sprintf("%s-%d", base, i)
	}
	if err := c.Mkdir(bdir); err != nil {
		return "", errors.New("could not create the backup folder on the car")
	}
	for i, d := range [][]byte{orig.xml, orig.zip} {
		p := bdir + "/" + hostFileNames[i]
		if c.WriteFile(p, d, 0644) != nil {
			return "", errors.New("could not write the backup on the car")
		}
		if got, err := c.ReadFile(p); err != nil || !bytes.Equal(got, d) {
			return "", errors.New("the backup on the car did not read back")
		}
	}
	info, _ := json.MarshalIndent(addonsBackupInfo{Version: version, Host: hostApp, Time: now().Format("2006-01-02 15:04:05"),
		Features: keys(chosen), OrigXML: digest(orig.xml), OrigZip: digest(orig.zip), NewXML: digest(newXML), NewZip: digest(newZip), PCCopy: pc}, "", "  ")
	if c.WriteFile(bdir+"/"+addonsState, append(info, '\n'), 0644) != nil {
		return "", errors.New("could not write the backup record on the car")
	}
	return bdir, nil
}

// swapHostFiles replaces the two live host files with the given contents: upload to a transaction folder,
// read back, move the live files aside, move the new ones in, read back. Any failure puts the old ones back.
func swapHostFiles(c car, newXML, newZip []byte) error {
	tx := root + "/F20Tools-tx-" + nonce()
	if err := c.Mkdir(tx); err != nil {
		return errors.New("could not create the staging folder")
	}
	defer func() { _ = c.RemoveTree(tx) }()
	live := [2]string{hostXML, hostZip}
	data := [2][]byte{newXML, newZip}
	for i, n := range hostFileNames {
		if err := c.WriteFile(tx+"/new-"+n, data[i], 0644); err != nil {
			return errors.New("upload of " + n + " failed")
		}
		if got, err := c.ReadFile(tx + "/new-" + n); err != nil || !bytes.Equal(got, data[i]) {
			return errors.New(n + " did not read back correctly; nothing changed")
		}
	}
	moved := 0 // how many live files were swapped
	restore := func() string {
		bad := ""
		for i := moved; i >= 0; i-- {
			n := hostFileNames[i]
			if c.Exists(tx + "/old-" + n) {
				if c.Exists(live[i]) {
					_ = c.Move(live[i], tx+"/failed-"+n)
				}
				if c.Move(tx+"/old-"+n, live[i]) != nil {
					bad += " " + n
				}
			}
		}
		if bad != "" {
			return ". Putting back" + bad + " failed: restore it from the backup"
		}
		return ""
	}
	for i, n := range hostFileNames {
		moved = i
		if err := c.Move(live[i], tx+"/old-"+n); err != nil {
			return errors.New("could not move " + n + " aside; nothing changed" + restore())
		}
		if err := c.Move(tx+"/new-"+n, live[i]); err != nil {
			return errors.New("could not move the new " + n + " in; the original was put back" + restore())
		}
	}
	for i, n := range hostFileNames {
		if got, err := c.ReadFile(live[i]); err != nil || !bytes.Equal(got, data[i]) {
			return errors.New(n + " did not read back after the swap; the originals were put back" + restore())
		}
	}
	return nil
}

// savePC keeps a copy of the host's original files on this computer.
func savePC(tag string, xmlData, zipData []byte) (string, error) {
	dir := filepath.Join(downloadsDir(), "F20Tools-backups", tag+now().Format("20060102-150405"), hostApp)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	for i, d := range [][]byte{xmlData, zipData} {
		if err := os.WriteFile(filepath.Join(dir, hostFileNames[i]), d, 0644); err != nil {
			return "", err
		}
	}
	return dir, nil
}
