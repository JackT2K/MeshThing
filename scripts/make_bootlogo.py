#!/usr/bin/env python3
"""Create the custom 480x800 MeshThing boot splash and patch logo.dump."""
import sys, struct, zlib, random, math
from PIL import Image, ImageDraw, ImageFont, ImageFilter

W, H = 800, 480
S = 2  # supersample

def build_landscape():
    w, h = W * S, H * S
    # Base vertical gradient
    base = Image.new('RGB', (w, h), (7, 12, 11))
    top = (10, 19, 16); bot = (5, 9, 8)
    grad = Image.new('RGB', (1, h))
    gp = grad.load()
    for y in range(h):
        t = y / (h - 1)
        gp[0, y] = tuple(int(top[i] * (1 - t) + bot[i] * t) for i in range(3))
    base = grad.resize((w, h))

    # Soft green glow behind the wordmark
    glow = Image.new('RGBA', (w, h), (0, 0, 0, 0))
    gd = ImageDraw.Draw(glow)
    gd.ellipse([w*0.22, h*0.20, w*0.78, h*0.80], fill=(20, 120, 72, 95))
    glow = glow.filter(ImageFilter.GaussianBlur(150))
    base = Image.alpha_composite(base.convert('RGBA'), glow).convert('RGB')

    # Mesh constellation motif
    mesh = Image.new('RGBA', (w, h), (0, 0, 0, 0))
    md = ImageDraw.Draw(mesh)
    rnd = random.Random(424242)
    nodes = []
    # perimeter-biased nodes so the centre stays clean for the wordmark
    tries = 0
    while len(nodes) < 34 and tries < 4000:
        tries += 1
        x = rnd.uniform(w * 0.03, w * 0.97)
        y = rnd.uniform(h * 0.05, h * 0.95)
        if w * 0.14 < x < w * 0.86 and h * 0.30 < y < h * 0.78:
            continue
        if all((x - nx) ** 2 + (y - ny) ** 2 > (w * 0.09) ** 2 for nx, ny in nodes):
            nodes.append((x, y))
    # connect nearby nodes
    for i, (x1, y1) in enumerate(nodes):
        dists = sorted(((math.hypot(x2 - x1, y2 - y1), j) for j, (x2, y2) in enumerate(nodes) if j != i))
        for d, j in dists[:2]:
            x2, y2 = nodes[j]
            md.line([x1, y1, x2, y2], fill=(30, 215, 96, 34), width=3)
    for i, (x, y) in enumerate(nodes):
        r = 7 if i % 5 == 0 else 4
        col = (30, 215, 96, 120) if i % 5 == 0 else (120, 180, 156, 80)
        md.ellipse([x - r, y - r, x + r, y + r], fill=col)
    base = Image.alpha_composite(base.convert('RGBA'), mesh).convert('RGB')

    d = ImageDraw.Draw(base)
    bold_path = '/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf'
    reg_path = '/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf'

    # Fit wordmark to 1120px (at 2x) width
    target_w = 1120
    font = None
    for size in range(260, 120, -4):
        f = ImageFont.truetype(bold_path, size)
        total = d.textlength('MESH', font=f) + d.textlength('THING', font=f)
        if total <= target_w:
            font = f
            break
    wm1, wm2 = 'MESH', 'THING'
    w1 = d.textlength(wm1, font=font)
    w2 = d.textlength(wm2, font=font)
    total = w1 + w2 + 10
    x0 = (w - total) / 2
    asc, desc = font.getmetrics()
    text_h = asc + desc
    y0 = h * 0.50 - text_h * 0.58
    d.text((x0, y0), wm1, font=font, fill=(242, 251, 246, 255))
    d.text((x0 + w1 + 10, y0), wm2, font=font, fill=(30, 215, 96, 255))

    # Accent rule
    bar_y = int(y0 + text_h + h * 0.035)
    bar_w = 150
    d.rounded_rectangle([(w - bar_w) / 2, bar_y, (w + bar_w) / 2, bar_y + 8], radius=4, fill=(30, 215, 96, 255))

    # Tagline with letter spacing
    tag = 'MESHTASTIC ON CAR THING'
    tf = ImageFont.truetype(reg_path, 34)
    spacing = 7
    widths = [d.textlength(ch, font=tf) for ch in tag]
    tw = sum(widths) + spacing * (len(tag) - 1)
    tx = (w - tw) / 2
    ty = bar_y + 46
    for ch, cw in zip(tag, widths):
        d.text((tx, ty), ch, font=tf, fill=(150, 176, 166, 255))
        tx += cw + spacing

    # Small footer note
    ff = ImageFont.truetype(reg_path, 24)
    foot = 'off-grid mesh messenger'
    fw = d.textlength(foot, font=ff)
    d.text(((w - fw) / 2, h - 92), foot, font=ff, fill=(92, 116, 107, 255))

    return base.resize((W, H), Image.LANCZOS)

def to_bmp565(portrait_img, original_header):
    # portrait_img: 480x800 RGB, stored bottom-up RGB565 with original header
    w, h = portrait_img.size
    px = portrait_img.load()
    out = bytearray(original_header)
    for y in range(h - 1, -1, -1):
        for x in range(w):
            r, g, b = px[x, y]
            v = ((r >> 3) << 11) | ((g >> 2) << 5) | (b >> 3)
            out += struct.pack('<H', v)
    assert len(out) == len(original_header) + w * h * 2
    return bytes(out)

def patch_logo_dump(logo_path, new_bmp):
    data = bytearray(open(logo_path, 'rb').read())
    assert data[:4] == b'\0\0\0\0' and data[8:16] == b'AML_RES!'
    for base in (0x0, 0x400000):
        # entry 1 (bootup_spotify) at base+0x80, name at +0xa0
        e = base + 0x80
        assert data[e + 32:e + 46] == b'bootup_spotify'
        size, off = struct.unpack_from('<II', data, e + 8)
        assert size == len(new_bmp), (size, len(new_bmp))
        data[off:off + size] = new_bmp
        crc = zlib.crc32(new_bmp) & 0xffffffff
        struct.pack_into('<I', data, e + 24, crc)
    open(logo_path, 'wb').write(data)
    print('patched', logo_path)

if __name__ == '__main__':
    orig_logo = sys.argv[1]
    if len(sys.argv) > 2 and sys.argv[2] == '--extract-header':
        sys.exit(0)
    # Header + first payload from the original dump
    off, size = 0xbb994, 0xbb88a
    orig_bmp = open(orig_logo, 'rb').read()[off:off + size]
    header = orig_bmp[:138]
    land = build_landscape()
    land.save('/tmp/logo/logo-landscape.png')
    port = land.rotate(90, expand=True)  # CCW 90: stored orientation for the 480x800 portrait panel
    assert port.size == (480, 800)
    port.save('/tmp/logo/logo-portrait.png')
    bmp = to_bmp565(port, header)
    open('/tmp/logo/bootlogo.bmp', 'wb').write(bmp)
    # preview upright (what the user sees on the landscape screen)
    Image.open('/tmp/logo/bootlogo.bmp').convert('RGB').rotate(-90, expand=True).save('/tmp/logo/bootlogo-preview.png')
    if len(sys.argv) > 2 and sys.argv[2] == '--patch':
        patch_logo_dump(sys.argv[1], bmp)
