"""Layout checks for the generated page (manifests/F20Tools.xml + F20Tools_ALL_Images.zip).

Run from source/native:
    python3 tests/check_layout.py                                   the full page (manifests/)
    python3 tests/check_layout.py --dir out/variants/hello --features hello   one installer choice
Cases are listed in tests/HELLO-BMW-TEST-CASES.md (L1-L11).
"""
import argparse
import sys
import xml.etree.ElementTree as ET
import zipfile

ap = argparse.ArgumentParser()
ap.add_argument("--dir", default="manifests")
ap.add_argument("--features", default="restart,hello")
args = ap.parse_args()
FEATURES = set(args.features.split(","))
XML = args.dir + "/F20Tools.xml"
ZIP = args.dir + "/F20Tools_ALL_Images.zip"
print("== %s (features: %s)" % (args.dir, ",".join(sorted(FEATURES))))
MAIN, HELLO = "100", "102"
W, H = 1280, 480

failed = 0


def check(name, ok, detail=""):
    global failed
    print(("PASS " if ok else "FAIL ") + name + ("" if ok else "  " + detail))
    if not ok:
        failed += 1


root = ET.parse(XML).getroot()
app = root.find("pluginApp")
actions = {a.get("id"): a for a in app.find("actions")}
models = list(app.find("models"))
states = {s.get("id"): s for s in app.find("hmiStates")}
images_in_zip = {n[:-4] for n in zipfile.ZipFile(ZIP).namelist() if n.endswith(".png")}


def comps(state):
    return list(states[state].find("components"))


def prop(c, pid):
    for p in c.iter("property"):
        if p.get("id") == pid:
            return int(p.get("value"))
    return None


# L1: every id is used once (actions, models, components)
action_ids = [a.get("id") for a in app.find("actions")]
model_ids = [m.get("id") for m in models]
comp_ids = [c.get("id") for s in states for c in comps(s)]
for kind, ids in (("action", action_ids), ("model", model_ids), ("component", comp_ids)):
    dup = sorted({i for i in ids if ids.count(i) > 1})
    check("L1 %s ids are unique" % kind, not dup, "duplicates: %s" % dup)

# L2: every reference points at something that exists
model_set = set(model_ids)
bad = [c.get("id") for s in states for c in comps(s) if c.get("model") and c.get("model") not in model_set]
check("L2 components use existing models", not bad, "components: %s" % bad)
bad = [c.get("id") for s in states for c in comps(s) if c.get("action") and c.get("action") not in actions]
check("L2 buttons use existing actions", not bad, "buttons: %s" % bad)
bad = [a.get("id") for a in actions.values() if a.tag == "hmiAction" and a.get("target") not in states]
check("L2 page links go to existing pages", not bad, "actions: %s" % bad)

# L3: every image the page shows is in the image zip
bad = [m.get("imageId") for m in models if m.tag == "imageIdModel" and m.get("imageId") not in images_in_zip]
check("L3 images exist in F20Tools_ALL_Images.zip", not bad, "missing: %s" % bad)

# L4: everything fits on the 1280 x 480 panel
bad = []
for s in states:
    for c in comps(s):
        x, y, w, h = prop(c, "20"), prop(c, "21"), prop(c, "9"), prop(c, "10")
        if None in (x, y, w, h) or x < 0 or y < 0 or x + w > W or y + h > H:
            bad.append(c.get("id"))
check("L4 components fit the 1280x480 screen", not bad, "components: %s" % bad)

# L11: exactly the chosen features have a tile; Restart's status model is always there for the plugin
main_btns = sorted(c.get("text") for c in comps(MAIN) if c.tag == "button")
want = sorted({"restart": "Restart iDrive", "hello": "Hello BMW"}[f] for f in FEATURES)
check("L11 main page tiles are exactly %s" % want, main_btns == want, "got %s" % main_btns)
check("L11 Restart status model 54 exists", "54" in model_set)
check("L11 Restart action 32 only when Restart is chosen", ("32" in actions) == ("restart" in FEATURES))
check("L11 page 102 only when Hello BMW is chosen", (HELLO in states) == ("hello" in FEATURES))
if "hello" not in FEATURES:
    check("L11 no Hello images without Hello BMW", not ({"59101", "59120"} & images_in_zip))

# L5: the Hello BMW tile on the main page opens the Hello page
if "hello" in FEATURES:
    hello_btn = [c for c in comps(MAIN) if c.tag == "button" and c.get("text") == "Hello BMW"]
    check("L5 main page has one Hello BMW button", len(hello_btn) == 1)
    if hello_btn:
        a = actions.get(hello_btn[0].get("action"))
        check("L5 Hello BMW opens page 102", a is not None and a.tag == "hmiAction" and a.get("target") == HELLO)

    # L6: the Hello page shows the "Hello BMW" text picture across the full content area
    check("L6 page 102 exists and is called Hello BMW", HELLO in states and states[HELLO].get("text") == "Hello BMW")
    imgs = [c for c in comps(HELLO) if c.tag == "image"]
    full = [c for c in imgs if prop(c, "9") >= 1160 and prop(c, "10") >= 428]
    check("L6 page 102 has a full-screen background", len(full) == 1)
    check("L6 page 102 shows the Hello BMW text image",
          any(m.get("imageId") == "59120" for m in models if m.get("id") in {c.get("model") for c in imgs}))

    # L7: Close goes back to the main page and is the only button there
    btns = [c for c in comps(HELLO) if c.tag == "button"]
    check("L7 page 102 has exactly one button, Close", [b.get("text") for b in btns] == ["Close"])
    if btns:
        a = actions.get(btns[0].get("action"))
        check("L7 Close goes back to page 100", a is not None and a.tag == "hmiAction" and a.get("target") == MAIN)

    # L8: the Hello page cannot touch the car (no raAction from page 102)
    bad = [b.get("id") for b in btns if actions.get(b.get("action")) is not None and actions[b.get("action")].tag == "raAction"]
    check("L8 page 102 sends nothing to the plugin", not bad, "buttons: %s" % bad)

    # L9: Close does not overlap the text and is big enough to hit
    if btns and imgs:
        t = [c for c in imgs if c not in full]
        b = btns[0]
        ok = bool(t) and prop(b, "21") >= prop(t[0], "21") + prop(t[0], "10") and prop(b, "9") >= 160 and prop(b, "10") >= 48
        check("L9 Close sits below the text and is at least 160x48", ok)

# L10: the version from F20Tools-main/VERSION is drawn in the top-right corner of the main page
version = open("../../VERSION").read().strip()
hdr = open("src/common/f20_version.h").read()
check("L10 f20_version.h matches VERSION (%s)" % version, '"%s"' % version in hdr, "regenerate with make_f20tools.py")
try:
    from PIL import Image, ImageChops
    from io import BytesIO
    z = zipfile.ZipFile(ZIP)
    main_bg = Image.open(BytesIO(z.read("59100.png"))).convert("RGB")
    w = main_bg.size[0]
    # Stars are drawn identically everywhere; the version is the only bright thing in the top-right corner
    # beyond the stars, so compare against the Hello background when there is one, else look for text pixels.
    if "59101.png" in z.namelist():
        plain_bg = Image.open(BytesIO(z.read("59101.png"))).convert("RGB")
        corner = ImageChops.difference(main_bg, plain_bg).crop((w - 200, 0, w, 50)).getbbox()
    else:
        sys.path.insert(0, "../tools")
        import make_f20tools as gen
        plain_bg = gen.background(False, labels=False).convert("RGB")
        corner = ImageChops.difference(main_bg, plain_bg).crop((w - 200, 0, w, 50)).getbbox()
    check("L10 version text is drawn in the top-right corner", corner is not None and corner[0] >= 60)
except ImportError:
    print("SKIP L10 image check (Pillow not installed)")

print("%d failed" % failed)
sys.exit(1 if failed else 0)
