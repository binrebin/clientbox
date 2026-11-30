"""The 11 scenes. Each takes (c, t, q): local time and the scene's voice cues."""
import math
from draw import *

def at(q, k): return q[k]['t']
def talking(t, q, k):
    s, e = q[k]['t'], q[k]['t'] + q[k]['d']
    return min(pop(t, s - .1, .25), 1 - pop(t, e, .3))

def heading(c, s, a=1.0, y=170):
    text(c, s, W/2, y + (1-a)*20, 74, CREAM, a, 700)

# lineup geometry: source x centre of each person
def centre(i):
    x0, _, x1, _ = src_box(i); return (x0 + x1) / 2
MID = (30 + 1205) / 2

def lineup(c, t, s, camx, bottom, lit=lambda i: 1.0, order=(1,2,3,4,5,6,7,8,9,10,11,12)):
    for i in order:
        k = lit(i)
        person(c, i, W/2 + (centre(i) - camx) * s, bottom, s, 1.0, t, 0, 1 - k)

def s1(c, t, q):
    z = pop(t, 5.2, 4.2)
    s = lerp(5.6, 2.08, z)
    camx = lerp(lerp(190, 1040, ease(t / 6.0)), MID, z)
    sweep = lerp(0, 13.5, ease((t - .8) / 5.2))
    wave(c, 120, W - 120, 400, t, 70, pop(t, .2, .8) * (1 - .55 * pop(t, 9.5)), (t - .2) / 3.0)
    lineup(c, t, s, camx, FLOOR, lambda i: clamp(sweep - i + 1, .12, 1))
    a = pop(t, at(q, 'c'), .8)
    text(c, 'GloveBox', W/2, 560 - (1-a)*40, 190, CREAM, a, 700)
    text(c, 'Let your work be your marketing', W/2, 720, 62, LILAC, pop(t, at(q, 'c') + .7, .8), 400)

def s2(c, t, q):
    heading(c, "Good work often goes unheard", pop(t, .3))
    person(c, 8, 1280, FLOOR, 6.0, pop(t, .1), t)
    # unanswered phone
    a = pop(t, at(q, 'a'))
    sh = math.sin(t * 42) * 11 * a * (1 if (t % 1.4) < .8 else 0)
    icon(c, 'call', 440 + sh, 430, 170, CREAM, a)
    chip(c, 'Missed calls', 440, 590, 46, a)
    b = pop(t, at(q, 'b'))
    for n in range(5):
        k = pop(t, at(q, 'b') + n * .3)
        box(c, 1900 + (n % 2) * 90, 330 + n * 92, 360, 70, 30, PANEL, CREAM, 3, k)
        line(c, [(1935 + (n%2)*90, 365 + n*92), (2150 + (n%2)*90, 365 + n*92)], MUTED, 8, k)
        dot(c, 2225 + (n % 2) * 90, 340 + n * 92, 17, LILAC, k)
    chip(c, 'Unread messages', 2125, 850, 46, b)
    # Ravi's complaint drifting away
    gone = pop(t, at(q, 'd'), 2.4)
    ra = pop(t, at(q, 'b') + .8) * (1 - gone)
    rx = lerp(520, 250, gone)
    person(c, 9, rx, FLOOR, 3.1, ra, t, talking(t, q, 'b') * .6 * ra)
    for n in range(14):
        k = pop(t, at(q, 'b') + 1.4 + n * .12, 2.6)
        dot(c, rx + 130 + k * (120 + n*14) + 30*math.sin(t*2+n), 900 - k * (160 + n*9), 22 * (1-k) + 4, LILAC, (1-k) * .8 if k > 0 else 0)
    chip(c, 'Lost complaints', 440, 735, 46, pop(t, at(q, 'b') + 1.5))
    chip(c, '“I would rather speak than type.”', 2080, 1050, 44, pop(t, at(q, 'c') + .4))

def s3(c, t, q):
    heading(c, 'It starts at the counter', pop(t, .2))
    # counter box concept
    a = pop(t, .5, .8)
    box(c, 170, 380, 600, 730, 44, PANEL, LILAC, 5, a, True)
    text(c, 'GloveBox', 470, 460, 62, CREAM, a, 700)
    qr(c, 290, 550, 360, a)
    text(c, 'Scan and tell us', 470, 1010, 48, CREAM, a, 500)
    chip(c, 'Counter box: concept', 470, 1170, 34, a, dash=True)
    person(c, 7, 1180, FLOOR, 5.7, pop(t, 1.2), t)
    b = pop(t, at(q, 'b'), .6)
    # scan beam
    if b > 0:
        for k in range(5):
            ph = (t * .9 + k/5) % 1
            x = lerp(1000, 680, ph)
            line(c, [(x, 720 - 120*ph), (x, 720 + 120*ph)], LILAC, 5, b * (1-ph) * (1 - pop(t, at(q,'b') + 2.4)))
        m = lerp(60, 0, b)
        for sx, sy in ((-1,-1),(1,-1),(-1,1),(1,1)):
            cx, cy = 470 + sx*(215+m), 730 + sy*(215+m)
            line(c, [(cx - sx*80, cy), (cx, cy), (cx, cy - sy*80)], LILAC, 14, b)
    p = pop(t, at(q, 'b') + 1.7, .7)
    if p > 0:
        y = 330 + (1-p)*80
        phone(c, 1750, y, 580, 870, p)
        text(c, 'Meena Appliance Care', 2040, y + 150, 42, CREAM, p, 700)
        text(c, 'example shop', 2040, y + 205, 32, MUTED, p)
        icon(c, 'speaker', 2040, y + 340, 120, LILAC, p)
        box(c, 1820, y + 500, 440, 120, 60, LILAC, None, a=p)
        text(c, 'Call this shop', 2040, y + 560, 46, INK, p, 700)
        text(c, 'Tell the shop in your own words', 2040, y + 710, 32, CREAM, p, width=480)
    k = pop(t, at(q, 'c'))
    for n, s in enumerate(('No form', 'No star buttons')):
        a2 = pop(t, at(q, 'c') + n * .8)
        chip(c, '✕  ' + s, 1540, 520 + n * 130, 42, a2)

def s4(c, t, q):
    heading(c, 'Three ways to speak', pop(t, .1))
    cards = [(140, 'web', 'Web call page', at(q,'a')), (960, 'call', 'An ordinary phone call', at(q,'a') + 3.3),
             (1780, 'phone-app', 'Android and Apple apps', at(q,'b'))]
    for n, (x, ic, name, start) in enumerate(cards):
        a = pop(t, .4 + n * .2)
        on = pop(t, start)
        box(c, x, 270, 640, 880, 40, PANEL, LILAC if on > .5 else MUTED, 3 + 3*on, a)
        icon(c, ic, x + 320, 385, 96, LILAC if on > .5 else MUTED, a)
        text(c, name, x + 320, 485, 42, CREAM, a, 700)
    # 1 web
    k = pop(t, at(q,'a'))
    langs = ['English', 'हिन्दी', 'தமிழ்', 'മലയാളം']
    cur = int(max(t - at(q,'a'), 0) / .85) % 4
    for n, s in enumerate(langs):
        chip(c, s, 320 + (n % 2) * 280, 610 + (n // 2) * 110, 40, k,
             fill=LILAC if n == cur else PANEL, col=INK if n == cur else CREAM, rise=False)
    text(c, 'planned in four languages', 460, 830, 32, MUTED, k)
    press = 1 - .06 * math.sin(math.pi * clamp((t - at(q,'a') - 3.0) / .4))
    box(c, 460 - 220*press, 960, 440*press, 120, 60, LILAC, None, a=k)
    text(c, 'Call this shop', 460, 1020, 46*press, INK, k, 700)
    # 2 dialler
    d = pop(t, at(q,'a') + 3.3)
    for n, s in enumerate('123456789*0#'):
        x, y = 1160 + (n % 3) * 120, 600 + (n // 3) * 112
        dot(c, x, y, 46, CREAM, d * .8, True, 3); text(c, s, x, y, 44, CREAM, d, 500)
    dot(c, 1280, 1070, 54, LILAC, d); icon(c, 'call', 1280, 1070, 54, INK, d)
    wave(c, 650, 1070, 1020, t, 36, d * (1 - pop(t, at(q,'b'))), (t - at(q,'a') - 3.2) / 1.0)
    # 3 apps + voice message
    b = pop(t, at(q,'b'))
    chip(c, 'Android', 1945, 580, 38, b); chip(c, 'Apple', 2255, 580, 38, b)
    v = pop(t, at(q,'c'))
    person(c, 3, 1945, 1148, 2.55, pop(t, at(q,'b') + .4), t, talking(t, q, 'c') * .35)
    mx, my = 2255, 760
    dot(c, mx, my, 92, MUTED, v * .5, True, 8)
    prog = clamp((t - at(q,'c')) / 3.4)
    if v > 0 and prog > 0:
        c.new_path(); c.arc(mx, my, 92, -math.pi/2, -math.pi/2 + prog * 2*math.pi); color(c, LILAC, v); c.set_line_width(12); c.stroke()
    icon(c, 'mic', mx, my, 84, CREAM, v)
    text(c, f'0:{int(prog*60):02d}' if prog < 1 else '1:00', mx, my + 135, 40, CREAM, v, 500)
    g = pop(t, at(q,'d'))
    box(c, 2120, 940, 270, 180, 22, INK, LILAC, 3, g, True)
    icon(c, 'lock', 2255, 995, 56, LILAC, g)
    text(c, 'verify sender first', 2255, 1068, 28, CREAM, g, 500)
    chip(c, 'Until then, a voice message does not count toward a rating', W/2, 1196, 34, g, fill=INK, rise=False)

def s5(c, t, q):
    heading(c, 'One call, one borrowed number', pop(t, .1))
    cols, rows = 7, 6
    chosen = (4, 2)
    link = pop(t, at(q,'b') + .9, .8)
    rel = pop(t, at(q,'d') + 1.0, .8)
    live = pop(t, at(q,'c') + at_len(q,'c')) * (1 - rel)
    for i in range(cols):
        for j in range(rows):
            x, y = 170 + i * 150, 340 + j * 135
            a = pop(t, .3 + (i + j) * .07)
            sel = (i, j) == chosen
            on = link * (1 - rel) if sel else 0
            box(c, x, y, 124, 105, 20, LILAC if on > .5 else PANEL, LILAC if sel and on > .1 else MUTED, 3, a)
            icon(c, 'call', x + 62, y + 52, 52, INK if on > .5 else MUTED, a)
    text(c, 'A shared pool of numbers (planned: about 1,000)', 680, 1180, 38, MUTED, pop(t, 1))
    sx, sy = 170 + chosen[0]*150 + 124, 340 + chosen[1]*135 + 52
    bx, by = 1950, 640
    pts = []
    for n in range(61):
        u = n / 60
        pts.append((lerp(sx, bx - 260, u), lerp(sy, by, ease(u)) + math.sin(u * math.pi) * (70 + 12*math.sin(t*4))))
    if link > 0:
        line(c, pts[:max(2, int(61 * link * (1 - rel)))], LILAC, 8, (1 - rel))
        if live > 0:
            for n in range(4):
                u = (t * .7 + n/4) % 1; p = pts[int(u * 60)]
                dot(c, p[0], p[1], 14, CREAM, live)
    a = pop(t, .8)
    box(c, bx - 260, by - 150, 520, 300, 40, PANEL, CREAM, 4, a)
    text(c, 'Meena Appliance Care', bx, by - 50, 42, CREAM, a, 700)
    text(c, 'example shop', bx, by + 10, 32, MUTED, a)
    cnt = clamp((t - at(q,'c')) / 2.2)
    k = pop(t, at(q,'b') + 1.4) * (1 - pop(t, at(q,'d')))
    if k > 0:
        dot(c, bx, 970, 92, MUTED, k * .5, True, 10)
        c.new_path(); c.arc(bx, 970, 92, -math.pi/2, -math.pi/2 + (1-cnt) * 2*math.pi + .001); color(c, LILAC, k); c.set_line_width(12); c.stroke()
        text(c, f'{int(round(30*(1-cnt)))}s', bx, 970, 54, CREAM, k, 700)
    steps = [('Tap', at(q,'b')), ('Linked', at(q,'b') + 1.5), ('Call', at(q,'c') + 1.2), ('Released', at(q,'d') + 1.2)]
    for n, (s, st) in enumerate(steps):
        k = pop(t, st)
        chip(c, s, 1560 + n * 260, 340, 40, pop(t, .8), fill=LILAC if k > .5 else PANEL, col=INK if k > .5 else CREAM)

def at_len(q, k): return q[k]['d']

def bubble(c, s, x, y, w, a, size=48, fill=CREAM, col=INK):
    if a <= 0: return
    _, h = text(c, s, 0, 0, size, a=0, width=w - 80)
    box(c, x - w/2, y - h/2 - 34 + (1-a)*30, w, h + 68, 38, fill, None, a=a)
    text(c, s, x, y + (1-a)*30, size, col, a, 500, width=w - 80)

NOTICE = ("This call is recorded to help the shop serve you. What you like or dislike may count toward the shop's "
          "public score, and the owner hears your feedback without your name. No recording is ever shown publicly.")

def s6(c, t, q):
    ag = max(talking(t, q, k) for k in ('greet', 'ans', 'tnum'))
    pa = at(q, 'ask') - .5
    pb = at(q, 'broke') - .6
    pta = at(q, 'ta') - .6
    # part a+b+c: one caller on the left, the agent on the right
    A = 1 - pop(t, pta, .5)
    orb(c, 1990, 640, 230, t, ag, A * pop(t, .2))
    for i, s0, s1_, key in ((9, .3, pa, None), (5, pa, pb, 'ask'), (9, pb, pta, 'broke')):
        a = pop(t, s0, .5) * (1 - pop(t, s1_, .4)) * A
        slide = (1 - pop(t, s0, .6)) * -260
        person(c, i, 500 + slide, FLOOR, 5.6, a, t, talking(t, q, key) if key else 0)
    wave(c, 880, 1680, 640, t, 34 + 70 * max(ag, talking(t,q,'ask'), talking(t,q,'broke')), .5 * A * (1 - pop(t, at(q,'guess'))))
    g = 1 - pop(t, pa, .4)
    heading(c, 'Just say what you need', g * pop(t, .2))
    chip(c, 'This call is recorded', W/2, 340, 46, pop(t, at(q,'greet') + 1.6) * g, fill=LILAC, col=INK)
    n = pop(t, at(q,'greet') + 2.0) * g
    box(c, 820, 860, 900, 330, 28, PANEL, MUTED, 3, n)
    text(c, NOTICE, 1270, 1025, 34, CREAM, n, width=810)
    # enquiry
    e = pop(t, pa) * (1 - pop(t, pb, .4))
    heading(c, 'A question', e)
    bubble(c, 'What’s the price of the mixer?', 1180, 350, 760, pop(t, at(q,'ask')) * e)
    bubble(c, 'The mixer is two thousand five hundred rupees.', 1260, 920, 760, pop(t, at(q,'ans')) * e * (1 - pop(t, at(q,'guess'))), fill=LILAC)
    chip(c, '✓  From the shop’s saved answers', 1260, 1120, 40, pop(t, at(q,'only')) * e)
    gg = pop(t, at(q,'guess') + .8) * e
    box(c, 850, 770, 820, 250, 32, INK, LILAC, 4, gg, True)
    text(c, 'Not found in the shop’s answers?', 1260, 835, 38, MUTED, gg)
    text(c, '“I’ll check with the owner and call you back.”', 1260, 935, 46, CREAM, gg, 700, width=740)
    # complaint
    m = pop(t, pb) * A
    heading(c, 'A complaint', m)
    bubble(c, 'The mixer I bought has stopped working.', 1180, 350, 760, pop(t, at(q,'broke')) * m)
    k = pop(t, at(q,'tnum') + .4, .6) * m
    if k > 0:
        fly = pop(t, at(q,'sms') + 1.8, 1.1)
        x, y, sc = lerp(1290, 1030, fly), lerp(870, 650, fly) - math.sin(fly*math.pi)*140, lerp(1, .55, fly)
        c.save(); c.translate(x, y + (1-k)*-90); c.scale(sc, sc)
        box(c, -330, -170, 660, 340, 30, CREAM, LILAC, 6, k)
        text(c, 'COMPLAINT TICKET', 0, -105, 36, INK, k, 700)
        text(c, '4071', 0, 15, 150, INK, k, 700)
        text(c, 'Mixer · stopped working', 0, 125, 36, INK, k)
        c.restore()
        chip(c, 'Sent by SMS', 1030, 840, 44, fly * m, fill=LILAC, col=INK)
    # own words
    o = pop(t, pta, .6)
    if o > 0:
        hr = pop(t, at(q,'person') - .3, .5)
        heading(c, 'In your own words', o * (1 - hr))
        heading(c, 'Need a person?', o * hr)
        for i, key, x, line_, sub in ((2, 'ta', 470, 'உங்கள் சேவை ரொம்ப நல்லா இருக்கு.', 'Tamil'),
                                      (12, 'hi', 1280, 'आपकी सेवा बहुत अच्छी है।', 'Hindi'),
                                      (4, 'ml', 2090, 'നിങ്ങളുടെ സേവനം വളരെ നല്ലതാണ്.', 'Malayalam')):
            a = pop(t, at(q, key) - .45, .5) * (1 - hr)
            person(c, i, x, FLOOR + (1 - pop(t, at(q, key) - .45, .6)) * 90, 4.9, a, t, talking(t, q, key))
            k2 = pop(t, at(q, key)) * (1 - hr)
            bubble(c, line_, x, 340, 700, k2, 44)
            chip(c, sub + ' · “Your service is very good.”', x, 500, 30, k2)
        if hr > 0:
            person(c, 6, 640, FLOOR, 5.6, hr, t, .5 * hr)
            bubble(c, '“I want to talk to someone.”', 1420, 440, 780, pop(t, at(q,'person') + .3))
            bubble(c, '“A person, please.”', 1420, 640, 620, pop(t, at(q,'person') + 1.2))
            icon(c, 'ticket', 2150, 880, 200, LILAC, pop(t, at(q,'person') + 2.0))
            chip(c, 'Priority ticket for the owner', 1850, 1090, 46, pop(t, at(q,'person') + 2.0), fill=LILAC, col=INK)

def s7(c, t, q):
    heading(c, 'Behind the call', pop(t, .1))
    st = [('noise', 'Clean the noise', at(q,'a') + .8), ('lang', 'Find the language', at(q,'a') + 2.8),
          ('words', 'Speech to text', at(q,'a') + 4.6), ('idea', 'Understand', at(q,'b') + .2), ('speaker', 'Reply by voice', at(q,'b') + 1.6)]
    wave(c, 60, 2500, 600, t * 1.3, 80, .9, (t - .1) / 2.0)
    for n, (ic, name, start) in enumerate(st):
        x = 320 + n * 480; a = pop(t, .5 + n * .18); on = pop(t, start)
        dot(c, x, 600, 150 + on * 10, INK, a)
        dot(c, x, 600, 150 + on * 10, LILAC if on > .5 else MUTED, a, True, 5 + on * 5)
        icon(c, ic, x, 600, 150, LILAC if on > .5 else MUTED, a)
        text(c, name, x, 840, 44, CREAM if on > .5 else MUTED, a, 700)
        if n < 4: text(c, '›', x + 240, 520, 90, LILAC, a)
    outs = [('ticket', 'Ticket', 640), ('check', 'Answer', 1280), ('chat', 'Feedback', 1920)]
    for n, (ic, name, x) in enumerate(outs):
        a = pop(t, at(q,'b') + 2.6 + n * .35)
        line(c, [(1280, 900), (x, 990)], LILAC, 4, a)
        box(c, x - 220, 1000, 440, 160, 36, PANEL, LILAC, 4, a)
        icon(c, ic, x - 110, 1080, 76, LILAC, a); text(c, name, x + 60, 1080, 50, CREAM, a, 700)

def s8(c, t, q):
    heading(c, 'A rating that has to be earned', pop(t, .1), 150)
    chip(c, 'No star question. Only what the caller liked or disliked.', W/2, 290, 42, pop(t, at(q,'a') + 1.2))
    # filtered-out list
    rules = [('Plain questions', 'do not vote', at(q,'b')), ('Staff calls', 'left out', at(q,'c')),
             ('Silent calls', 'left out', at(q,'c') + .8), ('Calls under 20 seconds', 'left out', at(q,'c') + 1.6),
             ('Sudden bursts', 'count for less', at(q,'d'))]
    for n, (name, what, st) in enumerate(rules):
        a = pop(t, st); y = 440 + n * 140
        box(c, 140, y, 760, 112, 28, PANEL, MUTED, 3, a)
        icon(c, 'cross' if n < 4 else 'noise', 215, y + 56, 52, LILAC, a)
        text(c, name, 290, y + 38, 40, CREAM, a, 700, 'left')
        text(c, what, 290, y + 82, 31, MUTED, a, 400, 'left')
    # repeat calls merge into one vote
    m = pop(t, at(q,'e')); merge = pop(t, at(q,'e') + 1.2, 1.0)
    for k in range(3):
        dx, dy = (-150, -40, 130)[k], (-60, 90, -20)[k]
        dot(c, 1330 + dx*(1-merge), 660 + dy*(1-merge), 62, LILAC, m)
        icon(c, 'call', 1330 + dx*(1-merge), 660 + dy*(1-merge), 60, INK, m)
    text(c, 'One number · one vote per shop', 1330, 860, 40, CREAM, pop(t, at(q,'e') + 1.0), 700, width=600)
    # five callers, then the score
    f = at(q,'f')
    for n in range(5):
        k = pop(t, f + .4 + n * .42, .35); x = 1790 + n * 140
        dot(c, x, 620, 52, MUTED, pop(t, at(q,'a') + .5), True, 4)
        dot(c, x, 620, 52 * k, LILAC, k); text(c, str(n+1), x, 620, 48, INK, k, 700)
    text(c, '5 different callers with an opinion', 2070, 740, 40, CREAM, pop(t, f + .4), 500)
    sc = pop(t, f + 2.9, .5)
    box(c, 1760, 830, 620, 250, 40, PANEL, LILAC, 5, pop(t, at(q,'a') + .5))
    text(c, 'Rating hidden', 2070, 955, 46, MUTED, pop(t, at(q,'a') + .5) * (1 - sc))
    if sc > 0:
        box(c, 1760, 830, 620, 250, 40, CREAM, LILAC, 5, sc)
        text(c, 'Rating is now public', 2070, 895, 44, INK, sc, 700)
        for n in range(5): star(c, 1890 + n * 90, 1000, 40 * pop(t, f + 3.0 + n * .08), INK, sc, n < 4)
    text(c, 'AI-calculated. Accuracy on real calls is not yet tested. No check stops every fake.', W/2, 1185, 32, MUTED, pop(t, 1.0))

def s9(c, t, q):
    heading(c, 'The shop hears what matters', pop(t, .1), 150)
    masked = pop(t, at(q,'e') + .35, .6)
    leave = 1 - pop(t, at(q,'e') - .05, .35)
    person(c, 8, 470, FLOOR, 5.5, pop(t, .1), t)
    w_ = pop(t, at(q,'b') + .3, .6)
    if w_ > 0:
        x, y = 960, 290 + (1-w_)*70
        phone(c, x, y, 680, 856, w_)
        box(c, x + 24, y + 70, 632, 90, 20, PANEL, None, a=w_)
        icon(c, 'chat', x + 80, y + 115, 50, LILAC, w_)
        text(c, 'GloveBox · Meena Appliance Care', x + 130, y + 115, 31, CREAM, w_, 700, 'left')
        def msg(yy, h, title, rows, a):
            box(c, x + 44, yy, 592, h, 24, CREAM, None, a=a)
            text(c, title, x + 76, yy + 40, 32, INK, a, 700, 'left')
            for n, r in enumerate(rows): text(c, r, x + 76, yy + 92 + n * 46, 31, INK, a, 400, 'left')
        msg(y + 190, 260, 'After a call', ['Liked: quick repair.', 'Disliked: long wait at the counter.', 'Suggested: open earlier.'], pop(t, at(q,'b') + 1.2))
        msg(y + 475, 160, 'Weekly digest', ['Liked, disliked and suggested.'], pop(t, at(q,'b') + 4.6))
        msg(y + 660, 160, 'Ticket 4071', ['Mixer not working.'], pop(t, at(q,'b') + 5.4))
    chip(c, 'WhatsApp: planned', 1300, 1196, 30, w_, dash=True, fill=INK, rise=False)
    chip(c, '✓  No caller is named', 2060, 330, 46, pop(t, at(q,'c')), fill=LILAC, col=INK)
    text(c, 'A small shop may still recognise someone.', 2060, 425, 34, MUTED, pop(t, at(q,'c') + 1.4))
    sp = pop(t, at(q,'d')) * leave
    box(c, 1760, 510, 600, 270, 36, INK, LILAC, 4, sp, True)
    icon(c, 'speaker', 1900 + math.sin(t*30)*3*talking(t,q,'d'), 645, 130, LILAC, sp)
    text(c, 'Soundbox', 2150, 610, 46, CREAM, sp, 700); text(c, 'spoken summary\nconcept', 2150, 695, 32, MUTED, sp)
    od = pop(t, at(q,'d') + 1.8) * leave
    box(c, 1760, 830, 600, 270, 36, INK, LILAC, 4, od, True)
    icon(c, 'dash', 1900, 965, 130, LILAC, od)
    text(c, 'Owner app', 2150, 930, 46, CREAM, od, 700); text(c, 'preview', 2150, 1000, 32, MUTED, od)
    if masked > 0:
        box(c, 1740, 520, 660, 640, 40, PANEL, LILAC, 4, masked)
        text(c, 'Follow up: ticket 4071', 2070, 600, 46, CREAM, masked, 700)
        person(c, 9, 2260, 1010, 2.5, masked, t)
        person(c, 8, 1880, 1010, 2.5, masked, t)
        wave(c, 1960, 2180, 870, t, 30, masked)
        icon(c, 'lock', 2070, 750, 70, LILAC, masked)
        text(c, 'Planned: a masked call.\nBoth numbers stay hidden.', 2070, 1085, 36, CREAM, masked)

def s10(c, t, q):
    heading(c, 'Good work gets seen', pop(t, .1), 150)
    person(c, 12, 300, FLOOR, 4.3, pop(t, .2), t)
    person(c, 10, 640, FLOOR, 3.9, pop(t, .5), t)
    a = pop(t, .4, .7)
    box(c, 900, 280, 1060, 820, 34, PANEL, CREAM, 4, a)
    for k in range(3): dot(c, 945 + k * 40, 322, 11, LILAC, a)
    text(c, 'GloveBox website · example shops and ratings', 1470, 322, 28, MUTED, a)
    line(c, [(900, 362), (1960, 362)], MUTED, 3, a)
    # map
    c.save(); rrect(c, 1450, 395, 475, 670, 24); c.clip()
    color(c, INK, a); c.paint_with_alpha(a)
    for k in range(7):
        line(c, [(1430, 430 + k*105), (1950, 380 + k*105 + 50*math.sin(k))], MUTED, 3, a * .45)
        line(c, [(1470 + k*85, 380), (1520 + k*85 - 40*math.cos(k), 1080)], MUTED, 3, a * .45)
    c.restore()
    shops = [('Meena Appliance Care', '4.2', '0.4 km', 1640, 620), ('Example Tailor', '4.6', '1.1 km', 1800, 820), ('Example Stores', 'New', '2.3 km', 1580, 930)]
    near = pop(t, at(q,'b') + .4)
    for n, (name, sc, km, mx, my) in enumerate(shops):
        k = pop(t, at(q,'a') + .5 + n * .7)
        y = 400 + n * 170
        box(c, 935, y, 480, 145, 24, INK, LILAC if n == 0 else MUTED, 3, k)
        text(c, name, 960, y + 45, 34, CREAM, k, 700, 'left')
        if sc == 'New': text(c, 'New: not enough ratings yet', 960, y + 100, 26, MUTED, k, 400, 'left')
        else:
            star(c, 978, y + 100, 18, LILAC, k); text(c, sc, 1010, y + 100, 32, CREAM, k, 500, 'left')
        text(c, km, 1390, y + 100, 28, LILAC, near * k, 500, 'right')
        drop = (1 - k) * -70
        dot(c, mx, my - 34 + drop, 36, LILAC, k * .25); icon(c, 'map', mx, my - 30 + drop, 74, LILAC, k)
    b = pop(t, at(q,'b'), .6)
    person(c, 1, 2260, FLOOR, 4.5, b, t)
    chip(c, 'Shops near you, in the app', 2240, 420, 40, near)
    chip(c, 'Paying never changes a score', 1180, 1170, 36, pop(t, at(q,'c')), fill=LILAC, col=INK)
    chip(c, 'Recordings are never public', 1800, 1170, 36, pop(t, at(q,'c') + 2.0), fill=LILAC, col=INK)

CHANNELS = [('qr', 'QR code'), ('web', 'Web page'), ('android', 'Android'), ('apple', 'Apple'), ('call', 'Phone call'),
            ('mic', 'Voice message'), ('sms', 'SMS'), ('whatsapp', 'WhatsApp'), ('speaker', 'Soundbox'),
            ('dash', 'Owner app'), ('map', 'Website + map')]

def s11(c, t, q):
    card = pop(t, 7.4, .7)
    A = 1 - card
    text(c, 'One voice in. The right help out.', W/2, 150, 74, CREAM, A * pop(t, .2), 700)
    n_ = len(CHANNELS)
    pos = [(150 + i * 226, 440 - math.sin(i / (n_-1) * math.pi) * 90) for i in range(n_)]
    for i in range(n_ - 1):
        line(c, [pos[i], pos[i+1]], LILAC, 5, A * pop(t, .6 + i * .3))
    loop = pop(t, 4.2, 1.2)
    if loop > 0:
        pts = []
        for k in range(int(60 * loop) + 1):
            u = k / 60
            pts.append((lerp(pos[-1][0], pos[0][0], u), 440 + math.sin(u * math.pi) * 250))
        if len(pts) > 1: line(c, pts, LILAC, 4, A, True)
    for i, ((ic, name), (x, y)) in enumerate(zip(CHANNELS, pos)):
        a = pop(t, .4 + i * .3) * A
        dot(c, x, y, 72, INK, a); dot(c, x, y, 72, LILAC, a, True, 5); icon(c, ic, x, y, 74, CREAM, a)
        text(c, name, x, y + 118, 30, CREAM, a, 500, width=220)
    lineup(c, t, 2.08, MID, FLOOR + card * 20, lambda i: 1 - .55 * card)
    if card > 0:
        text(c, 'GloveBox', W/2, 290, 190, CREAM, card, 700)
        text(c, 'Let your work be your marketing', W/2, 450, 62, LILAC, card)
        box(c, 560, 560, 1440, 190, 36, INK, LILAC, 4, card, True)
        text(c, 'In development. GloveBox cannot answer calls yet.', W/2, 625, 46, CREAM, card, 700)
        text(c, 'Screens shown are design concepts.', W/2, 695, 40, MUTED, card)

SCENES = [s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11]
