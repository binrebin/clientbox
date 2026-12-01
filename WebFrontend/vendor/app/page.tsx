import { cookies } from "next/headers";
import { Alert, Badge, Button, Card, EmptyState, Field, IconBadge, Input, SectionHeading, Table } from "@glovebox/ui/components";
import { configured, COOKIE, dashboard, SignedOut, type Dashboard, type Ticket } from "@/lib/owner";

export const dynamic = "force-dynamic";

const ERRORS: Record<string, string> = {
  refused: "That username and password do not match.",
  unavailable: "The service is unavailable. Try again in a minute.",
  failed: "That change was not saved. Try again.",
  logout: "This browser is signed out, but the server could not be told. The session ends within 12 hours.",
};

const KINDS: Record<string, string> = {
  complaint: "Complaint", service_request: "Service request", callback: "Callback", message: "Message",
};
const STATUS = {
  open: { label: "Open", tone: "warning", next: [["in_progress", "Start"], ["closed", "Close"]] },
  in_progress: { label: "In progress", tone: "info", next: [["closed", "Close"]] },
  closed: { label: "Closed", tone: "success", next: [["open", "Reopen"]] },
} as const;

// Shop owners are in India.
const when = (iso: string) =>
  new Date(iso).toLocaleString("en-IN", { timeZone: "Asia/Kolkata", day: "numeric", month: "short", hour: "numeric", minute: "2-digit" });

export default async function Page({ searchParams }: PageProps<"/">) {
  const error = ERRORS[String((await searchParams).error ?? "")];
  const notice = error && <Alert tone="danger">{error}</Alert>;
  if (!configured()) {
    return <Alert tone="warning" title="Not connected">Set OWNER_CRM_URL and OWNER_NOTIFIER_URL to connect this site to your server.</Alert>;
  }
  const token = (await cookies()).get(COOKIE)?.value;
  if (!token) return <>{notice}<SignIn /></>;
  let data: Dashboard;
  try {
    data = await dashboard(token);
  } catch (e) {
    if (e instanceof SignedOut) return <><Alert>Please sign in again.</Alert><SignIn /></>;
    return <Alert tone="danger" title="Unavailable">Your shop could not be loaded. Nothing is shown until it can be. Try again in a minute.</Alert>;
  }
  return <>{notice}<Home data={data} /></>;
}

function SignIn() {
  return (
    <Card tone="glass" className="mx-auto max-w-md space-y-5 p-7">
      <h1 className="text-3xl text-gradient-indigo">Sign in</h1>
      <form method="post" action="/api/login" className="space-y-4">
        <Field label="Username" htmlFor="username">
          <Input id="username" name="username" autoComplete="username" autoCapitalize="none" required maxLength={64} />
        </Field>
        <Field label="Password" htmlFor="password">
          <Input id="password" name="password" type="password" autoComplete="current-password" required maxLength={64} />
        </Field>
        <Button type="submit" block size="lg">Sign in</Button>
      </form>
      <p className="text-sm text-ink-soft">GloveBox gives you the password when your shop is set up.</p>
    </Card>
  );
}

function Home({ data }: { data: Dashboard }) {
  const branch = (id: string) => data.branches.find((b) => b.id === id)?.name ?? "";
  return (
    <>
      <Card tone="aurora" className="flex flex-wrap items-center justify-between gap-6 p-8">
        <h1 className="text-4xl text-gradient-indigo">{data.name}</h1>
        <form method="post" action="/api/logout"><Button type="submit" variant="outline">Sign out</Button></form>
      </Card>

      <section className="space-y-4" id="inbox">
        <SectionHeading title="Feedback inbox" lead="Urgent tickets arrive at once. Everything else arrives in the morning. Callers are never named." />
        {data.items.length === 0 ? <EmptyState icon="inbox" title="Nothing yet" /> : (
          <ul className="space-y-3">
            {data.items.map((it) => (
              <Card as="li" key={it.id} className="flex flex-wrap items-start gap-4 p-5">
                <IconBadge name={it.kind === "ticket" ? "ticket" : "bar-chart"} tone={it.urgent ? "plum" : "indigo"} size="sm" />
                <div className="min-w-0 flex-1 space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    {it.urgent && <Badge tone="danger">Urgent</Badge>}
                    {!it.heard && <Badge tone="info">New</Badge>}
                    <span className="text-xs text-ink-soft">{when(it.at)} · {branch(it.branchId)}</span>
                  </div>
                  <p className="font-semibold">{it.body}</p>
                </div>
                {!it.heard && (
                  <form method="post" action="/api/heard">
                    <input type="hidden" name="id" value={it.id} />
                    <Button type="submit" size="sm" variant="outline">Mark as read</Button>
                  </form>
                )}
              </Card>
            ))}
          </ul>
        )}
      </section>

      <section className="space-y-4" id="tickets">
        <SectionHeading title="Tickets" lead="Follow up by ticket number. Caller details stay hidden." />
        {data.tickets.length === 0 ? <EmptyState icon="ticket" title="No tickets" /> : (
          <Table
            caption="Your tickets"
            head={["Number", "Type", "Product", "Opened", "Status", ""]}
            rows={data.tickets.map((t) => ticketRow(t))}
          />
        )}
      </section>
    </>
  );
}

function ticketRow(t: Ticket) {
  const s = STATUS[t.status as keyof typeof STATUS] ?? STATUS.open;
  return [
    <span key="n" className="font-mono font-bold">{t.number}</span>,
    <span key="k" className="inline-flex flex-wrap items-center gap-2">{KINDS[t.kind] ?? t.kind}{t.urgent && <Badge tone="danger">Urgent</Badge>}</span>,
    t.product || "—",
    when(t.createdAt),
    <Badge key="s" tone={s.tone}>{s.label}</Badge>,
    <div key="a" className="flex gap-2">
      {s.next.map(([status, label]) => (
        <form key={status} method="post" action="/api/ticket">
          <input type="hidden" name="number" value={t.number} />
          <input type="hidden" name="status" value={status} />
          <Button type="submit" size="sm" variant="outline">{label}</Button>
        </form>
      ))}
    </div>,
  ];
}
