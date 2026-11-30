"""Draft 3 scenes (SCRIPT_v3.md). Each takes (c, t, q): local time and the scene's voice cues."""
import math
from draw import *
from scenes import at, talking, heading, bubble, lineup, MID, NOTICE

# ---------------------------------------------------------------- small props
def teacup(c, x, y, s, a, t):
    h = s / 2
    line(c, [(x-h*.7, y-h*.1), (x-h*.5, y+h*.65), (x+h*.4, y+h*.65), (x+h*.6, y-h*.1), (x-h*.7, y-h*.1)], LILAC, 7, a)
    dot(c, x+h*.76, y+h*.2, h*.22, LILAC, a, True, 7)
    line(c, [(x-h*.9, y+h*.85), (x+h*.8, y+h*.85)], LILAC, 7, a)
    for k in (-.35, .15):
        line(c, [(x+k*h + math.sin(n*.9 + t*4)*h*.08, y-h*.25 - n*h*.11) for n in range(7)], CREAM, 5, a)

def scissors(c, x, y, s, a):
    h = s / 2
    for k in (-1, 1):
        line(c, [(x + k*h*.55, y - h*.75), (x - k*h*.3, y + h*.3)], LILAC, 8, a)
        dot(c, x - k*h*.46, y + h*.53, h*.26, LILAC, a, True, 8)

def mixer(c, x, y, s, a):
    h = s / 2
    line(c, [(x-h*.5, y-h*.75), (x-h*.35, y+h*.15), (x+h*.35, y+h*.15), (x+h*.5, y-h*.75), (x-h*.5, y-h*.75)], LILAC, 7, a)
    line(c, [(x-h*.28, y-h*.95), (x+h*.28, y-h*.95)], LILAC, 9, a)
    box(c, x-h*.6, y+h*.22, h*1.2, h*.65, h*.15, None, LILAC, 7, a)
    dot(c, x, y+h*.55, h*.11, LILAC, a)

def thought(c, x, y, label, draw, a):
    if a <= 0: return
    y += (1 - a) * 40
    box(c, x-165, y-150, 330, 300, 60, PANEL, CREAM, 4, a)
    draw(c, x, y-35)
    text(c, label, x, y+100, 40, CREAM, a, 700)
    dot(c, x-20, y+185, 20, CREAM, a, True, 4); dot(c, x-45, y+232, 11, CREAM, a, True, 3)

def street(c, a):
    """Line-art shopfronts behind the explorers."""
    for n in range(6):
        x = 60 + n * 415; top = 640 + (n % 3) * 55
        line(c, [(x, FLOOR), (x, top), (x+360, top), (x+360, FLOOR)], MUTED, 3, a * .35)
        for k in range(6):
            c.new_path(); c.arc(x + 30 + k*60, top + 75, 30, 0, math.pi); color(c, MUTED, a*.35); c.set_line_width(3); c.stroke()
        line(c, [(x, top+75), (x+360, top+75)], MUTED, 3, a * .35)
        box(c, x+110, top+170, 140, FLOOR-top-170, 8, None, MUTED, 3, a * .3)

def soundbox(c, x, y, a, live, t):
    box(c, x-250, y-250, 500, 520, 70, PANEL, LILAC, 5, a, True)
    dot(c, x, y-55, 135, CREAM, a, True, 5)
    for r in (100, 65, 30): dot(c, x, y-55, r, MUTED, a, True, 4)
    for n in range(9):
        bh = 8 + live * 46 * abs(math.sin(t*9 + n*1.1))
        line(c, [(x-120+n*30, y+160-bh), (x-120+n*30, y+160+bh)], LILAC, 10, a)
    for k in range(3):
        ph = (t*1.2 + k/3) % 1
        for side in (0, math.pi):
            c.new_path(); c.arc(x, y-55, 280 + ph*80, side-.35, side+.35); color(c, LILAC, (1-ph)*live*a); c.set_line_width(7); c.stroke()

# ---------------------------------------------------------------- scenes
def s1(c, t, q):
    heading(c, 'Out to explore', pop(t, .4))
    street(c, pop(t, 0, 1.2))
    n_ = talking(t, q, 'neha')
    for i, x, start in ((12, 430, .3), (10, 930, .6), (5, 1580, .9), (1, 2130, 1.2)):
        a = pop(t, start, .7)
        person(c, i, x + (1-a) * (-160 if x < W/2 else 160), FLOOR, 4.25, a, t, n_ if i == 5 else 0)
    d = q['a']['d']; s = at(q, 'a')
    gone = 1 - pop(t, at(q, 'neha') - .4, .4)
    thought(c, 520, 430, 'Best tea', lambda c, x, y: teacup(c, x, y, 150, pop(t, s + d*.42) * gone, t), pop(t, s + d*.42) * gone)
    thought(c, 1120, 400, 'Best tailor', lambda c, x, y: scissors(c, x, y, 140, pop(t, s + d*.62) * gone), pop(t, s + d*.62) * gone)
    thought(c, 2150, 430, 'Best mixer', lambda c, x, y: mixer(c, x, y, 140, pop(t, s + d*.8) * gone), pop(t, s + d*.8) * gone)
    bubble(c, 'Where’s the best tea around here?', 1580, 480, 900, pop(t, at(q, 'neha')), 56)

def s2(c, t, q):
    heading(c, 'Which review can you trust?', pop(t, .2))
    person(c, 5, W/2, FLOOR, 5.3, pop(t, .1), t)
    old = pop(t, at(q, 'a') + q['a']['d'] * .6, 2.2)
    cards = [(430, 420, 'Great tea!'), (330, 760, 'Loved it'), (640, 1050, 'Very good'),
             (2130, 420, 'Best tailor'), (2230, 760, 'Quick repair'), (1920, 1050, 'Nice shop')]
    aged = rgb('b59a6a')
    for n, (x, y, words) in enumerate(cards):
        a = pop(t, .4 + n * .28)
        face = tuple(lerp(p, o, old) for p, o in zip(CREAM, aged))
        yy = y + math.sin(t*1.4 + n) * 10 + (1-a) * 50
        box(c, x-270, yy-95, 540, 190, 30, face, None, a=a)
        text(c, words, x, yy-38, 44, INK, a, 700)
        for k in range(5): star(c, x - 132 + k*66, yy + 38, 28, INK, a)
        k2 = pop(t, at(q, 'a') + q['a']['d'] * .6 + n * .15)
        chip(c, 'How old?', x + 170, yy - 100, 30, k2, fill=INK)
    for n in range(7):   # calendar pages flying past
        k = pop(t, at(q, 'a') + 1.2 + n * .35, 2.6)
        if 0 < k < 1:
            x = lerp(700 + n*60, 1900 + n*40, k); y = 330 + 150*math.sin(k*3 + n) + n*30
            c.save(); c.translate(x, y); c.rotate(k * 5 + n)
            box(c, -55, -65, 110, 130, 12, PANEL, CREAM, 4, math.sin(math.pi*k))
            line(c, [(-55, -30), (55, -30)], CREAM, 4, math.sin(math.pi*k)); c.restore()
    chip(c, 'Old opinions should fade with time', W/2, 1190, 46, pop(t, at(q, 'b') + 1.8), fill=LILAC, col=INK)

def s3(c, t, q):
    heading(c, 'Just call and talk', pop(t, .1))
    a = pop(t, .3, .7)
    box(c, 140, 340, 560, 720, 44, PANEL, LILAC, 5, a, True)
    text(c, 'GloveBox', 420, 420, 60, CREAM, a, 700)
    qr(c, 250, 515, 340, a)
    text(c, 'Scan and tell us', 420, 955, 46, CREAM, a, 500)
    chip(c, 'Counter box: concept', 420, 1140, 32, a, dash=True)
    person(c, 9, 1010, FLOOR, 5.2, pop(t, .6), t)
    s = at(q, 'b')
    scan = pop(t, s, .5) * (1 - pop(t, s + 1.8))
    for k in range(4):
        ph = (t*.9 + k/4) % 1
        x = lerp(880, 650, ph); line(c, [(x, 690 - 100*ph), (x, 690 + 100*ph)], LILAC, 5, scan*(1-ph))
    tiles = [('web', 'Web page', s + 2.0, 1660, 430), ('phone-app', 'Android and Apple apps', s + 3.2, 2200, 430),
             ('call', 'Phone call', s + 1.4, 1660, 760), ('call', 'Shared number: planned', s + 4.9, 2200, 760)]
    for n, (ic, name, start, x, y) in enumerate(tiles):
        a2 = pop(t, .7 + n * .15); on = pop(t, start)
        dashed = name.startswith('Shared')
        box(c, x-240, y-145, 480, 290, 40, PANEL, LILAC if on > .5 else MUTED, 3 + 3*on, a2, dashed)
        icon(c, ic, x, y-40, 110, LILAC if on > .5 else MUTED, a2)
        text(c, name, x, y+85, 36, CREAM, a2, 700, width=440)
    v = pop(t, at(q, 'c'))
    box(c, 1420, 960 + (1-v)*50, 1020, 190, 36, INK, LILAC, 4, v, True)
    icon(c, 'mic', 1520, 1055 + (1-v)*50, 84, LILAC, v)
    text(c, 'Voice message in the app', 1620, 1025 + (1-v)*50, 44, CREAM, v, 700, 'left')
    text(c, 'Does not count until the sender is verified', 1620, 1090 + (1-v)*50, 32, MUTED, v, 400, 'left')

def two_line(c, x, y, w, own, english, a, fill=CREAM, size=54):
    if a <= 0: return
    _, h1 = text(c, own, 0, 0, size, a=0, weight=700, width=w-80)
    _, h2 = text(c, english, 0, 0, size*.7, a=0, width=w-80)
    y += (1-a) * 30; total = h1 + h2 + 14
    box(c, x-w/2, y-total/2-32, w, total+64, 40, fill, None, a=a)
    text(c, own, x, y - total/2 + h1/2, size, INK, a, 700, width=w-80)
    text(c, english, x, y + total/2 - h2/2, size*.7, rgb('4a4642'), a, 400, width=w-80)

def s4(c, t, q):
    other = pop(t, at(q, 'b') - .35, .6)
    A = 1 - other
    heading(c, 'One simple question', pop(t, .2) * A)
    ag = max(talking(t, q, k) for k in ('greet', 'ask', 'thanks'))
    rv = talking(t, q, 'reply')
    person(c, 9, 470, FLOOR, 5.6, pop(t, .2) * A, t, rv)
    orb(c, 2130, 780, 200, t, ag, A * pop(t, .3))
    wave(c, 900, 1800, 780, t, 24 + 80 * max(ag, rv), .4 * A * (1 - pop(t, at(q, 'a'))))
    g = (1 - pop(t, at(q, 'ask') - .3, .3))
    two_line(c, 1500, 400, 1350, 'നമസ്കാരം, ഇത് ഗ്ലവ്ബോക്സ്.', 'Hello, this is GloveBox. This call is recorded.', pop(t, at(q, 'greet')) * g)
    n = pop(t, at(q, 'greet') + 2.2) * (1 - pop(t, at(q, 'reply') - .3))
    box(c, 850, 920, 920, 290, 28, PANEL, MUTED, 3, n)
    text(c, NOTICE, 1310, 1065, 34, CREAM, n, width=830)
    k = pop(t, at(q, 'ask')) * (1 - pop(t, at(q, 'reply') - .3, .3))
    if k > 0:
        two_line(c, 1330, 375, 1500, 'എങ്ങനെയുണ്ട് മീനയുടെ ഷോപ്പ്?', '“Enganeyund Meenayude shop?” · How is Meena’s shop?', k, size=78)
    r = pop(t, at(q, 'reply')) * (1 - pop(t, at(q, 'a') - .3, .3))
    d = q['reply']['d']
    lines = [('ഞാൻ അവിടുന്ന് ഒരു മിക്സി വാങ്ങി.', 'I bought a mixer there.', 0),
             ('അത് നല്ലതായിരുന്നു.', 'It was good.', .38),
             ('പക്ഷേ ഡെലിവറി കുറച്ചുകൂടി നന്നാക്കണം.', 'But the delivery should be better.', .58)]
    for j, (ml, en, frac) in enumerate(lines):
        two_line(c, 1300, 360 + j * 215, 1200, ml, en, pop(t, at(q, 'reply') + d * frac) * r, size=46)
    th = pop(t, at(q, 'thanks')) * (1 - pop(t, at(q, 'a') - .3, .3))
    two_line(c, 1620, 400, 520, 'നന്ദി!', 'Thank you!', th, LILAC, 70)
    m = pop(t, at(q, 'a')) * A
    for j, (label, delay) in enumerate((('✕  No forms', 0), ('✕  No star buttons', 1.1), ('✓  Your own words', 3.3))):
        chip(c, label, 1310, 430 + j * 190, 62, pop(t, at(q, 'a') + delay) * m,
             fill=LILAC if j == 2 else PANEL, col=INK if j == 2 else CREAM)
    if other > 0:
        heading(c, 'The goal: any Indian language', other)
        for j, (i, x, line_, lang) in enumerate(((2, 470, 'உங்கள் சேவை ரொம்ப நல்லா இருக்கு.', 'Tamil'),
                                                 (12, 1280, 'आपकी सेवा बहुत अच्छी है।', 'Hindi'),
                                                 (9, 2090, 'അത് നല്ലതായിരുന്നു.', 'Malayalam'))):
            a = pop(t, at(q, 'b') - .3 + j * .3, .6)
            person(c, i, x, FLOOR + (1-a)*90, 4.7, a, t, .5 * a)
            bubble(c, line_, x, 360, 700, a, 44)
            chip(c, lang, x, 520, 32, a)

def s5(c, t, q):
    heading(c, 'From voice to score', pop(t, .1), 150)
    a = pop(t, .3)
    wave(c, 90, 620, 690, t, 110, a * (1 - .5 * pop(t, at(q, 'b'))), (t - .3) / 1.2)
    text(c, 'Ravi’s voice', 355, 880, 40, MUTED, a)
    text(c, '›', 690, 690, 120, LILAC, pop(t, at(q, 'a')))
    tx = pop(t, at(q, 'a') + .3, .6)
    box(c, 770, 320, 1000, 760, 40, PANEL, CREAM, 4, tx)
    text(c, 'SPEECH TO TEXT', 1270, 385, 30, LILAC, tx, 700)
    s = at(q, 'b')
    rows = [('ഞാൻ അവിടുന്ന് ഒരു മിക്സി വാങ്ങി.', 'I bought a mixer there.', None),
            ('അത് നല്ലതായിരുന്നു.', 'It was good.', s + 2.9),
            ('പക്ഷേ ഡെലിവറി കുറച്ചുകൂടി നന്നാക്കണം.', 'But the delivery should be better.', s + 4.3)]
    for j, (ml, en, hl) in enumerate(rows):
        y = 510 + j * 210
        k = pop(t, at(q, 'a') + .5 + j * .45)
        mark = pop(t, hl) if hl else 0
        if mark > 0: box(c, 810, y - 62, 920 * mark, 150, 24, LILAC, None, a=.95)
        col = INK if mark > .5 else CREAM
        text(c, ml, 1270, y - 12, 38, col, k, 700)
        text(c, en, 1270, y + 50, 34, col, k)
    for label, st, y in (('Liked: the mixer', s + 3.2, 400), ('Suggestion: better delivery', s + 4.7, 530)):
        chip(c, label, 2150, y, 42, pop(t, st), fill=LILAC, col=INK)
    d = pop(t, s + 5.2, .5)
    cx, cy = 2150, 840
    dot(c, cx, cy, 175, MUTED, d * .45, True, 26)
    fill = pop(t, s + 5.6, 1.2)
    if d > 0 and fill > 0:
        c.new_path(); c.arc(cx, cy, 175, -math.pi/2, -math.pi/2 + 2*math.pi*.8*fill); color(c, LILAC, d); c.set_line_width(26); c.stroke()
    text(c, f'{int(round(4*fill))}/5' if fill > 0 else '–', cx, cy - 15, 110, CREAM, d, 700)
    text(c, 'AI score (example)', cx, cy + 75, 32, MUTED, d)
    chip(c, 'You never choose a number', 2150, 1110, 42, pop(t, at(q, 'c')))
    text(c, 'Not announced to the caller. AI accuracy on real calls is not yet tested.', 1000, 1175, 32, MUTED, pop(t, 1.0))

def s6(c, t, q):
    heading(c, 'Meena hears it', pop(t, .1), 150)
    a = pop(t, .3)
    hide = pop(t, at(q, 'a') + 2.5, 1.0)
    box(c, 90, 400, 500, 560, 40, PANEL, CREAM, 4, a)
    text(c, 'The caller', 340, 465, 40, CREAM, a, 700)
    person(c, 9, 340, 805, 1.95, a * (1 - .93 * hide), t)
    text(c, 'Name  ·  Phone number', 340, 855, 34, CREAM, a * (1 - hide))
    for k in range(3): line(c, [(190 + k*110, 855), (260 + k*110, 855)], MUTED, 16, a * hide)
    dot(c, 340, 640, 90, INK, hide); dot(c, 340, 640, 90, LILAC, hide, True, 6); icon(c, 'lock', 340, 640, 92, LILAC, hide)
    text(c, 'Stays behind', 340, 915, 32, LILAC, hide, 700)
    live = talking(t, q, 'box')
    sp = pop(t, at(q, 'b') + .5, .6); wa = pop(t, at(q, 'b') + 2.3, .6)
    for end, k in (((760, 640), sp), ((1560, 640), wa)):
        if k > 0 and end[0] < 1000:
            line(c, [(600, 640), (lerp(600, 760, k), 640)], LILAC, 7, k)
    travel = (t * .8) % 1
    if hide > 0: dot(c, lerp(600, 760, travel), 640, 14, LILAC, hide * (1 - travel * .5))
    soundbox(c, 1040, 610, sp, live, t)
    text(c, 'Soundbox', 1040, 940, 48, CREAM, sp, 700); text(c, 'planned', 1040, 1000, 32, MUTED, sp)
    chip(c, 'or', 1420, 640, 52, wa)
    px = 1560
    phone(c, px, 340 + (1-wa)*60, 480, 640, wa)
    y = 340 + (1-wa)*60
    text(c, 'WhatsApp', px + 240, y + 110, 40, CREAM, wa, 700)
    text(c, 'GloveBox · audio message', px + 240, y + 165, 28, MUTED, wa)
    box(c, px + 34, y + 240, 412, 150, 40, CREAM, None, a=wa)
    c.new_path(); c.move_to(px + 74, y + 285); c.line_to(px + 74, y + 345); c.line_to(px + 122, y + 315); c.close_path(); color(c, INK, wa); c.fill()
    played = clamp((t - at(q, 'box')) / q['box']['d'])
    for n in range(20):
        bh = 10 + 30 * abs(math.sin(n * 1.7)) * (1 + .4 * live * math.sin(t*10 + n))
        line(c, [(px + 150 + n*13.5, y + 315 - bh), (px + 150 + n*13.5, y + 315 + bh)], rgb('7a3f88') if n/20 < played else MUTED, 8, wa)
    text(c, 'planned', px + 240, y + 560, 32, MUTED, wa)
    person(c, 8, 2300, FLOOR, 4.7, pop(t, .5), t)
    card = pop(t, at(q, 'box') + .3)
    box(c, 600, 1060 + (1-card)*40, 1460, 100, 30, INK, LILAC, 4, card)
    text(c, 'Liked: the mixer     ·     Suggestion: improve delivery', 1330, 1110 + (1-card)*40, 44, CREAM, card, 700)
    chip(c, '✓  No name or number', 460, 320, 40, hide, fill=LILAC, col=INK)
    chip(c, 'Learn what to improve while serving customers', 1415, 272, 38, pop(t, at(q, 'c')))
    text(c, 'A small shop may still recognise someone from what they said.', 1100, 1200, 30, MUTED, pop(t, at(q, 'a') + 3.0))

def s7(c, t, q):
    heading(c, 'Fresh and fair', pop(t, .1), 150)
    # one caller, newer calls weigh more
    a = pop(t, .3)
    box(c, 120, 280, 1120, 470, 40, PANEL, CREAM, 4, a)
    text(c, 'One number · one vote per shop', 680, 350, 46, CREAM, a, 700)
    line(c, [(240, 560), (1120, 560)], MUTED, 5, a)
    fade = pop(t, at(q, 'a') + 2.4, 1.2)
    for x, r, al, label in ((420, 52 - 18*fade, 1 - .65*fade, 'older call'), (940, 52 + 18*fade, 1.0, 'newer call')):
        dot(c, x, 560, r, LILAC, a * al); icon(c, 'call', x, 560, r, INK, a * al)
        text(c, label, x, 665, 34, CREAM, a)
    chip(c, 'Same caller: built in development', 680, 440, 30, fade, fill=INK)
    # planned recent score across all callers
    p = pop(t, at(q, 'b'), .7)
    box(c, 1320, 280, 1120, 470, 40, INK, LILAC, 5, max(p, a * .25), True)
    text(c, 'Recent score: all older calls fade', 1880, 350, 46, CREAM, p, 700)
    chip(c, 'planned · illustration', 1880, 440, 30, p, dash=True, fill=INK)
    for n in range(16):
        k = pop(t, at(q, 'b') + .5 + n * .09)
        x = 1420 + n * 61; y = 640 - 55 * (n / 15) - 28 * math.sin(n * 1.9)
        dot(c, x, y, 20, LILAC, k * (.18 + .82 * n / 15))
    grow = pop(t, at(q, 'b') + 1.8, 1.4)
    if grow > .1:
        line(c, [(1420 + n*61, 700 - 70*(n/15)) for n in range(int(1 + 15*grow))], CREAM, 6, p)
    # five different callers unlock the public rating
    s = at(q, 'c')
    for n in range(5):
        k = pop(t, s + .4 + n * .45, .35); x = 330 + n * 155
        dot(c, x, 900, 56, MUTED, pop(t, .6), True, 4)
        dot(c, x, 900, 56 * k, LILAC, k); text(c, str(n+1), x, 900, 52, INK, k, 700)
    text(c, '5 different callers with an opinion', 640, 1010, 40, CREAM, pop(t, s + .4))
    open_ = pop(t, s + 3.0, .5)
    text(c, '›', 1220, 900, 100, LILAC, pop(t, s + 2.6))
    box(c, 1400, 810, 760, 210, 40, PANEL, LILAC, 5, pop(t, .8))
    text(c, 'Public rating hidden', 1780, 915, 46, MUTED, pop(t, .8) * (1 - open_))
    if open_ > 0:
        box(c, 1400, 810, 760, 210, 40, CREAM, LILAC, 5, open_)
        text(c, 'Rating is now public', 1780, 868, 44, INK, open_, 700)
        for n in range(5): star(c, 1600 + n*90, 962, 38 * pop(t, s + 3.1 + n*.07), INK, open_, n < 4)
    text(c, 'Plain questions don’t vote  ·  Staff, silent and very short calls left out  ·  Sudden bursts count for less  ·  Paying never changes a score',
         W/2, 1160, 32, MUTED, pop(t, 1.2))

def s8(c, t, q):
    heading(c, 'Back to exploring', pop(t, .1), 150)
    a = pop(t, .2)
    box(c, 140, 280, 1480, 880, 34, PANEL, CREAM, 4, a)
    text(c, 'GloveBox website and map · example shops and ratings', 880, 330, 30, MUTED, a)
    line(c, [(140, 370), (1620, 370)], MUTED, 3, a)
    c.save(); rrect(c, 790, 405, 790, 715, 24); c.clip()
    color(c, INK, a); c.paint_with_alpha(a)
    for k in range(8):
        line(c, [(770, 430 + k*100), (1610, 380 + k*100 + 55*math.sin(k))], MUTED, 3, a*.45)
        line(c, [(800 + k*115, 390), (860 + k*115 - 45*math.cos(k), 1140)], MUTED, 3, a*.45)
    c.restore()
    shops = [('Example Tea Stall', '4.4', '0.2 km', 1110, 640), ('Meena Appliance Care', '4.2', '0.4 km', 1390, 830),
             ('Example Tailor', 'New', '1.1 km', 1010, 940)]
    near = pop(t, at(q, 'a') + q['a']['d'] * .65)
    for j, (name, sc, km, mx, my) in enumerate(shops):
        k = pop(t, .6 + j * .45); y = 420 + j * 185
        box(c, 180, y, 580, 155, 24, INK, LILAC if j == 0 else MUTED, 3, k)
        text(c, name, 210, y + 50, 38, CREAM, k, 700, 'left')
        if sc == 'New': text(c, 'New: not enough ratings yet', 210, y + 107, 28, MUTED, k, 400, 'left')
        else:
            star(c, 228, y + 107, 19, LILAC, k); text(c, sc, 262, y + 107, 34, CREAM, k, 500, 'left')
        text(c, km, 730, y + 107, 30, LILAC, near * k, 500, 'right')
        icon(c, 'map', mx, my - (1-k)*70, 90 if j == 0 else 74, LILAC, k)
    walk = ease((t - 1.5) / 3.5)
    person(c, 5, lerp(2320, 1960, walk), FLOOR, 4.9, pop(t, .3), t)
    teacup(c, 1250, 560, 120, pop(t, 3.6), t)
    chip(c, 'Shops near you, in the app', 2070, 400, 44, near, fill=LILAC, col=INK)

CHANNELS = [('qr', 'QR code'), ('web', 'Web page'), ('android', 'Android'), ('apple', 'Apple'), ('call', 'Phone call'),
            ('mic', 'Voice message'), ('idea', 'AI score'), ('speaker', 'Soundbox'), ('whatsapp', 'WhatsApp audio'),
            ('map', 'Website + map')]

def s9(c, t, q):
    card = pop(t, q['b']['t'] + q['b']['d'] + .25, .7)
    A = 1 - card
    text(c, 'Your voice. Their growth.', W/2, 150, 78, CREAM, A * pop(t, .2), 700)
    n_ = len(CHANNELS)
    pos = [(170 + i * 246.7, 440 - math.sin(i / (n_-1) * math.pi) * 90) for i in range(n_)]
    for i in range(n_ - 1): line(c, [pos[i], pos[i+1]], LILAC, 5, A * pop(t, .4 + i * .22))
    loop = pop(t, 3.2, 1.2)
    if loop > 0:
        pts = [(lerp(pos[-1][0], pos[0][0], k/60), 610 + math.sin(k/60 * math.pi) * 130) for k in range(int(60*loop) + 1)]
        if len(pts) > 1: line(c, pts, LILAC, 4, A, True)
    for i, ((ic, name), (x, y)) in enumerate(zip(CHANNELS, pos)):
        a = pop(t, .3 + i * .22) * A
        dot(c, x, y, 76, INK, a); dot(c, x, y, 76, LILAC, a, True, 5); icon(c, ic, x, y, 78, CREAM, a)
        text(c, name, x, y + 128, 32, CREAM, a, 500, width=240)
    lineup(c, t, 2.08, MID, FLOOR + card * 20, lambda i: 1 - .55 * card)
    if card > 0:
        text(c, 'GloveBox', W/2, 290, 190, CREAM, card, 700)
        text(c, 'Let your work be your marketing', W/2, 450, 62, LILAC, card)
        box(c, 560, 560, 1440, 190, 36, INK, LILAC, 4, card, True)
        text(c, 'In development. GloveBox cannot answer calls yet.', W/2, 625, 46, CREAM, card, 700)
        text(c, 'Screens shown are design concepts.', W/2, 695, 40, MUTED, card)

SCENES = [s1, s2, s3, s4, s5, s6, s7, s8, s9]
