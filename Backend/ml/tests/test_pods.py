import importlib

import pytest

from common.backend import load_backend
from common.healthcheck import check
from common.server import build_server

PODS = ["vad", "denoise", "lid", "asr", "nlu", "llm", "tts"]


@pytest.mark.parametrize("pod", PODS)
def test_pod_answers_health_check(pod, monkeypatch):
    monkeypatch.delenv("ML_BACKEND", raising=False)
    importlib.import_module(pod)
    server, port = build_server(pod, "127.0.0.1:0")
    server.start()
    try:
        assert check(f"127.0.0.1:{port}")
        assert check(f"127.0.0.1:{port}", service=pod)
        assert not check(f"127.0.0.1:{port}", service="other")
    finally:
        server.stop(grace=None)


def test_health_check_fails_when_nothing_listens():
    assert not check("127.0.0.1:1", timeout=0.5)


def test_backend_selection():
    assert load_backend("asr", {}).kind == "fake"
    with pytest.raises(NotImplementedError):
        load_backend("asr", {"ML_BACKEND": "onnx"})
    with pytest.raises(ValueError):
        load_backend("asr", {"ML_BACKEND": "torch"})
