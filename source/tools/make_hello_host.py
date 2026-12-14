"""iDriveDeck add-ons in "iDrive Appearance": Hello BMW art + simulator mock-up (v1.0.1.4/v1.0.1.5, no QNX build).

    python3 tools/make_hello_host.py                       write the two page images into F20-release/hostpage/
    python3 tools/make_hello_host.py --preview XML ZIP OUT  draw a mock-up of a host XML + image zip
                                                           (page 100, the Hello page, the "Restart iDrive?" page)

The installer (F20-release/addons.go) puts these images and a few XML elements into the installed
DeckAppearance.xml / DeckAppearance_ALL_Images.zip on the car. Plan: docs/Hello BMW via iDriveDeck plan.md.
The host page is 700 px wide (iDriveDeck's standard NBT Evo pane), so the art is drawn for 700 x 440.
Needs Pillow. Style follows make_f20tools.py; host layout read from iDriveDeck (MIT).
"""
import argparse
import random
import sys
from io import BytesIO
from pathlib import Path
from xml.etree import ElementTree as ET
from zipfile import ZipFile

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT.parent / "F20-release" / "hostpage"
IMG_BG, IMG_TEXT = 59101, 59120
BG = (0, 8, 700, 440)          # x, y, w, h of the Hello page background inside the 700 px pane
TEXT = (0, 100, 700, 160)      # the "Hello BMW" text image


def font(size, bold=True):
    for name in (("DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"), "arialbd.ttf" if bold else "arial.ttf"):
        try:
            return ImageFont.truetype(name, size)
        except OSError:
            pass
    return ImageFont.load_default()


def background():
    w, h = BG[2], BG[3]
    img = Image.new("RGBA", (w, h))
    px = img.load()
    for y in range(h):                                  # deep navy, lighter towards the centre
        for x in range(w):
            d = ((x - w * 0.55) ** 2 / w ** 2 + (y - h * 0.45) ** 2 / h ** 2) ** 0.5
            k = max(0.0, 1.0 - d * 1.6)
            px[x, y] = (int(12 + 30 * k), int(24 + 50 * k), int(58 + 90 * k), 255)
    draw = ImageDraw.Draw(img)
    rnd = random.Random(20)
    for _ in range(110):                                # static stars
        x, y, r = rnd.uniform(0, w), rnd.uniform(0, h), rnd.choice((0.8, 1.0, 1.4, 1.9))
        draw.ellipse((x - r, y - r, x + r, y + r), fill=(255, 255, 255, rnd.randint(120, 255)))
    return img


def text_image():
    w, h = TEXT[2], TEXT[3]
    img = Image.new("RGBA", (w, h))
    ImageDraw.Draw(img).text((w / 2, h / 2), "Hello BMW", font=font(80), fill="white", anchor="mm")
    return img


def write_images(out=OUT):
    out.mkdir(parents=True, exist_ok=True)
    background().save(out / f"{IMG_BG}.png", format="PNG")
    text_image().save(out / f"{IMG_TEXT}.png", format="PNG")
    print(f"wrote {out / f'{IMG_BG}.png'} and {out / f'{IMG_TEXT}.png'}")


# ---------------------------------------------------------------- preview (simulator)

def xywh(el):
    p = {q.get("id"): int(q.get("value")) for q in el.iter("property") if q.get("value", "").lstrip("-").isdigit()}
    return p.get("20", 0), p.get("21", 0), p.get("9", 0), p.get("10", 0)


def draw_state(app, state_id, images, title, highlight=None):
    """Draw one hmiState the way the head unit lays it out (approximately): 700 x 460 pane under a title bar."""
    pane = Image.new("RGB", (700, 520), (18, 22, 30))
    d = ImageDraw.Draw(pane)
    d.rectangle((0, 0, 700, 58), fill=(32, 38, 50))
    d.text((20, 29), title, font=font(24), fill="white", anchor="lm")
    models = {m.get("id"): m.get("imageId") for m in app.find("models") if m.get("imageId")}
    state = app.find(f"hmiStates/hmiState[@id='{state_id}']")
    for c in state.find("components"):
        x, y, w, h = xywh(c)
        y += 60
        if c.tag == "image":
            name = f"{models.get(c.get('model'))}.png"
            if name in images:
                im = Image.open(BytesIO(images[name])).convert("RGBA").resize((max(w, 1), max(h, 1)))
                pane.paste(im, (x, y), im)
        elif c.tag == "button":
            on = c.get("id") == highlight
            d.rounded_rectangle((x, y, x + w, y + h), radius=6, fill=(44, 52, 68),
                                outline=(120, 190, 255) if on else (70, 82, 100), width=3 if on else 1)
            d.text((x + 16, y + h / 2), c.get("text", ""), font=font(20, False), fill="white", anchor="lm")
        elif c.tag == "label":
            fixed = c.get("text")
            d.text((x + 4, y + h / 2), fixed or "(status from model %s)" % c.get("model"), font=font(20 if fixed else 16, False),
                   fill="white" if fixed else "#8796ab", anchor="lm")
    return pane


def preview(xml_path, zip_path, out):
    """Page 100, then each add-on page that is in the XML (Hello BMW, "Restart iDrive?")."""
    app = ET.parse(xml_path).getroot().find("pluginApp")
    with ZipFile(zip_path) as z:
        images = {n: z.read(n) for n in z.namelist()}
    panels = [(draw_state(app, "100", images, app.get("text", "?")), "My Vehicle > iDrive Appearance (page 100)")]
    hello = app.find("hmiStates/hmiState[@text='Hello BMW']")
    if hello is not None:
        panels.append((draw_state(app, hello.get("id"), images, "Hello BMW", "520"),
                       "after pressing Hello BMW (page %s)" % hello.get("id")))
    restart = app.find("hmiStates/hmiState[@text='Restart iDrive?']")
    if restart is not None:
        panels.append((draw_state(app, restart.get("id"), images, "Restart iDrive?", "532"),
                       "after pressing Restart iDrive (page %s, starts on Cancel)" % restart.get("id")))
    sheet = Image.new("RGB", (len(panels) * 720 + 20, 580), (10, 12, 18))
    d = ImageDraw.Draw(sheet)
    for i, (pane, caption) in enumerate(panels):
        sheet.paste(pane, (20 + i * 720, 44))
        d.text((20 + i * 720, 22), caption, font=font(16, False), fill="#c8d4e6", anchor="lm")
    sheet.save(out)
    print(f"wrote {out}")


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--preview", nargs=3, metavar=("XML", "ZIP", "OUT"))
    a = ap.parse_args()
    if a.preview:
        preview(*a.preview)
    else:
        write_images()


if __name__ == "__main__":
    sys.exit(main())
