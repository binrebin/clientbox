# GloveBox: "Out to Explore"
Under-3-minute script · draft 2 · for approval · planned length 2:54

Same look, cast and format as [SCRIPT.md](SCRIPT.md). Thoma narrates. The tag "How GloveBox is designed to work ·
in development" stays on screen.

## 1 · 0:00–0:18 · Out to explore
**Picture:** A street draws itself. Arjun, Neha, Rahim and Anu come forward. Thought bubbles pop up: tea, tailor, mixer repair.

**NARRATOR:** People step out to explore. A new street. A new town. They want the best tea. The best tailor. Someone who can fix their mixer today.

**NEHA:** Where's the best tea around here?

## 2 · 0:18–0:34 · Which review can you trust?
**Picture:** Star cards crowd around Neha. Calendar pages fly past. The cards yellow, but their stars stay the same.

**NARRATOR:** There are stars everywhere. But how old are they? The tea may have changed. So may the cook. Where is the review you can trust, one that lets old opinions fade with time?

## 3 · 0:34–0:44 · GloveBox
**Picture:** The old cards clear. One lilac voice wave becomes the GloveBox name.

**NARRATOR:** Meet GloveBox. Shop ratings designed to start with a real phone call. No typed reviews. No star buttons.

## 4 · 0:44–1:02 · Ways to speak
**Picture:** Counter box with QR (concept). Web page in four languages, phone dialler, Android and Apple apps, a number lent from the pool, a voice message waiting at "verify sender".

**NARRATOR:** Scan the shop's QR code. Call from its web page, or the Android or Apple app. A shared number is planned to connect you. The app can also record a voice message, which won't count until the sender is verified.

## 5 · 1:02–1:40 · Just say it
**Picture:** The agent as a voice orb. Neha, then Ravi, then Lakshmi, Rahim, Priya and Harpreet. A ticket flies to Ravi's phone.

**AGENT:** Hello, this is Meena Appliance Care. This call is recorded. Tell me what you need.
**NEHA:** What's the price of the mixer?
**AGENT:** The mixer is two thousand five hundred rupees.
**NARRATOR:** Answers come only from the shop's own information.
**RAVI:** The mixer I bought has stopped working.
**NARRATOR:** Ravi gets a ticket number, also sent by SMS.
**LAKSHMI:** உங்கள் சேவை ரொம்ப நல்லா இருக்கு. *(Your service is very good.)*
**RAHIM:** आपकी सेवा बहुत अच्छी है। *(Your service is very good.)*
**PRIYA:** നിങ്ങളുടെ സേവനം വളരെ നല്ലതാണ്. *(Your service is very good.)*
**NARRATOR:** Speak your own language. Ask for a person if you need one.

**On screen:** full recording notice · "I'll check with the owner and call you back" · Asks twice → priority ticket

## 6 · 1:40–2:12 · Fresh and fair
**Picture:** Voices drop onto a timeline. One caller's older dot fades under their newer one. Then a dashed "planned" layer fades everyone's older dots, and a second line, the recent score, appears. Five callers unlock the rating.

**NARRATOR:** AI rates only what callers liked or disliked. One number gets one vote per shop. Call again, and your newer view counts more. Next in the plan is a recent score, where everyone's older calls fade. A shop that improves could show it. And old praise wouldn't tell the whole story. A rating appears only after five different callers share an opinion. Staff, silent and very short calls don't count.

**On screen:** Newer view counts more: built in development · Recent score: planned · Plain questions don't vote · Sudden bursts count for less · AI accuracy not yet tested

## 7 · 2:12–2:32 · The shop hears it
**Picture:** Meena, a WhatsApp summary, a soundbox (concept), the owner app (preview), a masked callback.

**NARRATOR:** For Meena, the owner, a WhatsApp summary is planned: likes, dislikes and suggestions, without caller names, plus a weekly digest. A soundbox and an owner app are planned too. To follow up, she uses the ticket number.

**On screen:** A small shop may still recognise someone · Both numbers hidden on a planned callback

## 8 · 2:32–2:44 · Back to exploring
**Picture:** Back on the street. Website and map, then nearby shops in the app. Neha walks the map pin to a tea stall (the pin moves; Neha slides).

**NARRATOR:** So when you go exploring, find shops on the website and map, or nearby in the app. And paying never changes a score.

## 9 · 2:44–2:54 · All together
**Picture:** All 12, with every channel linked above them. Status card: "In development. GloveBox cannot answer calls yet."

**NARRATOR:** Good work deserves to be heard. GloveBox. Let your work be your marketing.

## Notes
- **Time-decay.** Built today: one caller's newer calls weigh more than that caller's older ones (90-day half-life,
  `scoring.go`). Not built: older opinions fading across all callers as time passes (ADR 0009). Scene 6 says so.
- **Opening claim.** Scene 2 asks a question instead of stating that no reliable time-decayed review platform exists.
  Nobody has checked that claim, and GloveBox does not yet have the cross-caller version.
- Non-English lines still need a native speaker's check. The recording notice needs legal review, and the number pool
  has an open legal question.
