import grpc
import pytest

from common.server import build_server
from nlu.feedback import FakeExtractor, extract
from nlu.service import register
from voicecrm.v1 import feedback_pb2, nlu_pb2, nlu_pb2_grpc


def kinds(text):
    return sorted((o.kind, o.aspect, o.intensity) for o in extract(text))


def test_likes_dislikes_and_suggestions():
    text = (
        "The staff were very helpful, but the repair was late. You should open earlier on Sunday."
    )
    assert kinds(text) == [
        ("disliked", "timeliness", 0.6),
        ("liked", "staff", 1.0),
        ("suggestion", "hours", 0.6),
    ]


@pytest.mark.parametrize(
    ("text", "kind", "aspect"),
    [
        ("आपकी सेवा बहुत अच्छी है।", "liked", "service"),
        ("दाम महंगा है।", "disliked", "price"),
        ("உங்கள் சேவை ரொம்ப நல்ல.", "liked", "service"),
        ("டெலிவரி தாமதம்.", "disliked", "timeliness"),
        ("നിങ്ങളുടെ സേവനം വളരെ നല്ലതാണ്.", "liked", "service"),
        ("ഡെലിവറി വൈകി.", "disliked", "timeliness"),
    ],
)
def test_indic_sentences(text, kind, aspect):
    assert [(o.kind, o.aspect) for o in extract(text)] == [(kind, aspect)]


@pytest.mark.parametrize(
    "text",
    ["", "What time do you open?", "Is the mixer in good stock?", "I bought a mixer on Tuesday."],
)
def test_enquiries_and_plain_facts_have_no_opinion(text):
    assert extract(text) == []


def test_negation_flips_and_repeats_count_once():
    assert kinds("The service was not good.") == [("disliked", "service", 0.6)]
    assert len(extract("good service. good service. good service.")) == 1


def test_names_never_reach_the_output():
    opinions = extract("This is Suresh, 9876543210. Suresh says the service is bad.")
    assert opinions and all(o.detail == "" for o in opinions)


def test_grpc_extract_feedback():
    server, port = build_server("nlu", "127.0.0.1:0", register)
    server.start()
    try:
        with grpc.insecure_channel(f"127.0.0.1:{port}") as channel:
            stub = nlu_pb2_grpc.NluServiceStub(channel)
            reply = stub.ExtractFeedback(
                nlu_pb2.ExtractFeedbackRequest(transcript="The staff were rude.", lang="en"),
                timeout=5,
            )
            with pytest.raises(grpc.RpcError) as error:
                stub.Analyze(nlu_pb2.AnalyzeRequest(text="x"), timeout=5)
        assert error.value.code() == grpc.StatusCode.UNIMPLEMENTED
    finally:
        server.stop(grace=None)
    [opinion] = reply.opinions
    assert opinion.kind == feedback_pb2.OPINION_KIND_DISLIKED
    assert opinion.aspect == feedback_pb2.ASPECT_STAFF
    assert (reply.rating, reply.rated_by) == (2, "fake-keywords")


@pytest.mark.parametrize(
    ("text", "rating"),
    [
        ("The staff were very helpful.", 5),
        ("The staff were helpful.", 4),
        ("The staff were very rude.", 1),
        ("The staff were helpful but the price is expensive.", 3),
        ("What time do you open?", 0),
        ("You should open on Sunday.", 0),
    ],
)
def test_fake_rating(text, rating):
    result = FakeExtractor().extract(text)
    assert (result.rating, result.rated_by) == (rating, "fake-keywords")
    assert (result.rating_confidence > 0) == (rating > 0)
