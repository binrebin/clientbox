"""Natural voice with AI4Bharat Indic Parler-TTS (Apache 2.0). Run with .venv-tts/bin/python.

    src/voice.py samples      short auditions in out/voice_samples/
    src/voice.py lines [3]    every line into assets/voice[3]/ (then run narration.py [3] and render.py [--film 3])
"""
import re, subprocess, sys, zlib
from pathlib import Path
import numpy as np, soundfile as sf, torch
from parler_tts import ParlerTTSForConditionalGeneration
from transformers import AutoTokenizer, set_seed

ROOT = Path(__file__).resolve().parent.parent
REPO, REV = 'ai4bharat/indic-parler-tts', '660bc53c64ae83150613264111708a0465211237'
STYLE = ("{name} speaks {manner}. The recording is of very high quality, with the voice very clear and close up, "
         "and no background noise.")
CALM = 'in a warm, friendly and expressive voice at a moderate pace'

class Voice:
    def __init__(self):
        self.dev = 'cuda' if torch.cuda.is_available() else 'cpu'
        dtype = torch.bfloat16 if self.dev == 'cuda' else torch.float32
        self.model = ParlerTTSForConditionalGeneration.from_pretrained(REPO, revision=REV, torch_dtype=dtype).to(self.dev).eval()
        self.prompt_tok = AutoTokenizer.from_pretrained(REPO, revision=REV)
        self.style_tok = AutoTokenizer.from_pretrained(self.model.config.text_encoder._name_or_path)
        self.rate = self.model.config.sampling_rate

    def say(self, name, text, manner=CALM, seed=None):
        d = self.style_tok(STYLE.format(name=name, manner=manner), return_tensors='pt').to(self.dev)
        p = self.prompt_tok(text, return_tensors='pt').to(self.dev)
        set_seed(zlib.crc32(f'{name}|{text}'.encode()) if seed is None else seed)
        with torch.inference_mode():
            out = self.model.generate(input_ids=d.input_ids, attention_mask=d.attention_mask,
                                      prompt_input_ids=p.input_ids, prompt_attention_mask=p.attention_mask)
        return trim(out.float().cpu().numpy().squeeze(), self.rate)

def trim(a, rate, floor=.008, pad=.08):
    loud = np.flatnonzero(np.abs(a) > floor)
    if not len(loud): return a
    return a[max(0, loud[0] - int(pad * rate)): loud[-1] + int(pad * rate * 2)]

NARR = ("It starts at the counter. A QR code invites you to speak. "
        "Point your phone's camera at it, and the shop's page opens.")
SAMPLES = [
    ('1_narrator_Mary', 'Mary', NARR),
    ('2_narrator_Thoma', 'Thoma', NARR),
    ('3_agent_Swapna', 'Swapna', "Hello, this is Meena Appliance Care. This call is recorded. Tell me what you need."),
    ('4_neha_Sneha', 'Sneha', "What's the price of the mixer?"),
    ('5_ravi_Aakash', 'Aakash', "The mixer I bought has stopped working."),
    ('6_tamil_Jaya', 'Jaya', "உங்கள் சேவை ரொம்ப நல்லா இருக்கு."),
    ('7_hindi_Rohit', 'Rohit', "आपकी सेवा बहुत अच्छी है।"),
    ('8_malayalam_Anjali', 'Anjali', "നിങ്ങളുടെ സേവനം വളരെ നല്ലതാണ്."),
]

def samples():
    out = ROOT / 'out/voice_samples'; out.mkdir(parents=True, exist_ok=True)
    v = Voice(); reel = []
    for fname, name, text in SAMPLES:
        a = v.say(name, text)
        sf.write(out / f'{fname}.wav', a, v.rate)
        reel += [a, np.zeros(int(v.rate * .9), a.dtype)]
        print(f'{fname}: {len(a)/v.rate:.2f}s, peak {np.abs(a).max():.2f}', flush=True)
    sf.write(out / 'all_samples.wav', np.concatenate(reel), v.rate)
    if v.dev == 'cuda': print(f'peak GPU memory {torch.cuda.max_memory_allocated()/2**30:.2f} GB')

CAST = {'NARRATOR': 'Thoma', 'AGENT': 'Swapna', 'NEHA': 'Sneha', 'RAVI': 'Aakash',
        'LAKSHMI': 'Jaya', 'RAHIM': 'Rohit', 'PRIYA': 'Anjali'}
SAY = {'GloveBox': 'Glove Box'}      # spoken spelling only; subtitles keep the written one
TAKES = 3
MAX_TEMPO = 1.18

def sentences(text):
    return [s for s in re.split(r'(?<=[.?!:])\s+', text) if s]

def best_takes(v, name, text, n=TAKES):
    """Several takes of one sentence, ordered with the median length first: skips and repeats show up as outliers."""
    base = zlib.crc32(f'{name}|{text}'.encode())
    takes = [v.say(name, text, seed=base + k) for k in range(n)]
    mid = float(np.median([len(a) for a in takes]))
    spread = (max(map(len, takes)) - min(map(len, takes))) / mid
    return min(takes, key=lambda a: abs(len(a) - mid)), spread

def lines(film=''):
    sys.path.insert(0, str(ROOT / 'src'))
    import narration
    narration.use(film)
    SCENES, LEAD, out = narration.SCENES, narration.LEAD, narration.RECORDED
    cast = __import__(f'film{film}').CAST if film else CAST
    out.mkdir(parents=True, exist_ok=True)
    v = Voice(); report = []
    for i, (start, end, cues) in enumerate(SCENES):
        made = []
        for j, (key, who, text, _) in enumerate(cues):
            for a_, b_ in SAY.items(): text = text.replace(a_, b_)
            parts, spreads = [], []
            for s in sentences(text):
                a, spread = best_takes(v, cast[who], s, 5 if len(s.split()) < 4 else TAKES)
                parts += [a, np.zeros(int(v.rate * .12), a.dtype)]; spreads.append(spread)
            a = np.concatenate(parts[:-1]); a = a * (.9 / np.abs(a).max())
            path = out / f's{i+1}_{j+1:02d}.wav'
            sf.write(path, a, v.rate); made.append((path, len(a) / v.rate))
            words = len(text.split())
            report.append((path.stem, who, round(len(a) / v.rate, 2), words, round(max(spreads), 2)))
            print(path.stem, who, f'{len(a)/v.rate:.2f}s', f'{words}w', f'take spread {max(spreads):.0%}', flush=True)
        # speed a whole scene up slightly, keeping pitch, if its lines overrun the slot
        room = end - start - LEAD[i] - .35 - .14 * (len(cues) - 1)
        tempo = sum(d for _, d in made) / room
        if tempo > MAX_TEMPO:
            print(f'scene {i+1}: would need x{tempo:.2f}, over the limit', flush=True)
        if tempo > 1:
            for path, _ in made:
                tmp = path.with_suffix('.tmp.wav')
                subprocess.run(['ffmpeg', '-loglevel', 'error', '-y', '-i', str(path), '-af', f'atempo={tempo:.4f}', str(tmp)], check=True)
                tmp.replace(path)
        print(f'scene {i+1}: lines {sum(d for _, d in made):.1f}s, room {room:.1f}s, tempo x{max(tempo, 1):.2f}', flush=True)

if __name__ == '__main__':
    {'samples': samples, 'lines': lines}[sys.argv[1]](*sys.argv[2:])
