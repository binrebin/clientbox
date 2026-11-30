"""Drawing helpers: cairo shapes, Pango text (Indic shaping), cast cutouts and line-art props."""
import math
from functools import lru_cache
from pathlib import Path
import cairo, gi, numpy as np
gi.require_version('Pango', '1.0'); gi.require_version('PangoCairo', '1.0')
from gi.repository import Pango, PangoCairo
from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
W, H, FLOOR = 2560, 1440, 1240

def rgb(h):
    return tuple(int(h[i:i+2], 16) / 255 for i in (0, 2, 4))
BG, CREAM, SKIN, LILAC, INK = rgb('131312'), rgb('f6ecdc'), rgb('e6d3bc'), rgb('dca8f0'), rgb('1b1a19')
FLOORC, MUTED, PANEL = rgb('fdfbea'), rgb('a8a29a'), rgb('1f1e1d')

def clamp(x, a=0.0, b=1.0): return max(a, min(b, x))
def ease(x):
    x = clamp(x); return x * x * (3 - 2 * x)
def pop(t, at, d=.45):
    """0 -> 1 eased, starting at time `at`."""
    return ease((t - at) / d)
def lerp(a, b, k): return a + (b - a) * k

def color(c, col, a=1.0): c.set_source_rgba(*col, a)

def rrect(c, x, y, w, h, r):
    r = min(r, w / 2, h / 2)
    c.new_sub_path()
    c.arc(x + w - r, y + r, r, -math.pi/2, 0); c.arc(x + w - r, y + h - r, r, 0, math.pi/2)
    c.arc(x + r, y + h - r, r, math.pi/2, math.pi); c.arc(x + r, y + r, r, math.pi, 3*math.pi/2)
    c.close_path()

def box(c, x, y, w, h, r=28, fill=PANEL, stroke=CREAM, lw=3.5, a=1.0, dash=False):
    if a <= 0: return
    rrect(c, x, y, w, h, r)
    if fill: color(c, fill, a); c.fill_preserve()
    if stroke:
        color(c, stroke, a); c.set_line_width(lw)
        c.set_dash([18, 13] if dash else []); c.stroke(); c.set_dash([])
    c.new_path()

def line(c, pts, col=CREAM, lw=4, a=1.0, dash=False):
    if a <= 0: return
    color(c, col, a); c.set_line_width(lw); c.set_line_cap(cairo.LINE_CAP_ROUND); c.set_line_join(cairo.LINE_JOIN_ROUND)
    c.set_dash([18, 13] if dash else [])
    c.move_to(*pts[0])
    for p in pts[1:]: c.line_to(*p)
    c.stroke(); c.set_dash([])

def dot(c, x, y, r, col=LILAC, a=1.0, stroke=False, lw=4):
    if a <= 0 or r <= 0: return
    c.new_path(); c.arc(x, y, r, 0, 2*math.pi); color(c, col, a)
    if stroke: c.set_line_width(lw); c.stroke()
    else: c.fill()

def text(c, s, x, y, size, col=CREAM, a=1.0, weight=400, align='center', width=None, font='Ubuntu'):
    """y is the vertical centre of the block. Returns (w, h)."""
    lay = PangoCairo.create_layout(c)
    fd = Pango.FontDescription(f'{font}, Noto Sans, Noto Sans Tamil, Noto Sans Devanagari, Noto Sans Malayalam')
    fd.set_absolute_size(size * Pango.SCALE); fd.set_weight(Pango.Weight(weight))
    lay.set_font_description(fd); lay.set_text(s, -1)
    if width:
        lay.set_width(int(width * Pango.SCALE)); lay.set_wrap(Pango.WrapMode.WORD)
        lay.set_alignment({'center': Pango.Alignment.CENTER, 'left': Pango.Alignment.LEFT, 'right': Pango.Alignment.RIGHT}[align])
    w, h = lay.get_pixel_size()
    if a <= 0: return w, h
    box_w = width or w
    ox = x - {'center': box_w / 2, 'left': 0, 'right': box_w}[align]
    c.move_to(ox, y - h / 2); color(c, col, a); PangoCairo.show_layout(c, lay); c.new_path()
    return w, h

def chip(c, s, x, y, size=38, a=1.0, fill=PANEL, col=CREAM, stroke=LILAC, dash=False, weight=500, rise=True):
    if a <= 0: return 0
    w, h = text(c, s, 0, 0, size, a=0, weight=weight)
    y2 = y + (1 - a) * 26 if rise else y
    box(c, x - w/2 - 34, y2 - h/2 - 16, w + 68, h + 32, 99, fill, stroke, 3, a, dash)
    text(c, s, x, y2, size, col, a, weight)
    return w + 68

# ---------------------------------------------------------------- cast
_meta = {l.split()[0]: tuple(map(int, l.split()[1:])) for l in (ROOT / 'assets/cast/meta.txt').read_text().split('\n') if l}

def src_box(i): return _meta[f'c{i}']

@lru_cache(maxsize=160)
def sprite(i, h):
    im = Image.open(ROOT / f'assets/cast/c{i}.png')
    im = im.resize((max(1, round(im.width * h / im.height)), h), Image.LANCZOS)
    a = np.array(im).astype(np.uint16)
    out = np.empty((im.height, im.width, 4), np.uint8)
    al = a[..., 3:4]
    out[..., :3] = (a[..., 2::-1] * al + 127) // 255
    out[..., 3] = al[..., 0]
    surf = cairo.ImageSurface.create_for_data(memoryview(out), cairo.FORMAT_ARGB32, im.width, im.height)
    return surf, out

def person_size(i, s):
    x0, y0, x1, y1 = src_box(i)
    return (x1 - x0) * s, (y1 - y0) * s

def person(c, i, cx, bottom=FLOOR, s=5.4, a=1.0, t=0.0, talk=0.0, dim=0.0, breathe=True):
    """Draw cast member i, `s` screen pixels per source pixel. talk 0..1 adds the lilac ring and waves."""
    if a <= 0: return
    w, h = person_size(i, s)
    bob = 1 + (math.sin(t * 1.7 + i) * .004 if breathe else 0) + talk * math.sin(t * 9) * .003
    hx, hy, r = cx, bottom - h * .66, h * .40
    if talk > 0:
        g = cairo.RadialGradient(hx, hy, r * .2, hx, hy, r * 1.45)
        g.add_color_stop_rgba(0, *LILAC, .30 * talk * a); g.add_color_stop_rgba(1, *LILAC, 0)
        c.set_source(g); c.rectangle(hx - 2*r, hy - 2*r, 4*r, bottom - hy + 2*r); c.fill()
        c.save(); c.rectangle(0, 0, W, bottom); c.clip()
        c.new_path(); c.arc(hx, hy, r * 1.08, 0, 2*math.pi); color(c, LILAC, .55 * talk * a); c.set_line_width(4); c.stroke()
        for k in range(3):
            ph = (t * 1.3 + k / 3) % 1
            for side in (-1, 1):
                c.new_path()
                mid = 0 if side > 0 else math.pi
                c.arc(hx, hy, r * (1.16 + ph * .34), mid - .38, mid + .38)
                color(c, LILAC, (1 - ph) * talk * a); c.set_line_width(6); c.stroke()
        c.restore()
    sh = max(8, int(round(h)))
    surf, _ = sprite(i, sh)
    c.save()
    c.translate(cx, bottom); c.scale(h / sh, h / sh * bob)
    c.translate(-surf.get_width() / 2, -sh)
    c.set_source_surface(surf, 0, 0); c.get_source().set_filter(cairo.FILTER_BILINEAR)
    c.paint_with_alpha(a * (1 - .68 * dim))
    c.restore()

# ---------------------------------------------------------------- props
def wave(c, x0, x1, y, t, amp=40, a=1.0, prog=1.0, lw=6, strands=3):
    if a <= 0 or prog <= 0: return
    xe = lerp(x0, x1, clamp(prog))
    for k in range(strands):
        pts, x = [], x0
        while x <= xe:
            u = (x - x0) / max(x1 - x0, 1)
            env = math.sin(math.pi * clamp(u)) ** .7
            pts.append((x, y + env * amp * (1 - k * .25) * math.sin(u * (22 + 7*k) - t * (5 + k)) * (.65 + .35 * math.sin(u * 9 + t * 2 + k))))
            x += 8
        if len(pts) > 1: line(c, pts, LILAC, lw - k * 1.6, a * (1 - k * .3))

def qr(c, x, y, size, a=1.0):
    """Decorative pattern only; deliberately not a scannable code."""
    box(c, x - 18, y - 18, size + 36, size + 36, 18, CREAM, None, a=a)
    n = 21; u = size / n
    def finder(i, j):
        c.rectangle(x+i*u, y+j*u, 7*u, 7*u); color(c, INK, a); c.fill()
        c.rectangle(x+(i+1)*u, y+(j+1)*u, 5*u, 5*u); color(c, CREAM, a); c.fill()
        c.rectangle(x+(i+2)*u, y+(j+2)*u, 3*u, 3*u); color(c, INK, a); c.fill()
    for i in range(n):
        for j in range(n):
            if (i < 8 and j < 8) or (i > 12 and j < 8) or (i < 8 and j > 12): continue
            if (i*7 + j*13 + i*j*3) % 5 < 2: c.rectangle(x+i*u, y+j*u, u+.5, u+.5)
    color(c, INK, a); c.fill()
    finder(0, 0); finder(14, 0); finder(0, 14)

def icon(c, kind, x, y, s=60, col=LILAC, a=1.0):
    """Line icons centred at (x, y), roughly s pixels across."""
    if a <= 0: return
    lw = max(3, s * .075); h = s / 2
    def L(*p, d=False): line(c, [(x + px*h, y + py*h) for px, py in p], col, lw, a, d)
    def R(px, py, w, ht, r): box(c, x+px*h, y+py*h, w*h, ht*h, r*h, None, col, lw, a)
    def C(px, py, r): dot(c, x+px*h, y+py*h, r*h, col, a, True, lw)
    def A(px, py, r, a0, a1):
        c.new_path(); c.arc(x+px*h, y+py*h, r*h, a0, a1); color(c, col, a); c.set_line_width(lw); c.stroke()
    if kind in ('phone-app', 'android', 'apple'):
        R(-.55, -1, 1.1, 2, .22); L((-.18, .72), (.18, .72))
    elif kind == 'call':
        c.save(); c.translate(x, y); c.rotate(-.75); box(c, -.28*h, -h, .56*h, 2*h, .28*h, None, col, lw, a); c.restore()
        A(.12, -.12, .72, -1.35, .15); A(.12, -.12, 1.02, -1.35, .15)
    elif kind == 'mic':
        R(-.3, -1, .6, 1.25, .3); A(0, -.05, .62, 0, math.pi); L((0, .57), (0, 1)); L((-.35, 1), (.35, 1))
    elif kind == 'qr':
        for px, py in ((-1, -1), (.2, -1), (-1, .2)): R(px, py, .8, .8, .1)
        R(.3, .3, .25, .25, .02); R(.75, .75, .2, .2, .02)
    elif kind == 'web':
        C(0, 0, 1); L((-1, 0), (1, 0)); L((0, -1), (0, 1))
        c.save(); c.translate(x, y); c.scale(.5, 1); dot(c, 0, 0, h, col, a, True, lw*1.4); c.restore()
    elif kind in ('sms', 'chat', 'whatsapp'):
        R(-1, -.75, 2, 1.4, .45); L((-.45, .65), (-.65, 1), (-.05, .65))
        for px in (-.45, 0, .45): dot(c, x+px*h, y-.05*h, .1*h, col, a)
    elif kind == 'speaker':
        L((-.9, -.35), (-.45, -.35), (.1, -.85), (.1, .85), (-.45, .35), (-.9, .35), (-.9, -.35))
        A(.15, 0, .45, -.9, .9); A(.15, 0, .82, -.9, .9)
    elif kind == 'dash':
        R(-1, -.8, 2, 1.45, .15); L((-.55, .3), (-.55, 0)); L((0, .3), (0, -.45)); L((.55, .3), (.55, -.2)); L((-.45, .95), (.45, .95))
    elif kind == 'map':
        A(0, -.3, .62, math.pi*.82, math.pi*2.18); L((-.53, .01), (0, 1), (.53, .01)); C(0, -.3, .22)
    elif kind == 'check':
        L((-.7, .05), (-.2, .55), (.75, -.5))
    elif kind == 'cross':
        L((-.55, -.55), (.55, .55)); L((.55, -.55), (-.55, .55))
    elif kind == 'lock':
        R(-.7, -.1, 1.4, 1.05, .16); A(0, -.1, .45, math.pi, 2*math.pi)
    elif kind == 'ticket':
        R(-1, -.65, 2, 1.3, .18); L((.35, -.6), (.35, .6), d=False); L((-.65, -.2), (.05, -.2)); L((-.65, .2), (-.2, .2))
    elif kind == 'noise':
        L((-1, 0), (-.7, -.5), (-.4, .6), (-.1, -.85), (.2, .7), (.5, -.4), (.75, .2), (1, 0))
    elif kind == 'lang':
        text(c, 'अ A அ', x, y, s*.42, col, a, 700)
    elif kind == 'words':
        for py, e in ((-.55, .9), (-.1, .6), (.35, .8), (.8, .3)): L((-.9, py), (e, py))
    elif kind == 'idea':
        C(0, -.25, .62); L((-.28, .55), (.28, .55)); L((-.2, .85), (.2, .85))

def star(c, x, y, r, col=LILAC, a=1.0, fill=True):
    if a <= 0: return
    c.new_path()
    for k in range(10):
        rr = r if k % 2 == 0 else r * .45; an = -math.pi/2 + k * math.pi/5
        (c.move_to if k == 0 else c.line_to)(x + rr*math.cos(an), y + rr*math.sin(an))
    c.close_path(); color(c, col, a)
    if fill: c.fill()
    else: c.set_line_width(3.5); c.stroke()

def phone(c, x, y, w, h, a=1.0):
    box(c, x, y, w, h, 52, INK, CREAM, 6, a)
    box(c, x + w/2 - 60, y + 20, 120, 24, 12, CREAM, None, a=a * .5)

def orb(c, x, y, r, t, talk=0.0, a=1.0, label='GloveBox agent'):
    if a <= 0: return
    g = cairo.RadialGradient(x, y, r*.1, x, y, r*1.7)
    g.add_color_stop_rgba(0, *LILAC, (.45 + .25*talk) * a); g.add_color_stop_rgba(1, *LILAC, 0)
    c.set_source(g); c.arc(x, y, r*1.7, 0, 2*math.pi); c.fill()
    for k in range(3):
        pts = []
        for n in range(97):
            an = n / 96 * 2 * math.pi
            rr = r * (1 - k*.13) + math.sin(an*(5+k*2) + t*(3+k)) * r * (.025 + .08*talk)
            pts.append((x + rr*math.cos(an), y + rr*math.sin(an)))
        line(c, pts, LILAC if k != 1 else CREAM, 5 - k, a * (1 - k*.22))
    for n in range(7):
        bh = r * (.08 + talk * .32 * abs(math.sin(t*8 + n*1.3)))
        line(c, [(x + (n-3)*r*.15, y - bh), (x + (n-3)*r*.15, y + bh)], CREAM, 9, a)
    if label: text(c, label, x, y + r*1.45, 36, CREAM, a, 500)
