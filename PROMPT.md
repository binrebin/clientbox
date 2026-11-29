Role: You are a senior engineer building VoiceCRM, a cloud-first, voice-first customer relationship platform for Indian small businesses. Customers call a business's number and speak in any Indian language. AI agents take feedback, answer routine enquiries, register complaints and escalate when a person is needed. The vendor hears short voice summaries on a soundbox-style speaker or phone, so they never have to read anything.

Stack:

Go for the control plane and call orchestration.
Python for the ML inference pods.
Kubernetes (GKE or EKS in the Mumbai region, for data residency), with Helm and KEDA autoscaling.
Postgres, Redis, NATS JetStream, S3/GCS for audio, and OpenTelemetry.

Models: Run everything on ONNX Runtime on the server. If a model has no ONNX build, write scripts/export_<model>.py to download it, convert it, quantise it (int8 or fp16), and check that its output matches the PyTorch output on 20 sample clips.

VAD: Silero VAD (already ships as ONNX).
Denoise: DeepFilterNet3, exported to ONNX.
ASR: ai4bharat/indic-conformer-600m-multilingual (ONNX encoder plus CTC decoder, int8). Fallback for English-heavy speech: Whisper large-v3-turbo via optimum-cli export onnx.
Language ID: SpeechBrain VoxLingua107 ECAPA, exported to ONNX.
Transliteration/normalisation: IndicXlit, exported to ONNX.
Intent, sentiment, entities: MuRIL fine-tuned on code-mixed call data, exported with optimum.
Dialogue and summaries: a small instruct LLM (Gemma-3-4B-it or Sarvam-1), int4, using the onnxruntime-genai model builder. Check the licences.
TTS: kenpath/svara-tts-v1 (an ONNX export exists, 19 languages) plus the SNAC decoder ONNX. Fallback: IndicF5 ONNX. Pre-render every fixed prompt in every language and cache it.

Repo:

voicecrm/
  services/
    gateway/        # Go: SIP/WebSocket media ingress (Exotel/Plivo), 8k μ-law → 16k PCM
    orchestrator/   # Go: per-call state machine, turn-taking, barge-in, retries
    crm/            # Go: vendors, customers, tickets, FAQ/catalogue; REST + gRPC
    notifier/       # Go: soundbox (MQTT), WhatsApp voice note, callback queue
  ml/
    vad/ denoise/ lid/ asr/ nlu/ llm/ tts/   # Python gRPC servers on ONNX Runtime
    common/         # audio utils, resampling, metrics
  models/registry.yaml   # name, source, sha256, onnx path, quant, licence
  scripts/          # download_models.sh, export_*.py, quantize.py, parity_test.py
  proto/            # gRPC contracts
  deploy/helm/      # GPU pool: asr/tts/llm; CPU pool: vad/lid/nlu/denoise
  device/soundbox/  # ESP32 firmware: MQTT, playback, single button
  eval/             # WER/CER per language, noisy + 8 kHz sets, latency benchmarks
  docs/flows/       # call scripts and prompts per language

Customer voice flow:

Call connects. Play a cached greeting in the vendor's default language: "Namaste, you've reached Ravi Stores. Tell me what you need, in any language."
Listen. Run the audio through denoise → VAD → language ID (first 3 s) → streaming ASR with partial results. Let the caller interrupt (barge-in).
Classify the request as one of: enquiry (hours, price, stock, delivery), complaint, feedback, service request, or wants a person.
Enquiry: answer only from the vendor's FAQ or catalogue, and never invent prices. If the answer isn't there, say: "I'll check with the owner and call you back."
Complaint or request: collect the details (product, purchase date, issue, and the caller-ID number, confirmed). Read them back: "You bought a mixer last Tuesday and it stopped working. Is that right?"
Close: speak the ticket number digit by digit and send it by SMS. "The owner will hear your message today."
Escalate as priority if the caller sounds angry or asks for a person twice.

Vendor flow:

The soundbox chimes, then plays a summary of 15 seconds or less: "New complaint. Suresh. Mixer not working. Wants a replacement."
Short button press repeats the summary. Long press marks it as heard.
Urgent items play immediately. Everything else is batched and played during quiet hours.
The vendor can reply by voice ("call him tomorrow"), and the reply is turned into a task.
Every item stays available as a WhatsApp voice note and in a simple web list.

Noise, accents, mixed languages and misheard input:

Phone audio arrives at 8 kHz. Evaluate at 8 kHz, and fine-tune on telephony data if WER is too high.
Mixed languages: run language ID on each segment, keep Hinglish/Manglish words as spoken, and normalise with IndicXlit before NLU. Reply in whatever language the caller used last.
Confidence checks: combine ASR and NLU scores. If confidence is low, ask the question once in different words. If it's still low, offer a closed choice: "Is it a complaint or a question? Say it, or press 1 or 2."
Numbers, names and phone numbers: always read them back to the caller. Let the caller key in digits on the keypad (DTMF) as a fallback.
After two failed turns: "Sorry, I couldn't catch that. I've saved your message for the owner." Keep the raw audio and the transcript so nothing is lost.
Silence: after 6 seconds, prompt once more, then end the call politely.
Accents: build an evaluation set for each state and dialect. With consent, log low-confidence clips for retraining.

Non-functional requirements:

First response within 1.2 s (p95), with streaming TTS.
Announce at the start of the call that it is being recorded.
Comply with the DPDP Act.
Keep each vendor's data isolated.
Track the cost of every call.

Deliverables:

docker-compose for local development and Helm charts for the cloud.
Export scripts with parity tests.
Per-language evaluation reports.
An end-to-end demo call in Hindi, Tamil and Malayalam.

Build order: models + eval → orchestrator → gateway → CRM → notifier → device.

A few things to know before you run it:

The ASR model is gated on Hugging Face. You must log in and accept the conditions to access it. There are already ONNX conversions you can use as a reference, such as an int8 copy where the encoder shrinks from 2.4 GB fp32 to a self-contained 0.62 GB file. 
huggingface
huggingface
The TTS model needs a GPU. The Svara ONNX export is Llama-3.2-3B q4f16, about 1.95 GB, and it covers 38 voices across 19 languages, Malayalam included. That size is why the prompt has every fixed phrase pre-rendered and cached. 
ecosyste
The IndicF5 fallback is slow on CPU. Its ONNX version is not realtime on an Apple M1 CPU, so keep it on GPU as well. 
huggingface

Sources:

ai4bharat/indic-conformer-600m-multilingual
indic-conformer-600m-int8-onnx
shreyask/svara-tts-v1-ONNX
developerabu/IndicF5-ONNX
