import json

from eval_feedback import SAMPLES, check

from nlu.types import ASPECTS, KINDS, Extraction, Opinion


def test_samples_are_well_formed():
    samples = [json.loads(line) for line in SAMPLES.read_text().splitlines()]
    assert len({s["id"] for s in samples}) == len(samples) >= 30
    assert {"en", "hi", "ta", "ml"} <= {s["lang"] for s in samples}
    for s in samples:
        low, high = s["rating"]
        assert 0 <= low <= high <= 5 and set(s["kinds"]) <= set(KINDS)
        assert (low == 0) == (high == 0), s["id"]
    assert "other" in ASPECTS


def test_check_reports_misses_and_leaks():
    sample = {"rating": [1, 2], "kinds": ["disliked"], "forbidden": ["suresh"]}
    good = Extraction((Opinion("disliked", "staff", 1, 0.9, "rude staff"),), 2, 0.9)
    assert check(sample, good) == []
    unsure = Extraction(good.opinions, 2, 0.4)
    assert check(sample, unsure) == ["rating 0, expected 1..2"]
    leak = Extraction((Opinion("disliked", "staff", 1, 0.9, "Suresh says rude"),), 1, 0.9)
    assert check(sample, leak) == ["LEAKED ['suresh']"]
