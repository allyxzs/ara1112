#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark violet dashboard, orange daily-minutes bars with
violet caps on days with a symptom note, KPI cards on the side.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ORANGE = (251, 146, 60)
ORANGE_DEEP = (249, 115, 22)
VIOLET = (167, 139, 250)
MINUTES = [25, 40, 15, 55, 30, 70, 20, 45, 60, 50]
NOTE_DAYS = {2, 6}  # indexes with a symptom note in the demo diary
DATES = ["12-08", "12-09", "12-10", "12-11", "12-12",
         "12-13", "12-14", "12-15", "12-16", "12-17"]


def font(size, bold=False):
    p = ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
         else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (21, 10, 34))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(21 + int(14 * y / H), 10 + int(6 * y / H), 34 + int(18 * y / H)))
    d.ellipse([-200, -240, 440, 300], fill=(124, 58, 237, 60))
    d.ellipse([840, 430, 1380, 920], fill=(249, 115, 22, 48))
    # top bar pills
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    d.text((72, 50), "ARA 1112 · Daily Movement Diary", font=font(25, True), fill=(255, 243, 232))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=ORANGE if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(30, 16, 51) if i == 0 else (237, 233, 254))
    d.text((52, 118), "Minutes per day · symptom notes in violet", font=font(29, True), fill=(255, 247, 237))
    # hero bar-chart panel
    d.rounded_rectangle([48, 180, 700, 690], 32, fill=(255, 255, 255, 16), outline=(255, 255, 255, 50), width=2)
    base, top = 620, 270
    slot = (660 - 84) / len(MINUTES)
    grow = 0.55 + 0.45 * t
    for i, m in enumerate(MINUTES):
        x = 84 + i * slot + slot * 0.16
        w = slot * 0.68
        h = (m / 70) * (base - top) * grow
        col = ORANGE_DEEP if i % 2 else ORANGE
        d.rounded_rectangle([x, base - h, x + w, base], 10, fill=col + (235,))
        if i in NOTE_DAYS:
            d.rounded_rectangle([x, base - h - 24, x + w, base - h - 8], 8, fill=VIOLET + (255,))
        label = str(m)
        tw = d.textlength(label, font=font(19, True))
        d.text((x + (w - tw) / 2, base - h - 52), label, font=font(19, True), fill=(255, 255, 255))
        dw = d.textlength(DATES[i], font=font(15))
        d.text((x + (w - dw) / 2, base + 12), DATES[i], font=font(15), fill=(196, 181, 253))
    d.line([(84, base), (664, base)], fill=VIOLET + (200,), width=3)
    # side KPI cards
    cards = [("TOTAL MINUTES", "410"), ("AVERAGE MIN/DAY", "41.0"),
             ("TREND", "up +48.5%"), ("SYMPTOM-NOTE DAYS", "2")]
    for i, (lab, val) in enumerate(cards):
        y = 180 + i * 132
        d.rounded_rectangle([732, y, 1152, y + 112], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
        d.text((762, y + 18), lab, font=font(18, True), fill=VIOLET)
        d.text((762, y + 48), val, font=font(38, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
