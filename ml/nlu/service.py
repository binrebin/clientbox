"""NluService. Only ExtractFeedback is implemented; Analyze arrives in M1.

FEEDBACK_BACKEND selects who rates a call: fake (default) or bedrock.
"""

from __future__ import annotations

import logging
import os

import grpc

import common  # noqa: F401 - puts the generated code on the path
from nlu.feedback import FakeExtractor
from nlu.types import ExtractionError
from voicecrm.v1 import feedback_pb2, nlu_pb2, nlu_pb2_grpc

log = logging.getLogger("voicecrm.ml.nlu")


def load_extractor(env=None):
    """Fail loudly on a bad setting rather than falling back to the fake."""
    env = os.environ if env is None else env
    kind = env.get("FEEDBACK_BACKEND") or "fake"
    if kind == "fake":
        return FakeExtractor()
    if kind == "bedrock":
        from nlu.bedrock import BedrockExtractor  # needs the "bedrock" extra

        return BedrockExtractor(env)
    raise ValueError(f"unknown FEEDBACK_BACKEND {kind!r}")


class NluService(nlu_pb2_grpc.NluServiceServicer):
    def __init__(self, extractor):
        self.extractor = extractor

    def ExtractFeedback(self, request, context):
        try:
            result = self.extractor.extract(request.transcript)
        except ValueError as error:
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, str(error))
        except ExtractionError as error:
            # Retryable. The caller keeps the transcript and tries again later.
            context.abort(grpc.StatusCode.UNAVAILABLE, str(error))
        return nlu_pb2.ExtractFeedbackResponse(
            opinions=[
                feedback_pb2.Opinion(
                    kind=feedback_pb2.OpinionKind.Value(f"OPINION_KIND_{o.kind.upper()}"),
                    aspect=feedback_pb2.Aspect.Value(f"ASPECT_{o.aspect.upper()}"),
                    intensity=o.intensity,
                    confidence=o.confidence,
                    detail=o.detail,
                )
                for o in result.opinions
            ],
            rating=result.rating,
            rating_confidence=result.rating_confidence,
            rated_by=result.rated_by,
            input_tokens=result.input_tokens,
            output_tokens=result.output_tokens,
        )


def register(server: grpc.Server, extractor=None) -> None:
    extractor = extractor or load_extractor()
    log.info("call ratings by %s", type(extractor).__name__)
    nlu_pb2_grpc.add_NluServiceServicer_to_server(NluService(extractor), server)
