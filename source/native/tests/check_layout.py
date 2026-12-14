"""Layout checks for the generated page (manifests/F20Tools.xml + F20Tools_ALL_Images.zip).

Run from source/native:
    python3 tests/check_layout.py                       the page in manifests/
    python3 tests/check_layout.py --dir DIR --effects   a page generated with --with-effects into DIR
Cases L1-L4, L10, L12 (v1.0.1.5: L5-L9 and L11 were the Hello BMW / Restart tiles, which moved to
iDrive Appearance; see tests/IDRIVEDECK-ADDONS-TEST-CASES.md).
"""
import argparse
import sys
import xml.etree.ElementTree as ET
import zipfile

ap = argparse.ArgumentParser()
ap.add_argument("--dir", default="manifests")
ap.add_argument("--effects", action="store_true")
args = ap.parse_args()
XML = args.dir + "/F20Tools.xml"
ZIP = args.dir + "/F20Tools_ALL_Images.zip"
print("== %s (%s)" % (args.dir, "with effects" if args.effects else "Car picture placeholder only"))
MAIN = "100"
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

# L12: the tiles are exactly the ones this build has; nothing of Restart iDrive / Hello BMW is left
main_btns = [c.get("text") for c in comps(MAIN) if c.tag == "button"]
want = (["Snow", "Rain", "Meteor shower"] if args.effects else []) + ["Car picture"]
check("L12 main page tiles are exactly %s" % want, main_btns == want, "got %s" % main_btns)
check("L12 only page 100", list(states) == [MAIN], "pages: %s" % list(states))
left = sorted({"32", "41", "43"} & set(actions)) + sorted({"54", "200", "201"} & model_set) + sorted({"59101", "59120"} & images_in_zip)
check("L12 no Restart / Hello BMW ids left (actions 32/41/43, models 54/200/201, images 59101/59120)", not left, "found: %s" % left)
check("L12 every raAction is one the plugin handles", sorted(a for a in actions if actions[a].tag == "raAction") ==
      sorted((["21", "22", "23"] if args.effects else []) + ["31"]))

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
    # Stars are drawn identically everywhere; the version is the only thing in the top-right corner that a
    # background without labels lacks.
    sys.path.insert(0, "../tools")
    import make_f20tools as gen
    plain_bg = gen.background(False, labels=False).convert("RGB")
    corner = ImageChops.difference(main_bg, plain_bg).crop((w - 200, 0, w, 50)).getbbox()
    check("L10 version text is drawn in the top-right corner", corner is not None and corner[0] >= 60)
except ImportError:
    print("SKIP L10 image check (Pillow not installed)")

print("%d failed" % failed)
sys.exit(1 if failed else 0)
