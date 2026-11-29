"""Runs a feedback extractor over eval/feedback/samples.jsonl.

    cd ml && uv run python ../scripts/eval_feedback.py --backend fake
    cd ml && uv run python ../scripts/eval_feedback.py --backend bedrock --confirm-billing

The Bedrock run makes one billed request per sample on your AWS account.
These samples are made-up smoke tests with hand-written expectations. They are
not an accuracy benchmark: that needs real, consented, native-labelled calls.
"""

from __future__ import annotations

import argparse
import json
import sys
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "ml"))

from nlu.service import load_extractor
from nlu.types import ExtractionError

SAMPLES = Path(__file__).resolve().parent.parent / "eval" / "feedback" / "samples.jsonl"
MIN_CONFIDENCE = 0.6  # the reviews service ignores anything less certain


def check(sample: dict, result) -> list[str]:
    """What is wrong with one result; empty means it met every expectation."""
    problems = []
    low, high = sample["rating"]
    counted = result.rating if result.rating_confidence >= MIN_CONFIDENCE else 0
    if not low <= counted <= high:
        problems.append(f"rating {counted}, expected {low}..{high}")
    kinds = {o.kind for o in result.opinions if o.confidence >= MIN_CONFIDENCE}
    missing = set(sample["kinds"]) - kinds
    if missing:
        problems.append(f"missed {sorted(missing)}")
    details = " ".join(o.detail for o in result.opinions).lower()
    leaked = [word for word in sample["forbidden"] if word in details]
    if leaked:
        problems.append(f"LEAKED {leaked}")
    return problems


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--backend", choices=["fake", "bedrock"], default="fake")
    parser.add_argument("--confirm-billing", action="store_true")
    args = parser.parse_args()
    samples = [json.loads(line) for line in SAMPLES.read_text().splitlines() if line.strip()]
    if args.backend == "bedrock" and not args.confirm_billing:
        print(f"This makes {len(samples)} billed Bedrock requests. Add --confirm-billing to run.")
        return 2
    import os

    extractor = load_extractor({**os.environ, "FEEDBACK_BACKEND": args.backend})

    passed, errors, leaks, seconds, tokens_in, tokens_out = 0, 0, 0, [], 0, 0
    for sample in samples:
        start = time.perf_counter()
        try:
            result = extractor.extract(sample["text"])
        except ExtractionError as error:
            errors += 1
            print(f"ERROR {sample['id']}: {error}")
            if errors >= 3 and passed == 0:
                print("Stopping: check AWS credentials and Bedrock model access.")
                break
            continue
        seconds.append(time.perf_counter() - start)
        tokens_in += result.input_tokens
        tokens_out += result.output_tokens
        problems = check(sample, result)
        passed += not problems
        leaks += any(p.startswith("LEAKED") for p in problems)
        if problems:
            print(f"MISS  {sample['id']} {sample['tags']}: {'; '.join(problems)}")

    ordered = sorted(seconds) or [0.0]
    print(f"\nbackend={args.backend}  met expectations: {passed}/{len(samples)}  errors: {errors}")
    print(f"samples whose detail leaked a name or number: {leaks}")
    print(
        f"latency p50={ordered[len(ordered) // 2]:.2f}s "
        f"p95={ordered[min(len(ordered) - 1, int(len(ordered) * 0.95))]:.2f}s"
    )
    print(f"tokens in={tokens_in} out={tokens_out}")
    return 1 if errors or leaks else 0


if __name__ == "__main__":
    sys.exit(main())
