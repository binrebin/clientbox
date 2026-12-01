"use client";

import { useEffect, useState } from "react";
import { Alert, Button, ButtonLink } from "@glovebox/ui/components";

type Props = { slug: string; labels: { call: string; dialWithin: string; busy: string } };
type State = { kind: "idle" | "waiting" | "busy" } | { kind: "ready"; number: string; seconds: number };

/** Asks for a pool number only when the customer taps, then offers to dial it. */
export function ReserveCall({ slug, labels }: Props) {
  const [state, setState] = useState<State>({ kind: "idle" });

  // The link is withdrawn soon after the dial time, so take the number down then.
  useEffect(() => {
    if (state.kind !== "ready") return;
    const timer = setTimeout(() => setState({ kind: "idle" }), state.seconds * 1000);
    return () => clearTimeout(timer);
  }, [state]);

  async function reserve() {
    setState({ kind: "waiting" });
    try {
      const res = await fetch(`/api/reserve/${slug}`, {
        method: "POST", headers: { "Content-Type": "application/json" }, body: "{}",
      });
      const body = (await res.json()) as { number?: string; dialWithinSeconds?: number };
      if (res.ok && /^\+[1-9]\d{7,14}$/.test(body.number ?? "")) {
        return setState({ kind: "ready", number: body.number!, seconds: body.dialWithinSeconds || 30 });
      }
    } catch {
      // Falls through to the same message as a full pool.
    }
    setState({ kind: "busy" });
  }

  if (state.kind === "ready") {
    return (
      <div className="space-y-3">
        <ButtonLink href={`tel:${state.number}`} size="xl" block icon="phone-wave">{labels.call}</ButtonLink>
        <p className="font-mono text-lg font-bold tracking-wider">{state.number}</p>
        <p role="status" className="font-semibold">{labels.dialWithin}</p>
      </div>
    );
  }
  return (
    <div className="space-y-3">
      <Button onClick={reserve} disabled={state.kind === "waiting"} size="xl" block icon="phone-wave">{labels.call}</Button>
      {state.kind === "busy" && <Alert tone="warning">{labels.busy}</Alert>}
    </div>
  );
}
