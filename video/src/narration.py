"""Lines from SCRIPT.md, the temporary espeak-ng voice, and the timeline built from it.

To use a recorded or better voice: put assets/voice/<cue id>.wav (for example s6_03.wav) and rebuild.
"""
import json, subprocess, wave
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
AUDIO = ROOT / 'assets/audio'
RECORDED = ROOT / 'assets/voice'

VOICE = {  # espeak voice, words per minute, pitch
    'NARRATOR': ('en-gb+m3', 152, 42), 'AGENT': ('en-gb+f3', 156, 58),
    'NEHA': ('en-us+f4', 160, 66), 'RAVI': ('en-us+m1', 158, 45),
    'LAKSHMI': ('ta+f3', 140, 55), 'RAHIM': ('hi+m3', 140, 32), 'PRIYA': ('ml+f4', 145, 62),
}

# scene: (start, end, [(cue key, speaker, spoken text, subtitle or None)])
N = 'NARRATOR'
SCENES = [
 (0, 16, [('a', N, "Every day, customers have something to tell the shops they depend on.", None),
          ('b', N, "A question. A complaint. A thank-you.", None),
          ('c', N, "This is GloveBox.", None)]),
 (16, 34, [('a', N, "At the busiest hour, Meena can't pick up.", None),
           ('b', N, "Messages go unread. Complaints are forgotten.", None),
           ('c', N, "And many customers would rather speak than type a review.", None),
           ('d', N, "So a good shop's good work often goes unheard.", None)]),
 (34, 50, [('a', N, "It starts at the counter. A QR code invites you to speak.", None),
           ('b', N, "Point your phone's camera at it, and the shop's page opens.", None),
           ('c', N, "No form. No star buttons.", None)]),
 (50, 74, [('a', N, "From the web page, planned in four languages, one tap opens your phone's dialler for an ordinary call.", None),
           ('b', N, "Or use the GloveBox app, on Android or Apple.", None),
           ('c', N, "The app can also take a voice message of up to a minute.", None),
           ('d', N, "That message won't count toward a rating until there's a way to verify who sent it.", None)]),
 (74, 90, [('a', N, "Shops don't need a new number. GloveBox plans to share a pool.", None),
           ('b', N, "When you tap Call, one free number is linked to this shop.", None),
           ('c', N, "Start within thirty seconds.", None),
           ('d', N, "When the call ends, the number is free again.", None)]),
 (90, 140, [('greet', 'AGENT', "Hello, this is Meena Appliance Care. This call is recorded. Tell me what you need.", None),
            ('ask', 'NEHA', "What's the price of the mixer?", None),
            ('ans', 'AGENT', "The mixer is two thousand five hundred rupees.", None),
            ('only', N, "Answers come only from the shop's own information.", None),
            ('guess', N, "If it isn't there, the agent doesn't guess. It says it will check with the owner.", None),
            ('broke', 'RAVI', "The mixer I bought has stopped working.", None),
            ('tnum', 'AGENT', "Your ticket number is four, zero, seven, one.", None),
            ('sms', N, "A complaint gets a ticket number, read aloud and sent by SMS.", None),
            ('ta', 'LAKSHMI', "உங்கள் சேவை ரொம்ப நல்லா இருக்கு.", "உங்கள் சேவை ரொம்ப நல்லா இருக்கு.  (Your service is very good.)"),
            ('hi', 'RAHIM', "आपकी सेवा बहुत अच्छी है।", "आपकी सेवा बहुत अच्छी है।  (Your service is very good.)"),
            ('ml', 'PRIYA', "നിങ്ങളുടെ സേവനം വളരെ നല്ലതാണ്.", "നിങ്ങളുടെ സേവനം വളരെ നല്ലതാണ്.  (Your service is very good.)"),
            ('own', N, "Speak naturally, in your own language.", None),
            ('person', N, "Need a person? The agent can flag it for the owner.", None)]),
 (140, 156, [('a', N, "Behind the call, the design cleans up noise, recognises the language, and turns speech into text.", None),
             ('b', N, "AI then works out what you need, and what you liked, disliked or suggested.", None)]),
 (156, 182, [('a', N, "Nobody is asked for stars. AI scores only what callers liked or disliked.", None),
             ('b', N, "Plain questions don't vote.", None),
             ('c', N, "Staff, silent and very short calls are left out.", None),
             ('d', N, "Sudden bursts count for less.", None),
             ('e', N, "One number gets one vote per shop.", None),
             ('f', N, "And a rating goes public only after five different callers share an opinion.", None)]),
 (182, 208, [('a', N, "Meena doesn't have to chase it all.", None),
             ('b', N, "After a call with feedback, a short summary is planned for her WhatsApp, plus a weekly digest: what people liked, disliked and suggested.", None),
             ('c', N, "No caller is named, though a small shop may still recognise someone.", None),
             ('d', N, "A spoken soundbox summary and an owner app are planned too.", None),
             ('e', N, "To follow up, she uses the ticket number.", None)]),
 (208, 223, [('a', N, "On the public website, people can find shops and see ratings that began with real calls.", None),
             ('b', N, "The app can show shops nearby.", None),
             ('c', N, "Paying never changes a score, and recordings are never made public.", None)]),
 (223, 235, [('a', N, "One voice in. The right help out.", None),
             ('b', N, "GloveBox: let your work be your marketing.", None)]),
]
LEAD = [3.0, .6, .6, .5, .5, .7, .5, .5, .5, .5, 1.2]

def duration(p):
    with wave.open(str(p)) as w:
        return w.getnframes() / w.getframerate()

def speak(path, who, text, speed):
    v, wpm, pitch = VOICE[who]
    subprocess.run(['espeak-ng', '-v', v, '-s', str(int(wpm * speed)), '-p', str(pitch), '-w', str(path), text], check=True)

def use(film):
    """Switch to another film's lines, e.g. use('3') for film3.py. The default is the first film."""
    global SCENES, LEAD, AUDIO, RECORDED
    if film:
        mod = __import__(f'film{film}')
        SCENES, LEAD = mod.SCENES, mod.LEAD
        AUDIO, RECORDED = ROOT / f'assets/audio{film}', ROOT / f'assets/voice{film}'

def build():
    AUDIO.mkdir(parents=True, exist_ok=True)
    out = []
    for i, (start, end, cues) in enumerate(SCENES):
        room = end - start - LEAD[i] - .35
        speed = 1.0
        while True:
            paths = []
            for j, (key, who, text, _) in enumerate(cues):
                own = RECORDED / f's{i+1}_{j+1:02d}.wav'
                p = own if own.exists() else AUDIO / f's{i+1}_{j+1:02d}.wav'
                if not own.exists():
                    speak(p, who, text, speed)
                paths.append(p)
            durs = [duration(p) for p in paths]
            spare = room - sum(durs)
            if spare >= .12 * (len(cues) - 1):
                break
            speed += .04
            if speed > 1.4:
                raise SystemExit(f'scene {i+1} does not fit its slot')
        gap = min(spare / max(len(cues) - 1, 1), 1.1)
        t, items = LEAD[i], []
        for (key, who, text, sub), p, d in zip(cues, paths, durs):
            items.append(dict(key=key, who=who, text=sub or text, t=t, d=d, wav=str(p)))
            t += d + gap
        out.append(dict(start=start, end=end, speed=round(speed, 2), cues=items))
        print(f'scene {i+1}: speed x{speed:.2f}, gap {gap:.2f}s, ends {t-gap:.1f}/{end-start}s')
    (AUDIO / 'timeline.json').write_text(json.dumps(out, ensure_ascii=False, indent=1))

if __name__ == '__main__':
    import sys
    use(sys.argv[1] if len(sys.argv) > 1 else '')
    build()
