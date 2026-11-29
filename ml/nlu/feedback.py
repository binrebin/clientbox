"""Fake feedback extractor: keyword rules, NOT a model.

It stands in for the M1 model so the path from a caller's words to a rating can be
tested. It handles only short, plain sentences in en, hi, ta and ml. It leaves
`detail` empty, so it can never copy a caller's name into the owner's summary.
"""

from __future__ import annotations

import math
import re

from nlu.types import DISLIKED, LIKED, SUGGESTION, Extraction, Opinion

FAKE_CONFIDENCE = 0.9
FAKE_NAME = "fake-keywords"
NORMAL, STRONG = 0.6, 1.0

# English entries match whole words; Indic entries match inside words, because
# those languages attach endings to them.
ASPECTS = {
    "staff": ["staff", "owner", "behaviour", "behavior", "स्टाफ", "ஊழியர்", "ജീവനക്കാർ"],
    "price": [
        "price",
        "cost",
        "rate",
        "charge",
        "expensive",
        "costly",
        "cheap",
        "दाम",
        "महंगा",
        "விலை",
        "വില",
    ],
    "timeliness": [
        "late",
        "delay",
        "delayed",
        "quick",
        "quickly",
        "slow",
        "fast",
        "देर",
        "தாமதம்",
        "வேகம்",
        "വൈകി",
    ],
    "quality": ["quality", "product", "work", "mixer", "repair", "क्वालिटी", "தரம்", "ഗുണനിലവാരം"],
    "delivery": ["delivery", "डिलीवरी", "டெலிவரி", "ഡെലിവറി"],
    "stock": ["stock", "available", "स्टॉक", "ஸ்டாக்", "സ്റ്റോക്ക്"],
    "hours": ["open", "close", "timing", "hours", "sunday", "खोल", "திற", "തുറ"],
    "cleanliness": ["clean", "dirty", "साफ", "சுத்தம்", "വൃത്തി"],
    "service": ["service", "सेवा", "सर्विस", "சேவை", "സേവനം", "സർവീസ്"],
}
POSITIVE = [
    "good",
    "great",
    "excellent",
    "nice",
    "happy",
    "helpful",
    "friendly",
    "quick",
    "quickly",
    "fast",
    "clean",
    "cheap",
    "liked",
    "love",
    "अच्छा",
    "अच्छी",
    "बढ़िया",
    "நல்ல",
    "அருமை",
    "നല്ല",
    "മികച്ച",
]
NEGATIVE = [
    "bad",
    "poor",
    "worst",
    "late",
    "delay",
    "delayed",
    "slow",
    "rude",
    "dirty",
    "expensive",
    "costly",
    "broken",
    "unhappy",
    "खराब",
    "बेकार",
    "महंगा",
    "देर",
    "மோசம்",
    "தாமதம்",
    "മോശം",
    "വൈകി",
]
INTENSIFIERS = [
    "very",
    "really",
    "so",
    "too",
    "extremely",
    "worst",
    "excellent",
    "बहुत",
    "ரொம்ப",
    "மிகவும்",
    "വളരെ",
]
NEGATIONS = ["not", "never", "no", "नहीं", "இல்லை", "അല്ല", "ഇല്ല"]
SUGGEST = ["should", "suggest", "please", "better if", "would be better", "चाहिए", "வேண்டும்", "വേണം"]
CLAUSES = re.compile(r"[.!?;,।\n]|\bbut\b|\band\b|लेकिन|ஆனால்|പക്ഷേ")


def _has(clause: str, words: set[str], terms: list[str]) -> bool:
    for term in terms:
        if term.isascii():
            if (term in clause) if " " in term else (term in words):
                return True
        elif term in clause:
            return True
    return False


def extract(transcript: str) -> list[Opinion]:
    """Opinions in the caller's words. A plain question yields none."""
    found: dict[tuple[str, str], Opinion] = {}
    # Keep the question mark with its clause, so questions can be skipped.
    for sentence in re.split(r"(?<=[.!?।\n])", transcript.lower()):
        if sentence.rstrip().endswith("?"):
            continue
        for clause in CLAUSES.split(sentence):
            words = set(re.findall(r"[a-z']+", clause))
            aspect = next(
                (a for a, terms in ASPECTS.items() if _has(clause, words, terms)), "other"
            )
            if _has(clause, words, SUGGEST):
                kind = SUGGESTION
            else:
                good, bad = _has(clause, words, POSITIVE), _has(clause, words, NEGATIVE)
                if good == bad:  # neither, or too mixed to tell
                    continue
                negated = _has(clause, words, NEGATIONS) or any(w.endswith("n't") for w in words)
                kind = LIKED if good != negated else DISLIKED
            intensity = STRONG if _has(clause, words, INTENSIFIERS) else NORMAL
            old = found.get((kind, aspect))
            if old is None or intensity > old.intensity:
                found[(kind, aspect)] = Opinion(kind, aspect, intensity, FAKE_CONFIDENCE)
    return list(found.values())


class FakeExtractor:
    """Keyword rules with a simple made-up rating: 3, plus twice the strength of
    what was liked, minus twice what was disliked, within 1..5."""

    def extract(self, transcript: str) -> Extraction:
        opinions = tuple(extract(transcript))
        voting = [o for o in opinions if o.kind != SUGGESTION]
        if not voting:
            return Extraction(opinions=opinions, rated_by=FAKE_NAME)
        balance = sum(o.intensity if o.kind == LIKED else -o.intensity for o in voting)
        rating = math.floor(min(5.0, max(1.0, 3 + 2 * balance)) + 0.5)
        return Extraction(opinions, rating, FAKE_CONFIDENCE, FAKE_NAME)
