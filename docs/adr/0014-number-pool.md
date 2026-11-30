# ADR 0014: Pool of call numbers lent per QR tap

Status: accepted (product owner) · 2026-11-29, revised the same day · replaces the shared-number-with-shop-code idea in PLAN 7.8a

## Context
Shops get no number of their own. The platform holds a pool (about 1,000 mobile numbers). The browser cannot read the customer's phone number.

## Decision
- **Link:** tapping Call on a shop's QR page links the *least recently used* free number to that shop. The page says "Start your call within 30 seconds"; the link is withdrawn at 35 seconds if no call arrives. Picked with `FOR UPDATE SKIP LOCKED`, so parallel taps never share a number.
- **Call:** the first call on a linked number goes to that shop and holds the line. Any other call on that number, or a call on an unlinked number, hears "Please scan the GloveBox QR code at the shop and call again" and is logged with the time, a caller hash and the reason (`not_linked`, `line_busy`, `unknown_number`).
- **End:** when the linked call ends, the link is withdrawn and the number is free at once. Only the linked call (by its call ID) can end it, so a rejected call cannot free the line.
- **Safety:** a line whose end event is lost frees after 30 minutes; 5 taps per browser in 10 minutes and 30 per shop a minute; retired numbers are never lent; a full pool returns "lines busy".

Code: `Backend/services/crm/internal/numberpool`, gRPC `CallRoutingService` (`Backend/proto/voicecrm/v1/routing.proto`), prompts in `docs/flows/pool_prompts.yaml`.

## Consequences
- No redials: calling the number again after the call ends needs a new scan. (An earlier version of this record kept a 30-minute caller link; removed by the product owner.)
- A stranger who dials a number during its 35-second link counts for that shop. Very rare; one-vote-per-caller and burst checks limit the effect.
- Numbers are held for about 35 s plus the call, so the pool is small: roughly peak calls a minute × 3 minutes × 1.5. 1,000 numbers cover several lakh shops at 5 calls a month.
- **Open legal question:** connecting ordinary mobile SIMs to servers usually needs SIM gateways, which Indian telecom rules generally restrict without a licence. Get telecom legal advice before buying numbers or gateways.
- Not yet wired into the public call page or a telephony gateway. Prompt translations (hi, ta, ml) are not written.
