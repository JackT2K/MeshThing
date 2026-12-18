#!/usr/bin/env python3
"""Wrap 800x480 MeshThing screenshots (or GIF frames) in a Car Thing device frame."""
from PIL import Image, ImageDraw, ImageFilter, ImageFont
import sys, os, math

W, H = 1000, 600
S = 3
SCREEN = (36, 52, 800, 480)
BODY = (18, 34, 998, 566)
KNOB = (846, 184, 135)
SMALL_BTN = (896, 510, 15)
FONT_PATH = '/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf'
_BASE = None
_TOP = None
_RMASK = None


def vertical_gradient(size, top, bottom):
    w, h = size
    g = Image.new('RGB', (1, h))
    px = g.load()
    for y in range(h):
        t = y / max(1, h - 1)
        px[0, y] = tuple(int(top[i] * (1 - t) + bottom[i] * t) for i in range(3))
    return g.resize((w, h))


def radial_highlight(size, center, radius, color, max_alpha=80):
    w, h = size
    mask = Image.new('L', (w, h), 0)
    d = ImageDraw.Draw(mask)
    steps = 24
    for i in range(steps, 0, -1):
        t = i / steps
        r = radius * t
        a = int(max_alpha * (1 - t) ** 2)
        d.ellipse([center[0] - r, center[1] - r, center[0] + r, center[1] + r], fill=a)
    mask = mask.filter(ImageFilter.GaussianBlur(radius * 0.08))
    layer = Image.new('RGBA', (w, h), color + (0,))
    layer.putalpha(mask)
    return layer


def build_layers():
    global _BASE, _TOP, _RMASK
    if _BASE is not None:
        return
    sw, sh = W * S, H * S
    bg = Image.new('RGBA', (sw, sh), (7, 11, 10, 255))
    bg.alpha_composite(radial_highlight((sw, sh), (sw // 2, sh // 2), sw * 0.72, (26, 36, 33), max_alpha=70))

    bx0, by0, bx1, by1 = [v * S for v in BODY]
    shadow = Image.new('RGBA', (sw, sh), (0, 0, 0, 0))
    ImageDraw.Draw(shadow).rounded_rectangle(
        [bx0 - 4 * S, by0 + 7 * S, bx1 + 4 * S, by1 + 13 * S], radius=38 * S, fill=(0, 0, 0, 190))
    bg.alpha_composite(shadow.filter(ImageFilter.GaussianBlur(14 * S)))

    body_layer = Image.new('RGBA', (sw, sh), (0, 0, 0, 0))
    mask = Image.new('L', (sw, sh), 0)
    ImageDraw.Draw(mask).rounded_rectangle([bx0, by0, bx1, by1], radius=36 * S, fill=255)
    grad = vertical_gradient((bx1 - bx0, by1 - by0), (31, 36, 35), (12, 16, 15))
    body_layer.paste(grad, (bx0, by0), mask.crop((bx0, by0, bx1, by1)))
    bd = ImageDraw.Draw(body_layer)
    bd.rounded_rectangle([bx0, by0, bx1, by1], radius=36 * S, outline=(68, 80, 76, 255), width=2 * S)
    bd.rounded_rectangle([bx0 + 4 * S, by0 + 4 * S, bx1 - 4 * S, by1 - 4 * S], radius=32 * S,
                         outline=(20, 25, 24, 210), width=2 * S)
    bd.line([(bx0 + 38 * S, by0 + 2 * S), (bx1 - 52 * S, by0 + 2 * S)], fill=(78, 90, 86, 120), width=1 * S)
    try:
        font = ImageFont.truetype(FONT_PATH, 9 * S)
    except Exception:
        font = ImageFont.load_default()
    lx = (SCREEN[0] + 16) * S
    ly = (SCREEN[1] + SCREEN[3] + 12) * S
    for ch in 'CAR THING':
        bd.text((lx + 1 * S, ly + 1 * S), ch, font=font, fill=(0, 0, 0, 180))
        bd.text((lx, ly), ch, font=font, fill=(90, 104, 99, 255))
        lx += bd.textlength(ch, font=font) + 2 * S
    bg.alpha_composite(body_layer)

    # top preset buttons
    pre = Image.new('RGBA', (sw, sh), (0, 0, 0, 0))
    pd = ImageDraw.Draw(pre)
    for cx in (186, 254, 322, 390):
        x0, y0, x1, y1 = (cx - 17) * S, (BODY[1] - 7) * S, (cx + 17) * S, (BODY[1] + 4) * S
        pd.rounded_rectangle([x0 - 1 * S, y0 + 1 * S, x1 + 1 * S, y1 + 3 * S], radius=5 * S, fill=(0, 0, 0, 150))
        pd.rounded_rectangle([x0, y0, x1, y1], radius=5 * S, fill=(39, 46, 44, 255), outline=(72, 84, 80, 255), width=1 * S)
        pd.line([(x0 + 7 * S, y0 + 2 * S), (x1 - 7 * S, y0 + 2 * S)], fill=(91, 104, 99, 150), width=1 * S)
    bg.alpha_composite(pre)

    # screen bezel
    sx, sy, scw, sch = SCREEN
    bd2 = ImageDraw.Draw(bg)
    bd2.rounded_rectangle([(sx - 6) * S, (sy - 6) * S, (sx + scw + 6) * S, (sy + sch + 6) * S],
                          radius=15 * S, fill=(3, 6, 5, 255), outline=(44, 54, 50, 255), width=2 * S)

    # top overlay: glass border + small button + knob
    top = Image.new('RGBA', (sw, sh), (0, 0, 0, 0))
    ImageDraw.Draw(top).rounded_rectangle([sx * S, sy * S, (sx + scw) * S, (sy + sch) * S],
                                          radius=10 * S, outline=(70, 86, 80, 90), width=1 * S)

    cx, cy, rad = SMALL_BTN
    sb_shadow = Image.new('RGBA', (sw, sh), (0, 0, 0, 0))
    ImageDraw.Draw(sb_shadow).ellipse([(cx - rad + 2) * S, (cy - rad + 4) * S, (cx + rad + 2) * S, (cy + rad + 4) * S],
                                      fill=(0, 0, 0, 170))
    top.alpha_composite(sb_shadow.filter(ImageFilter.GaussianBlur(5 * S)))
    sd2 = ImageDraw.Draw(top)
    sd2.ellipse([(cx - rad) * S, (cy - rad) * S, (cx + rad) * S, (cy + rad) * S],
                fill=(35, 41, 39, 255), outline=(70, 82, 78, 255), width=2 * S)
    sd2.ellipse([(cx - rad + 3) * S, (cy - rad + 3) * S, (cx + rad - 3) * S, (cy + rad - 3) * S],
                fill=(20, 25, 24, 255), outline=(11, 14, 13, 255), width=1 * S)
    top.alpha_composite(radial_highlight((sw, sh), ((cx - rad * 0.3) * S, (cy - rad * 0.35) * S),
                                         rad * 0.6 * S, (105, 118, 112), max_alpha=55))

    kcx, kcy, kr = KNOB
    ks = Image.new('RGBA', (sw, sh), (0, 0, 0, 0))
    ImageDraw.Draw(ks).ellipse([(kcx - kr + 3) * S, (kcy - kr + 11) * S, (kcx + kr + 5) * S, (kcy + kr + 13) * S],
                               fill=(0, 0, 0, 200))
    top.alpha_composite(ks.filter(ImageFilter.GaussianBlur(12 * S)))

    kd = ImageDraw.Draw(top)
    kd.ellipse([(kcx - kr) * S, (kcy - kr) * S, (kcx + kr) * S, (kcy + kr) * S],
               fill=(8, 11, 10, 255), outline=(46, 56, 52, 255), width=2 * S)
    rmask2 = Image.new('L', (sw, sh), 0)
    ImageDraw.Draw(rmask2).ellipse([(kcx - kr + 3) * S, (kcy - kr + 3) * S, (kcx + kr - 3) * S, (kcy + kr - 3) * S], fill=255)
    rim = vertical_gradient((sw, sh), (55, 66, 62), (14, 18, 17)).convert('RGBA')
    rim.putalpha(rmask2)
    top.alpha_composite(rim)
    kd = ImageDraw.Draw(top)
    kd.ellipse([(kcx - kr + 15) * S, (kcy - kr + 15) * S, (kcx + kr - 15) * S, (kcy + kr - 15) * S],
               fill=(13, 17, 16, 255), outline=(60, 72, 67, 200), width=1 * S)
    face_r = kr - 23
    kd.ellipse([(kcx - face_r) * S, (kcy - face_r) * S, (kcx + face_r) * S, (kcy + face_r) * S],
               fill=(24, 30, 28, 255), outline=(40, 49, 46, 255), width=1 * S)
    hl2 = radial_highlight((sw, sh), ((kcx - face_r * 0.32) * S, (kcy - face_r * 0.38) * S),
                           face_r * 0.9 * S, (111, 127, 120), max_alpha=75)
    fmask = Image.new('L', (sw, sh), 0)
    ImageDraw.Draw(fmask).ellipse([(kcx - face_r) * S, (kcy - face_r) * S, (kcx + face_r) * S, (kcy + face_r) * S], fill=255)
    hl2.putalpha(Image.composite(hl2.split()[3], Image.new('L', (sw, sh), 0), fmask))
    top.alpha_composite(hl2)
    kd = ImageDraw.Draw(top)
    kd.ellipse([(kcx - face_r + 9) * S, (kcy - face_r + 9) * S, (kcx + face_r - 9) * S, (kcy + face_r - 9) * S],
               outline=(33, 41, 38, 180), width=1 * S)
    nx, ny = kcx, kcy - face_r + 17
    kd.rounded_rectangle([(nx - 3) * S, (ny - 8) * S, (nx + 3) * S, (ny + 5) * S], radius=3 * S,
                         fill=(123, 140, 133, 255), outline=(46, 56, 52, 255), width=1 * S)
    for a in range(200, 292, 4):
        ang = math.radians(a)
        rr2 = kr - 9
        px = kcx + math.cos(ang) * rr2
        py = kcy + math.sin(ang) * rr2
        kd.ellipse([(px - 1.4) * S, (py - 1.4) * S, (px + 1.4) * S, (py + 1.4) * S], fill=(118, 134, 127, 110))

    _RMASK = Image.new('L', (scw * S, sch * S), 0)
    ImageDraw.Draw(_RMASK).rounded_rectangle([0, 0, scw * S - 1, sch * S - 1], radius=10 * S, fill=255)
    _BASE = bg
    _TOP = top


def build_frame(screen_img):
    build_layers()
    sw, sh = W * S, H * S
    sx, sy, scw, sch = SCREEN
    out = _BASE.copy()
    scr = screen_img.convert('RGB').resize((scw * S, sch * S), Image.LANCZOS)
    out.paste(scr, (sx * S, sy * S), _RMASK)
    out.alpha_composite(_TOP)
    return out.convert('RGB').resize((W, H), Image.LANCZOS)


def main():
    if len(sys.argv) < 3:
        print('usage: frame_carthing.py input.png output.png [input2 output2 ...]')
        return 1
    args = sys.argv[1:]
    for i in range(0, len(args) - 1, 2):
        src = Image.open(args[i]).convert('RGB')
        if src.size != (SCREEN[2], SCREEN[3]):
            src = src.resize((SCREEN[2], SCREEN[3]), Image.LANCZOS)
        build_frame(src).save(args[i + 1], optimize=True)
    return 0


if __name__ == '__main__':
    sys.exit(main())
