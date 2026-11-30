"""Render a film.   python3 src/render.py [--film 3]  full 2560x1440 video (default: the first film)
                     python3 src/render.py --stills 5 20  PNG frames at those seconds"""
import json, subprocess, sys
import wave as wavfile
from multiprocessing import Pool
import cairo, numpy as np
from draw import *
import importlib

FPS = 30
OUT = ROOT / 'out'
FILM = sys.argv[sys.argv.index('--film') + 1] if '--film' in sys.argv else ''
SCENES = importlib.import_module(f'scenes{FILM}').SCENES
TITLE = {'': 'GloveBox_explainer', '3': 'GloveBox_meenas_shop'}[FILM]
TL = json.loads((ROOT / f'assets/audio{FILM}/timeline.json').read_text())
TOTAL = TL[-1]['end']
NAMES = {'NARRATOR': None, 'AGENT': 'GloveBox agent', 'NEHA': 'Neha', 'RAVI': 'Ravi', 'LAKSHMI': 'Lakshmi', 'RAHIM': 'Rahim', 'PRIYA': 'Priya',
         'SOUNDBOX': 'Soundbox or WhatsApp audio'}

def frame(c, T):
    n = next((i for i, s in enumerate(TL) if s['start'] <= T < s['end']), len(TL) - 1)
    sc = TL[n]; t = T - sc['start']; dur = sc['end'] - sc['start']
    q = {x['key']: x for x in sc['cues']}
    color(c, BG); c.paint()
    g = cairo.RadialGradient(W * .88, 120, 0, W * .88, 120, 1500)
    g.add_color_stop_rgba(0, *rgb('2b2430'), 1); g.add_color_stop_rgba(1, *rgb('2b2430'), 0)
    c.set_source(g); c.paint()
    c.push_group()
    SCENES[n](c, t, q)
    c.pop_group_to_source()
    fade = 1.0
    if n > 0: fade = min(fade, pop(t, 0, .35))
    if n < len(TL) - 1: fade = min(fade, 1 - pop(t, dur - .35, .35))
    c.paint_with_alpha(fade)
    # floor band, subtitles, status tag
    c.rectangle(0, FLOOR, W, H - FLOOR); color(c, FLOORC); c.fill()
    line(c, [(0, FLOOR), (W, FLOOR)], INK, 5)
    for x in sc['cues']:
        a = min(pop(t, x['t'] - .1, .15), 1 - pop(t, x['t'] + x['d'] + .1, .15))
        if a > 0:
            who = NAMES[x['who']]
            if who and '\n' in x['text']:
                own, english = x['text'].split('\n')
                text(c, who.upper(), W/2, FLOOR + 33, 28, rgb('7a3f88'), a, 700)
                text(c, own, W/2, FLOOR + 95, 46, INK, a, 500, width=2450)
                text(c, english, W/2, FLOOR + 155, 38, rgb('4a4642'), a, 400, width=2450)
            elif who:
                text(c, who.upper(), W/2, FLOOR + 40, 30, rgb('7a3f88'), a, 700)
                text(c, x['text'], W/2, FLOOR + 118, 50, INK, a, 500, width=2300)
            else:
                text(c, x['text'], W/2, FLOOR + 100, 52, INK, a, 400, width=2300)
    a = pop(T, 1.0, .8)
    box(c, 36, 28, 770, 58, 29, INK, LILAC, 2, a * .92)
    text(c, 'How GloveBox is designed to work · in development', 421, 57, 28, CREAM, a, 500)
    if T < .8: c.rectangle(0, 0, W, H); color(c, BG, 1 - ease(T / .8)); c.fill()

def surface():
    return cairo.ImageSurface(cairo.FORMAT_ARGB32, W, H)

def chunk(job):
    idx, f0, f1 = job
    path = OUT / f'part{FILM}_{idx:02d}.mp4'
    p = subprocess.Popen(['ffmpeg', '-loglevel', 'error', '-y', '-f', 'rawvideo', '-pix_fmt', 'bgra', '-s', f'{W}x{H}',
                          '-r', str(FPS), '-i', '-', '-vf', 'scale=out_color_matrix=bt709:out_range=tv,format=yuv420p',
                          '-c:v', 'libx264', '-preset', 'medium', '-crf', '17', '-threads', '2',
                          '-colorspace', 'bt709', '-color_primaries', 'bt709', '-color_trc', 'bt709', str(path)], stdin=subprocess.PIPE)
    surf = surface()
    for f in range(f0, f1):
        c = cairo.Context(surf); frame(c, f / FPS); surf.flush()
        p.stdin.write(surf.get_data())
    p.stdin.close()
    if p.wait(): raise RuntimeError(f'ffmpeg failed on part {idx}')
    print(f'part {idx} done', flush=True)
    return path

# ---------------------------------------------------------------- sound
SR = 48000
def read_wav(path):
    raw = subprocess.run(['ffmpeg', '-loglevel', 'error', '-i', path, '-ac', '1', '-ar', str(SR), '-f', 'f32le', '-'],
                         capture_output=True, check=True).stdout
    return np.frombuffer(raw, np.float32).copy()

def add(buf, sig, at, gain=1.0):
    i = int(at * SR); j = min(len(buf), i + len(sig))
    if j > i: buf[i:j] += sig[:j - i] * gain

def tone(freq, dur, decay, attack=.005):
    x = np.arange(int(dur * SR)) / SR
    env = np.minimum(x / attack, 1) * np.exp(-x * decay)
    return (np.sin(2*np.pi*freq*x) + .25*np.sin(4*np.pi*freq*x) * np.exp(-x*decay)) * env

def music():
    """Original synthesised bed: soft pad chords and a light plucked pattern."""
    buf = np.zeros(int((TOTAL + 1) * SR), np.float32)
    chords = [(146.83, 220.0, 293.66, 369.99), (123.47, 185.0, 246.94, 293.66),
              (98.0, 196.0, 246.94, 293.66), (110.0, 220.0, 277.18, 329.63)]
    bar = 4.0
    for k in range(int(TOTAL / bar) + 1):
        ch = chords[k % 4]
        x = np.arange(int((bar + 1) * SR)) / SR
        env = np.minimum(x / 1.1, 1) * np.clip((bar + 1 - x) / 1.0, 0, 1)
        pad = sum(np.sin(2*np.pi*f*x) + .5*np.sin(2*np.pi*f*1.004*x) for f in ch) * env / 12
        add(buf, pad.astype(np.float32), k * bar, .55)
        for n in range(8):
            f = ch[(0, 2, 1, 3, 2, 1, 3, 2)[n]] * 2
            add(buf, tone(f, .9, 5.5).astype(np.float32), k * bar + n * bar / 8, .10 if n % 4 else .16)
    return buf

def level(v, target=.11, ceiling=.8):
    """Match the speaking loudness of different voices; soft-limit the odd sharp peak."""
    active = v[np.abs(v) > .02]
    v = v * (target / max(np.sqrt(np.mean(active ** 2)) if len(active) else 0, 1e-3))
    knee = ceiling * .75
    over = np.abs(v) > knee
    v[over] = np.sign(v[over]) * (knee + (ceiling - knee) * np.tanh((np.abs(v[over]) - knee) / (ceiling - knee)))
    return v

def soundtrack():
    n = int(TOTAL * SR)
    voice = np.zeros(n, np.float32)
    for sc in TL:
        for q in sc['cues']:
            v = level(read_wav(q['wav']))
            add(voice, v, sc['start'] + q['t'])
    bed = music()[:n]
    act = (np.abs(voice) > .01).astype(np.float32)
    win = int(.35 * SR)
    cs = np.concatenate([[0], np.cumsum(act, dtype=np.float64)])
    lo = np.clip(np.arange(n) - win, 0, n); hi = np.clip(np.arange(n) + win, 0, n)
    duck = np.clip((cs[hi] - cs[lo]) / (.35 * win), 0, 1)
    bed *= (.30 - .20 * duck).astype(np.float32)
    mix = voice + bed
    def cue(i, key): return TL[i]['start'] + next(q['t'] for q in TL[i]['cues'] if q['key'] == key)
    def chime(at, g=.16):
        add(mix, tone(880, .8, 6).astype(np.float32), at, g); add(mix, tone(1318.5, 1.0, 5).astype(np.float32), at + .13, g)
    def ring(at0):
        for m in range(10): add(mix, tone(480 if m % 2 else 440, .08, 12).astype(np.float32), at0 + m * .06, .07)
    if FILM == '':
        chime(cue(5, 'tnum') + .4); chime(cue(5, 'sms') + 2.9, .1); chime(cue(7, 'f') + 2.9); chime(cue(8, 'b') + 1.2, .1); chime(cue(8, 'd') + .1)
        for k in range(2): ring(cue(1, 'a') + k * 1.4)       # unanswered ring
    else:
        ring(cue(3, 'greet') - .75)                           # the call connects
        chime(cue(4, 'b') + 5.6); chime(cue(5, 'box') - .6); chime(cue(6, 'c') + 3.4, .1)
    fi, fo = int(.8 * SR), int(2.0 * SR)
    mix[:fi] *= np.linspace(0, 1, fi); mix[-fo:] *= np.linspace(1, 0, fo)
    mix = np.clip(mix / max(1.0, np.abs(mix).max() / .95), -1, 1)
    with wavfile.open(str(OUT / f'soundtrack{FILM}.wav'), 'wb') as w:
        w.setnchannels(1); w.setsampwidth(2); w.setframerate(SR); w.writeframes((mix * 32767).astype(np.int16).tobytes())

def srt():
    def ts(s):
        ms = int(round(s * 1000)); return f'{ms//3600000:02d}:{ms//60000%60:02d}:{ms//1000%60:02d},{ms%1000:03d}'
    rows = [(sc['start'] + q['t'], q) for sc in TL for q in sc['cues']]
    (OUT / f'{TITLE}.srt').write_text(''.join(
        f"{i}\n{ts(s)} --> {ts(s + q['d'] + .15)}\n{(NAMES[q['who']] + ': ') if NAMES[q['who']] else ''}{q['text']}\n\n"
        for i, (s, q) in enumerate(rows, 1)))

def main():
    OUT.mkdir(exist_ok=True)
    if '--stills' in sys.argv:
        for s in sys.argv[sys.argv.index('--stills') + 1:]:
            if s == '--film' or s == FILM: continue
            surf = surface(); frame(cairo.Context(surf), float(s)); surf.write_to_png(str(OUT / f'still{FILM}_{float(s):06.1f}.png'))
        return
    soundtrack(); srt()
    frames = int(TOTAL * FPS); step = 450
    jobs = [(i, f, min(f + step, frames)) for i, f in enumerate(range(0, frames, step))]
    with Pool(6, maxtasksperchild=1) as pool:
        parts = pool.map(chunk, jobs, chunksize=1)
    (OUT / f'parts{FILM}.txt').write_text(''.join(f"file '{p.name}'\n" for p in parts))
    final = OUT / f'{TITLE}_1440p.mp4'
    subprocess.run(['ffmpeg', '-loglevel', 'error', '-y', '-f', 'concat', '-safe', '0', '-i', str(OUT / f'parts{FILM}.txt'),
                    '-i', str(OUT / f'soundtrack{FILM}.wav'), '-map', '0:v', '-map', '1:a', '-c:v', 'copy',
                    '-af', 'loudnorm=I=-16:TP=-1.5:LRA=11', '-ar', '48000', '-c:a', 'aac', '-b:a', '192k',
                    '-movflags', '+faststart', '-shortest', str(final)], check=True)
    for p in parts: p.unlink()
    (OUT / f'parts{FILM}.txt').unlink()
    print(final)

if __name__ == '__main__':
    main()
