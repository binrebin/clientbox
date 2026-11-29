# ADR 0012: Claude Haiku 4.5 on Amazon Bedrock rates calls, in India

Status: accepted (product owner) · 2026-11-29 · changes the score formula of ADR 0011

## Context
The product owner asked for a Bedrock model such as Haiku to give each call a rating out of 5 from the text. The brief requires data to stay in India. AWS's model cards (read 2026-11-29) list, from Mumbai:
- Claude Haiku 5.5: global cross-Region inference only. https://docs.aws.amazon.com/bedrock/latest/userguide/model-card-anthropic-claude-haiku-5-5.html
- Claude Haiku 4.5: an India geographic profile routing between Mumbai and Hyderabad. https://docs.aws.amazon.com/bedrock/latest/userguide/model-card-anthropic-claude-haiku-4-5.html

## Decision
Use `in.anthropic.claude-haiku-4-5-20251001-v1:0` through `bedrock-runtime` (the Anthropic SDK's `AnthropicBedrock` client, structured outputs). The model returns a 1-5 rating (0 for no opinion), a coarse certainty, and the likes, dislikes and suggestions. The reviews service takes the rating as the call's score only when it is confident enough and a like or dislike supports it. This runs in the NLU pod behind `FEEDBACK_BACKEND=bedrock`; the default is a keyword fake.

## Consequences
- This is a hosted model, an exception to the brief's "all models on ONNX Runtime".
- The pod refuses a non-`in.` profile or non-India region unless `ALLOW_NON_INDIA_INFERENCE=true`.
- The `anthropic` package must stay below 2.0: later releases send an API version Bedrock rejects for models below 4.7. Moving to a 4.7+ model means upgrading the SDK too.
- AWS lists Haiku 4.5's "EOL no sooner than" date as 2026-10-16, which has passed. It is still Active, but watch for a legacy notice; recheck whether a newer Haiku has gained India routing.
- Scores can vary between runs and model versions. Each signal stores `rated_by` (model and prompt version). Changing either needs the evaluation rerun.
- Certainty is the model's own coarse report, not a calibrated probability.
- Transcripts (phone-like digit runs hidden) are processed by Amazon Bedrock. The privacy notice, DPDP records and the AWS agreement need legal review. Names are not removed before the call.
- Prompt injection is mitigated (data tags, instructions to ignore, a rating needs a supporting opinion), not prevented.
- Not yet run against real Bedrock.
