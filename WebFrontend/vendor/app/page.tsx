import { Alert, Avatar, Badge, ButtonLink, Card, Icon, IconBadge, Progress, RatingStars, SectionHeading, Stat, Table } from "@clientbox/ui/components";

// Preview only: every name and number on this page is made up. The owner app is planned for milestone M6.
const SUMMARIES = [
  { when: "10:42", kind: "Not liked", tone: "danger" as const, text: "Repair was late. Suggested: SMS when ready." },
  { when: "09:15", kind: "Liked", tone: "success" as const, text: "Friendly staff, quick mixer service." },
  { when: "Yesterday", kind: "Suggested", tone: "info" as const, text: "Open on Sunday evenings." },
];
const TICKETS = [
  ["4071", "Complaint", "Mixer not working", "Open", "warning"],
  ["5281", "Service request", "Fan regulator", "In progress", "info"],
  ["6309", "Callback", "Price of 750 W mixer", "Closed", "success"],
] as const;

export default function Dashboard() {
  return (
    <>
      <Alert tone="warning" title="Preview with sample data">
        This screen is not connected to any shop yet. Names, numbers and feedback are made up to show the design.
      </Alert>

      <Card tone="aurora" className="flex flex-wrap items-center justify-between gap-6 p-8">
        <div className="space-y-2">
          <p className="text-sm font-bold tracking-wider text-ink-soft uppercase">Good morning</p>
          <h1 className="text-4xl text-gradient-indigo">Sample Appliance Care</h1>
          <p className="inline-flex items-center gap-1.5 text-ink-soft"><Icon name="map-pin" className="size-4.5" />Kochi · Appliance repair</p>
        </div>
        <div className="flex flex-wrap gap-3">
          <ButtonLink href="#feedback" icon="play">Play today&apos;s summary</ButtonLink>
          <ButtonLink href="#tickets" variant="outline" icon="ticket">Open tickets</ButtonLink>
        </div>
      </Card>

      <section className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4" aria-label="Today">
        <Stat icon="phone-wave" label="Calls today" value="12" hint="3 needed you" />
        <Stat icon="star" tone="sunrise" label="Public rating" value="4.3" hint="27 callers with opinions" />
        <Stat icon="ticket" tone="plum" label="Open tickets" value="2" hint="Oldest: 18 hours" />
        <Stat icon="check-circle" tone="mint" label="Resolved in 48 h" value="82%" hint="Last 30 days" />
      </section>

      <section className="grid gap-6 lg:grid-cols-[1.5fr_1fr]">
        <div className="space-y-4" id="feedback">
          <SectionHeading title="What customers said" lead="Anonymous: callers are never named." />
          <ul className="space-y-3">
            {SUMMARIES.map((s) => (
              <Card as="li" key={s.text} className="flex items-start gap-4 p-5">
                <IconBadge name={s.tone === "danger" ? "thumbs-down" : s.tone === "success" ? "thumbs-up" : "lightbulb"} tone={s.tone === "danger" ? "plum" : s.tone === "success" ? "mint" : "sky"} size="sm" />
                <div className="min-w-0 flex-1 space-y-1">
                  <div className="flex flex-wrap items-center gap-2"><Badge tone={s.tone}>{s.kind}</Badge><span className="text-xs text-ink-soft">{s.when}</span></div>
                  <p className="font-semibold">{s.text}</p>
                </div>
                <button type="button" aria-label="Play summary" className="grid size-10 shrink-0 cursor-pointer place-items-center rounded-full bg-ember text-white shadow-glow">
                  <Icon name="play" className="size-5" />
                </button>
              </Card>
            ))}
          </ul>
        </div>
        <Card className="space-y-5">
          <div className="flex items-center gap-3"><IconBadge name="bar-chart" tone="indigo" size="sm" /><h2 className="text-xl">This month</h2></div>
          <div className="flex items-center gap-3"><span className="font-display text-5xl font-black text-gradient-sunrise">4.3</span><RatingStars value={4.3} label="Rating 4.3 out of 5" /></div>
          <Progress value={0.82} label="Complaints resolved" />
          <Progress value={0.64} label="Calls answered without you" />
          <Progress value={0.4} label="Owner replies sent" />
          <div className="flex -space-x-2 pt-2" aria-hidden>
            {["Anu", "Ravi K", "Meera S", "Joseph"].map((n, i) => <Avatar key={n} name={n} tone={i % 2 ? "sunrise" : "indigo"} />)}
          </div>
          <p className="text-xs text-ink-soft">Staff who can hear summaries</p>
        </Card>
      </section>

      <section className="space-y-4" id="tickets">
        <SectionHeading title="Tickets" lead="Follow up by ticket number. Caller details stay hidden." />
        <Table
          caption="Sample tickets"
          head={["Number", "Type", "About", "Status", ""]}
          rows={TICKETS.map(([n, t, a, s, tone]) => [
            <span key="n" className="font-mono font-bold">{n}</span>, t, a, <Badge key="s" tone={tone}>{s}</Badge>,
            <span key="a" className="inline-flex items-center gap-1 font-bold text-link"><Icon name="phone" className="size-4" />Call back</span>,
          ])}
        />
      </section>
    </>
  );
}
