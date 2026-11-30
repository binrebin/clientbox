# GloveBox explainer video

3:55, 2560 × 1440, 30 fps. Script: [SCRIPT.md](SCRIPT.md).

Needs Linux with Python 3 (pycairo, PyGObject with Pango, Pillow, NumPy), ffmpeg, espeak-ng, and the Ubuntu and
Noto fonts. Run from this folder:

```bash
python3 src/cut.py
```

```bash
python3 src/narration.py
```

```bash
python3 src/render.py
```

The video and subtitle file are written to `out/`, which Git ignores.

## Second film: "How Is Meena's Shop?" (2:37)
Script: [SCRIPT_v3.md](SCRIPT_v3.md). Lines and voices are in `src/film3.py`, scenes in `src/scenes3.py`.

```bash
PYTHONWARNINGS=ignore .venv-tts/bin/python src/voice.py lines 3
```

```bash
python3 src/narration.py 3
```

```bash
python3 src/render.py --film 3
```

`voice.py` overwrites every line. Two lines in `assets/voice3/` were redone by hand with five takes each: `s4_04.wav`
(thank you) and `s6_03.wav` (soundbox summary, with the colons spoken as commas). Keep copies before running it again.

## Voice
The film uses AI4Bharat Indic Parler-TTS (Apache 2.0): Thoma narrates. `assets/voice/` holds the generated lines.
To make them again (needs the `.venv-tts` environment, about 6 GB, and a Hugging Face sign-in with access to the
model), run this, then `narration.py` and `render.py`:

```bash
PYTHONWARNINGS=ignore .venv-tts/bin/python src/voice.py lines
```

The environment was set up with `parler-tts` from GitHub, `soundfile` and `sentencepiece==0.2.0`. Newer
`sentencepiece` releases do not load with the protobuf version that Parler needs. Without `assets/voice/`,
`narration.py` falls back to the robotic espeak-ng voice.

To use human recordings instead, put one WAV per line in `assets/voice/`, named by scene and line number
(`s1_01.wav`, `s6_09.wav`, in the order listed in `src/narration.py`), then run the last two commands. Timings and
subtitles follow the new recordings. A scene whose recordings are too long for its slot stops the build.

## Use better artwork
The cast is cut from `assets/lineup.png` (1332 × 198) and enlarged, so close-ups are softer than the drawn
graphics. For new artwork, update the outlines in `src/cut.py`, which are in source-image pixels, and check the
sizes and positions in `src/scenes.py`.
