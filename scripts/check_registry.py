#!/usr/bin/env python3
"""Validate models/registry.yaml. --release also requires verified licences and checksums."""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

import yaml

PODS = {"vad", "denoise", "lid", "asr", "nlu", "llm", "tts"}
QUANTS = {"fp32", "fp16", "int8", "int4", "q4f16"}
REGISTRY = Path(__file__).resolve().parent.parent / "models" / "registry.yaml"


def problems(doc: dict, release: bool = False) -> list[str]:
    out: list[str] = []
    seen: set[str] = set()
    for entry in doc.get("models") or []:
        m = {**doc.get("defaults", {}), **entry}
        name = m.get("name") or "<unnamed>"
        if name in seen:
            out.append(f"{name}: duplicate name")
        seen.add(name)
        for key in ("name", "source", "licence"):
            if not m.get(key) or str(m[key]).lower() == "unknown":
                out.append(f"{name}: {key} is missing or unknown")
        if m.get("pod") not in PODS:
            out.append(f"{name}: unknown pod {m.get('pod')!r}")
        if m.get("quant") not in QUANTS:
            out.append(f"{name}: unknown quant {m.get('quant')!r}")
        if release:
            if m.get("licence_verified") is not True:
                out.append(f"{name}: licence not verified")
            if not m.get("sha256"):
                out.append(f"{name}: sha256 missing")
    if not seen:
        out.append("registry has no models")
    return out


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--release", action="store_true")
    args = parser.parse_args()
    found = problems(yaml.safe_load(REGISTRY.read_text()), args.release)
    print("\n".join(found) or "registry ok")
    return 1 if found else 0


if __name__ == "__main__":
    sys.exit(main())
