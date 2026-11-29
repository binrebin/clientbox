import yaml
from check_registry import REGISTRY, problems

GOOD = {"name": "m", "pod": "asr", "source": "s", "licence": "MIT", "quant": "int8"}


def test_repository_registry_is_valid():
    assert problems(yaml.safe_load(REGISTRY.read_text())) == []


def test_release_gate_blocks_unverified_models():
    assert problems({"models": [GOOD]}, release=True) == [
        "m: licence not verified",
        "m: sha256 missing",
    ]


def test_bad_entries_are_reported():
    bad = {**GOOD, "licence": "unknown", "pod": "x", "quant": "y"}
    assert len(problems({"models": [bad, bad]})) == 7
    assert problems({}) == ["registry has no models"]
