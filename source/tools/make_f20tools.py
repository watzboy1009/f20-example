"""Generate the F20 Tools page: native/manifests/F20Tools.xml and F20Tools_ALL_Images.zip.

    python3 tools/make_f20tools.py                  v0.1: Restart iDrive only
    python3 tools/make_f20tools.py --with-effects   adds Snow / Rain / Meteor shower and Car picture
    python3 tools/make_f20tools.py --preview images/page.png   also writes a mock-up of the page

Needs Pillow (pip install Pillow). Modeled on iDriveDeck tools/make_warmdeck.py (MIT).
Coordinates are for the 1280 x 480 panel inside the 1160 x 428 content area at (32, 14), as iDriveDeck uses.
Component properties: 20 = x, 21 = y, 9 = width, 10 = height; images also 2 = false, 3 = true.
IDs must match native/src/plugins/f20_tools.cpp.
Hello BMW (docs/Hello BMW plan.md) is pure RHMI: tile button -> hmiAction 41 -> state 102 (full screen),
Close button -> hmiAction 43 -> back to state 100. The plugin needs no code for it.
"""
import argparse
import random
from io import BytesIO
from pathlib import Path
from xml.etree import ElementTree as ET
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

from PIL import Image, ImageDraw, ImageFilter, ImageFont

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "native" / "manifests"
VERSION = (ROOT.parent / "VERSION").read_text().strip()   # single source of the app version
VERSION_H = ROOT / "native" / "src" / "common" / "f20_version.h"
AREA = (32, 14, 1160, 428)                    # x, y, w, h of the content area
IMG_BG, IMG_OFF, IMG_ON, IMG_PLAIN = 59100, 59110, 59111, 59112
IMG_HELLO_BG, IMG_HELLO_TEXT = 59101, 59120   # Hello BMW page: plain starry background, the big text
HELLO_OPEN, HELLO_CLOSE, HELLO_STATE = 41, 43, 102   # hmiActions (no plugin code): open page 102 / back to 100
CLOSE_W, CLOSE_H = 220, 56
EFFECTS = (("Snow", 21, 50, 60), ("Rain", 22, 51, 61), ("Meteor shower", 23, 52, 62))
TILE_W, TILE_H = 250, 120
EFFECT_Y, CAR_Y = 70, 250
COLS = (40, 310, 580)                         # tile x inside the content area
FEATURES = ("restart", "hello")              # what the installer lets the owner pick, in tile order
RESTART_STATUS = 54                          # raDataModel the plugin writes the Restart status to


def font(size, bold=True):
    for name in (("DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"), "arialbd.ttf" if bold else "arial.ttf"):
        try:
            return ImageFont.truetype(name, size)
        except OSError:
            pass
    return ImageFont.load_default()


def props(el, x, y, w, h, image=False):
    p = ET.SubElement(el, "properties")
    for pid, v in ((20, x), (21, y), (9, w), (10, h)):
        ET.SubElement(p, "property", id=str(pid), value=str(v))
    if image:
        ET.SubElement(p, "property", id="2", value="false")
        ET.SubElement(p, "property", id="3", value="true")


def variant_key(features):
    """Folder name of one feature choice, e.g. 'restart+hello'."""
    return "+".join(f for f in FEATURES if f in features)


def tiles(with_effects, features=FEATURES):
    """(title, action, status model, art model or None, x, y) for every tile, in screen coordinates.
    Only the chosen features get a tile; in v1.0.1 they fill the row from the left."""
    ax, ay = AREA[0], AREA[1]
    out = []
    if with_effects:
        for i, (title, action, status, art) in enumerate(EFFECTS):
            out.append((title, action, status, art, ax + COLS[i], ay + EFFECT_Y))
        out.append(("Car picture", 31, 53, None, ax + COLS[0], ay + CAR_Y))
        if "restart" in features:
            out.append(("Restart iDrive", 32, RESTART_STATUS, None, ax + COLS[1], ay + CAR_Y))
        if "hello" in features:
            out.append(("Hello BMW", HELLO_OPEN, None, None, ax + COLS[2], ay + CAR_Y))
    else:
        chosen = [t for f, t in (("restart", ("Restart iDrive", 32, RESTART_STATUS, None)),
                                 ("hello", ("Hello BMW", HELLO_OPEN, None, None))) if f in features]
        for i, t in enumerate(chosen):
            out.append(t + (ax + COLS[i], ay + EFFECT_Y))
    return out


def build_xml(with_effects, features=FEATURES, out=OUT):
    root = ET.Element("pluginApps")
    app = ET.SubElement(root, "pluginApp", applicationType="VehicleInformation",
                        applicationWeight="231", text="F20 Tools")
    entry = ET.SubElement(app, "entryButton", id="1", action="10")
    ET.SubElement(ET.SubElement(entry, "properties"), "property", id="23", value="2")
    actions = ET.SubElement(app, "actions")
    ET.SubElement(actions, "hmiAction", id="10", target="100")
    models = ET.SubElement(app, "models")
    ET.SubElement(models, "imageIdModel", id="70", imageId=str(IMG_BG))
    state = ET.SubElement(ET.SubElement(app, "hmiStates"), "hmiState", id="100", text="F20 Tools")
    comps = ET.SubElement(state, "components")
    props(ET.SubElement(comps, "image", id="300", model="70"), *AREA, image=True)
    cid = 310
    for title, action, status, art, x, y in tiles(with_effects, features):
        if action == HELLO_OPEN:
            ET.SubElement(actions, "hmiAction", id=str(action), target=str(HELLO_STATE))
        else:
            ET.SubElement(actions, "raAction", id=str(action))
            ET.SubElement(models, "raDataModel", id=str(status), modelType="Richtext")
        art_model = art if art else 71 + cid - 310
        ET.SubElement(models, "imageIdModel", id=str(art_model), imageId=str(IMG_OFF if art else IMG_PLAIN))
        props(ET.SubElement(comps, "image", id=str(cid), model=str(art_model)), x, y, TILE_W, TILE_H, image=True)
        props(ET.SubElement(comps, "button", id=str(cid + 1), action=str(action), text=title), x, y + 14, TILE_W, 54)
        if status:
            label = ET.SubElement(comps, "label", id=str(cid + 2), model=str(status))
        else:
            label = ET.SubElement(comps, "label", id=str(cid + 2), text="show message")
        props(label, x + 10, y + 70, TILE_W - 20, 36)
        cid += 10
    if with_effects:
        ET.SubElement(models, "raDataModel", id="55", modelType="Richtext")
        props(ET.SubElement(comps, "label", id="390", model="55"), AREA[0] + 850, AREA[1] + 300, 300, 100)
    if "restart" not in features:
        # The plugin always writes the Restart status; keep its model so that write has a target.
        ET.SubElement(models, "raDataModel", id=str(RESTART_STATUS), modelType="Richtext")
    if "hello" in features:
        build_hello_state(root.find("pluginApp/hmiStates"), actions, models)
    ET.indent(root, space="  ")
    ET.ElementTree(root).write(out / "F20Tools.xml", encoding="utf-8", xml_declaration=True)


def hello_layout():
    """Screen rectangles of the Hello BMW page: (text image), (Close button)."""
    ax, ay, aw, ah = AREA
    text = (ax, ay + 70, aw, 220)
    close = (ax + (aw - CLOSE_W) // 2, ay + 316, CLOSE_W, CLOSE_H)
    return text, close


def build_hello_state(states, actions, models):
    ET.SubElement(actions, "hmiAction", id=str(HELLO_CLOSE), target="100")
    ET.SubElement(models, "imageIdModel", id="200", imageId=str(IMG_HELLO_BG))
    ET.SubElement(models, "imageIdModel", id="201", imageId=str(IMG_HELLO_TEXT))
    state = ET.SubElement(states, "hmiState", id=str(HELLO_STATE), text="Hello BMW")
    comps = ET.SubElement(state, "components")
    props(ET.SubElement(comps, "image", id="500", model="200"), *AREA, image=True)
    text, close = hello_layout()
    props(ET.SubElement(comps, "image", id="510", model="201"), *text, image=True)
    props(ET.SubElement(comps, "button", id="520", action=str(HELLO_CLOSE), text="Close"), *close)


def hello_text_image():
    w, h = AREA[2], 220
    img = Image.new("RGBA", (w, h))
    ImageDraw.Draw(img).text((w / 2, h / 2), "Hello BMW", font=font(110), fill="white", anchor="mm")
    return img


def background(with_effects, labels=True):
    w, h = AREA[2], AREA[3]
    img = Image.new("RGBA", (w, h))
    px = img.load()
    for y in range(h):                                  # deep navy, lighter towards the centre
        for x in range(w):
            d = ((x - w * 0.55) ** 2 / w ** 2 + (y - h * 0.45) ** 2 / h ** 2) ** 0.5
            k = max(0.0, 1.0 - d * 1.6)
            px[x, y] = (int(12 + 30 * k), int(24 + 50 * k), int(58 + 90 * k), 255)
    draw = ImageDraw.Draw(img)
    rnd = random.Random(20)
    for _ in range(170):                                # static stars
        x, y, r = rnd.uniform(0, w), rnd.uniform(0, h), rnd.choice((0.8, 1.0, 1.4, 1.9))
        a = rnd.randint(120, 255)
        draw.ellipse((x - r, y - r, x + r, y + r), fill=(255, 255, 255, a))
    if not labels:
        return img
    for i, c in enumerate(("#4fa8ff", "#1c4fa0")):     # title accent stripes
        draw.polygon([(20 + i * 12, 34), (30 + i * 12, 14), (37 + i * 12, 14), (27 + i * 12, 34)], fill=c)
    draw.text((50, 12), "F20 Tools", font=font(24), fill="white")
    ver = "v" + VERSION                                 # version, top-right corner
    vf = font(16, bold=False)
    draw.text((w - 24 - draw.textlength(ver, font=vf), 18), ver, font=vf, fill="#c8d4e6")
    small = font(13, bold=False)
    if with_effects:                                    # Tobi: no "CAR" heading (v1.0.1)
        draw.text((COLS[0], EFFECT_Y - 22), "SCREEN EFFECTS", font=small, fill="#c8d4e6")
    return img


def tile(on):
    img = Image.new("RGBA", (TILE_W, TILE_H))
    d = ImageDraw.Draw(img)
    d.rounded_rectangle((0, 0, TILE_W - 1, TILE_H - 1), radius=10, fill=(14, 22, 38, 225),
                        outline=(235, 240, 250, 255) if on else (60, 78, 104, 255), width=3 if on else 1)
    if on:
        d.rounded_rectangle((TILE_W // 2 - 22, 82, TILE_W // 2 + 22, 100), radius=9, fill="#e0533d")
    return img


def png(img):
    b = BytesIO()
    img.save(b, format="PNG")
    return b.getvalue()


def write_version_header():
    VERSION_H.write_text("// Generated by source/tools/make_f20tools.py from F20Tools-main/VERSION. Do not edit.\n"
                         "#ifndef F20_VERSION\n#define F20_VERSION \"%s\"\n#endif\n" % VERSION)


def build_images(with_effects, features=FEATURES, out=OUT):
    images = [(IMG_BG, background(with_effects)), (IMG_OFF, tile(False)), (IMG_ON, tile(True)), (IMG_PLAIN, tile(False))]
    if "hello" in features:
        images += [(IMG_HELLO_BG, background(with_effects, labels=False)), (IMG_HELLO_TEXT, hello_text_image())]
    with ZipFile(out / "F20Tools_ALL_Images.zip", "w", ZIP_DEFLATED) as z:
        for ident, img in images:
            z.writestr(ZipInfo(f"{ident}.png"), png(img), ZIP_DEFLATED)


def preview(path, with_effects, features=FEATURES):
    """Approximate mock-up: the real buttons are drawn by iDrive in its own style."""
    screen = Image.new("RGBA", (1280, 480), "black")
    screen.alpha_composite(background(with_effects), (AREA[0], AREA[1]))
    d = ImageDraw.Draw(screen)
    states = {"Snow": "On", "Rain": "Off", "Meteor shower": "Off", "Car picture": "Install from USB / restore",
              "Restart iDrive": "asks first", "Hello BMW": "show message"}
    for title, action, status, art, x, y in tiles(with_effects, features):
        on = states[title] == "On"
        screen.alpha_composite(tile(on), (x, y))
        d.text((x + TILE_W / 2, y + 40), title, font=font(22), fill="white", anchor="mm")
        if on:
            d.text((x + TILE_W / 2, y + 91), "On", font=font(12), fill="white", anchor="mm")
        else:
            d.text((x + TILE_W / 2, y + 88), states[title], font=font(14, False), fill="#d8e0ec", anchor="mm")
    if with_effects:
        d.multiline_text((AREA[0] + 850, AREA[1] + 320), "One effect at a time:\nchoosing one switches\nthe other off.",
                         font=font(15, False), fill="white")
    screen.convert("RGB").save(path)


def preview_hello(path):
    """Mock-up of state 102. Close is drawn focused, as iDrive should focus the only button."""
    screen = Image.new("RGBA", (1280, 480), "black")
    screen.alpha_composite(background(False, labels=False), (AREA[0], AREA[1]))
    text, close = hello_layout()
    screen.alpha_composite(hello_text_image(), (text[0], text[1]))
    b = Image.new("RGBA", (CLOSE_W, CLOSE_H))
    ImageDraw.Draw(b).rounded_rectangle((0, 0, CLOSE_W - 1, CLOSE_H - 1), radius=10, fill=(14, 22, 38, 225),
                                        outline=(235, 240, 250, 255), width=3)
    screen.alpha_composite(b, (close[0], close[1]))
    ImageDraw.Draw(screen).text((close[0] + CLOSE_W / 2, close[1] + CLOSE_H / 2), "Close", font=font(22),
                                fill="white", anchor="mm")
    screen.convert("RGB").save(path)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--with-effects", action="store_true")
    ap.add_argument("--preview")
    ap.add_argument("--variants", type=Path,
                    help="also write every feature choice for the installer: DIR/<restart|hello|restart+hello>/")
    a = ap.parse_args()
    build_xml(a.with_effects)
    build_images(a.with_effects)
    write_version_header()
    if a.variants:
        if a.with_effects:
            ap.error("--variants is only for the v1.0.1 page (no --with-effects yet)")
        for n in range(1, 1 << len(FEATURES)):
            chosen = [f for i, f in enumerate(FEATURES) if n >> i & 1]
            d = a.variants / variant_key(chosen)
            d.mkdir(parents=True, exist_ok=True)
            build_xml(False, chosen, d)
            build_images(False, chosen, d)
            if a.preview:
                p = Path(a.preview)
                preview(p.with_name(p.stem + "-variant-" + variant_key(chosen).replace("+", "-") + p.suffix), False, chosen)
        print("variants in", a.variants)
    if a.preview:
        preview(a.preview, a.with_effects)
        p = Path(a.preview)
        preview_hello(p.with_name(p.stem + "-hello" + p.suffix))
    print("F20 Tools v" + VERSION + ": wrote", OUT / "F20Tools.xml", "and F20Tools_ALL_Images.zip", "(with effects)" if a.with_effects else "(v0.1)")


if __name__ == "__main__":
    main()
