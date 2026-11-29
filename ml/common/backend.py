"""Backend selection shared by all pods. ML_BACKEND=fake|onnx."""

from __future__ import annotations

import os
from dataclasses import dataclass


@dataclass(frozen=True)
class Backend:
    pod: str
    kind: str


def load_backend(pod: str, env: dict[str, str] | None = None) -> Backend:
    """Return the configured backend, failing loudly rather than silently faking."""
    kind = (os.environ if env is None else env).get("ML_BACKEND", "fake")
    if kind == "fake":
        return Backend(pod, kind)
    if kind == "onnx":
        raise NotImplementedError(f"{pod}: the ONNX backend arrives in milestone M1")
    raise ValueError(f"{pod}: unknown ML_BACKEND {kind!r}")
