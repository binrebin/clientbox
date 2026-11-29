"""What any feedback extractor returns."""

from __future__ import annotations

from dataclasses import dataclass

LIKED, DISLIKED, SUGGESTION = "liked", "disliked", "suggestion"
KINDS = (LIKED, DISLIKED, SUGGESTION)
ASPECTS = (
    "service",
    "staff",
    "price",
    "quality",
    "timeliness",
    "delivery",
    "stock",
    "hours",
    "cleanliness",
    "other",
)


@dataclass(frozen=True)
class Opinion:
    kind: str
    aspect: str
    intensity: float
    confidence: float
    detail: str = ""


@dataclass(frozen=True)
class Extraction:
    opinions: tuple[Opinion, ...] = ()
    rating: int = 0  # 1..5; 0 means the caller expressed no opinion
    rating_confidence: float = 0.0
    rated_by: str = ""
    input_tokens: int = 0
    output_tokens: int = 0


class ExtractionError(Exception):
    """No trustworthy result. Never replaced by a guess or another extractor."""
