import type { Metadata } from "next";
import {
  Accordion, Alert, Avatar, Badge, Breadcrumbs, Button, ButtonLink, Card, Checkbox, EmptyState, Eyebrow, Field,
  Icon, IconBadge, Input, Logo, LogoMark, Pill, Progress, RatingStars, SectionHeading, Select, Stat, Steps, Switch, Table,
} from "@glovebox/ui/components";
import { ICON_NAMES } from "@glovebox/ui/icons";

export const metadata: Metadata = { title: "Design system · GloveBox" };

const SWATCHES = [
  { group: "Aurora (backgrounds)", colors: [["lemon-300", "#F3F191"], ["lime-300", "#ADD79B"], ["mint-400", "#6EC6AF"], ["mist", "#F4FAF3"], ["sky-300", "#B8E4F6"]] },
  { group: "Sunrise (brand, accents)", colors: [["sun-400", "#F7BB43"], ["sun-500", "#E0A465"], ["clay-400", "#C58881"], ["plum-500", "#A0619C"], ["plum-600", "#9556A2"]] },
  { group: "Indigo (text, headings)", colors: [["indigo-950", "#13103A"], ["indigo-900", "#221C59"], ["indigo-700", "#29348F"], ["indigo-600", "#3550A2"], ["indigo-500", "#3C60AD"]] },
  { group: "Ember (actions, AA with white)", colors: [["ember-600", "#A8571F"], ["ember-700", "#A24A6E"], ["plum-700", "#7A3F88"], ["mint-700", "#1F6B5A"], ["danger-600", "#B4232F"]] },
];
const GRADIENTS = [
  ["bg-aurora", "Page and hero backgrounds"],
  ["bg-sunrise", "Logo, highlights, progress, rings (no text on it)"],
  ["bg-ember", "Primary buttons: white text passes AA"],
  ["bg-indigo-deep", "Badges, table heads, dark panels"],
];

function Section({ title, children, icon }: { title: string; children: React.ReactNode; icon: Parameters<typeof Icon>[0]["name"] }) {
  return (
    <section className="space-y-5">
      <h2 className="flex items-center gap-3 text-2xl"><IconBadge name={icon} size="sm" />{title}</h2>
      {children}
    </section>
  );
}

export default function Design() {
  return (
    <>
      <Card tone="aurora" className="space-y-4 p-8 sm:p-12">
        <Eyebrow icon="palette">Design system</Eyebrow>
        <h1 className="text-4xl text-gradient-indigo sm:text-6xl">GloveBox theme</h1>
        <p className="max-w-2xl text-lg text-ink-soft">
          Colours and gradients come from the Udeo poster: a pastel aurora behind deep indigo type, with a gold-to-plum
          gradient for the brand and calls to action. Built with Tailwind CSS v4; tokens live in <code className="font-bold">WebFrontend/ui/theme.css</code>.
        </p>
        <div className="flex flex-wrap items-center gap-6 pt-2">
          <Logo tagline="Shop ratings from real calls" />
          <LogoMark className="size-16" />
        </div>
      </Card>

      <Section title="Colour" icon="palette">
        <div className="grid gap-5 md:grid-cols-2">
          {SWATCHES.map((s) => (
            <Card key={s.group} className="space-y-3">
              <p className="font-bold">{s.group}</p>
              <div className="grid grid-cols-5 gap-2">
                {s.colors.map(([name, hex]) => (
                  <div key={name} className="space-y-1.5">
                    <div className="h-16 rounded-xl border border-black/5 shadow-soft" style={{ background: hex }} />
                    <p className="text-[0.7rem] leading-tight font-bold">{name}</p>
                    <p className="font-mono text-[0.65rem] text-ink-soft">{hex}</p>
                  </div>
                ))}
              </div>
            </Card>
          ))}
        </div>
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {GRADIENTS.map(([cls, use]) => (
            <Card key={cls} className="space-y-3 p-4">
              <div className={`h-24 rounded-2xl ${cls}`} />
              <p className="font-mono text-sm font-bold">{cls}</p>
              <p className="text-xs text-ink-soft">{use}</p>
            </Card>
          ))}
        </div>
      </Section>

      <Section title="Typography" icon="language">
        <Card className="space-y-4">
          <p className="font-display text-6xl font-black text-gradient-indigo">Display 60</p>
          <h1 className="text-4xl">Heading 1 · 36</h1>
          <h2 className="text-2xl">Heading 2 · 24</h2>
          <h3 className="text-lg">Heading 3 · 18</h3>
          <p className="max-w-2xl">Body 16. Customers call and speak naturally; their words become a rating, and the owner hears what they liked.</p>
          <p className="text-sm text-ink-soft">Muted 14 for hints and captions.</p>
          <p className="text-lg font-bold">മലയാളം · தமிழ் · हिन्दी · English</p>
          <p className="font-display text-3xl font-black text-gradient-sunrise">Sunrise text for big numbers</p>
        </Card>
      </Section>

      <Section title="Buttons" icon="sparkles">
        <Card className="space-y-5">
          <div className="flex flex-wrap items-center gap-3">
            <Button icon="phone-wave">Primary</Button>
            <Button variant="secondary" icon="store">Secondary</Button>
            <Button variant="outline" icon="shield">Outline</Button>
            <Button variant="ghost" icon="settings">Ghost</Button>
            <Button variant="danger" icon="x">Danger</Button>
            <Button disabled>Disabled</Button>
          </div>
          <div className="flex flex-wrap items-center gap-3">
            <Button size="sm">Small</Button><Button>Medium</Button><Button size="lg" iconRight="arrow-right">Large</Button>
            <ButtonLink href="#" size="xl" icon="phone">Call this shop</ButtonLink>
          </div>
        </Card>
      </Section>

      <Section title="Forms" icon="message">
        <Card className="grid gap-5 md:grid-cols-2">
          <Field label="Shop name" htmlFor="f-name" hint="As customers know it."><Input id="f-name" placeholder="Sample Stores" icon="store" /></Field>
          <Field label="Search" htmlFor="f-search"><Input id="f-search" type="search" placeholder="Find a shop" icon="search" /></Field>
          <Field label="Main language" htmlFor="f-lang">
            <Select id="f-lang" defaultValue="ml"><option value="ml">Malayalam</option><option value="ta">Tamil</option><option value="hi">Hindi</option><option value="en">English</option></Select>
          </Field>
          <Field label="Phone" htmlFor="f-phone"><Input id="f-phone" type="tel" placeholder="+91" icon="phone" /></Field>
          <div className="flex flex-wrap gap-6"><Switch label="Play urgent items at once" defaultChecked /><Switch label="Quiet hours" /></div>
          <div className="flex flex-wrap gap-6"><Checkbox label="Daily digest" defaultChecked /><Checkbox label="WhatsApp copy" /></div>
        </Card>
      </Section>

      <Section title="Feedback and status" icon="bell">
        <div className="flex flex-wrap gap-2">
          <Badge>Neutral</Badge><Badge tone="success" icon="check">Resolved</Badge><Badge tone="warning">Open</Badge>
          <Badge tone="danger">Urgent</Badge><Badge tone="info" icon="sparkles">New</Badge><Badge tone="brand" icon="star">Verified</Badge>
        </div>
        <div className="grid gap-3 md:grid-cols-2">
          <Alert tone="info" title="Information">Ratings appear after 5 callers share an opinion.</Alert>
          <Alert tone="success" title="Saved">Your FAQ answer is live.</Alert>
          <Alert tone="warning" title="Sample data">These shops are not real.</Alert>
          <Alert tone="danger" title="Could not connect">Try again in a minute.</Alert>
        </div>
      </Section>

      <Section title="Data display" icon="bar-chart">
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <Stat icon="phone-wave" label="Calls" value="128" hint="This week" />
          <Stat icon="star" tone="sunrise" label="Rating" value="4.3" />
          <Stat icon="ticket" tone="plum" label="Open" value="2" />
          <Stat icon="check-circle" tone="mint" label="Resolved" value="82%" />
        </div>
        <div className="grid gap-4 md:grid-cols-2">
          <Card className="space-y-4">
            <div className="flex items-center gap-3"><RatingStars value={4.3} label="4.3 out of 5" size="lg" /><span className="font-display text-2xl font-black">4.3</span></div>
            <RatingStars value={2.5} label="2.5 out of 5" />
            <Progress value={0.82} label="Complaints resolved" />
            <Progress value={0.35} label="Calls with an opinion" />
          </Card>
          <Card className="space-y-4">
            <div className="flex -space-x-2">{["Anu", "Ravi", "Meera", "Joseph", "Sara"].map((n, i) => <Avatar key={n} name={n} tone={i % 2 ? "sunrise" : "indigo"} />)}</div>
            <div className="flex flex-wrap gap-2">{(["indigo", "sunrise", "mint", "sky", "plum"] as const).map((t) => <IconBadge key={t} name="store" tone={t} />)}</div>
            <Breadcrumbs items={[{ label: "Shops", href: "#" }, { label: "Kochi", href: "#" }, { label: "Sample Stores" }]} />
            <div className="flex gap-1 rounded-pill border border-line p-1"><Pill href="#" active>English</Pill><Pill href="#">മലയാളം</Pill><Pill href="#">தமிழ்</Pill></div>
          </Card>
        </div>
        <Table head={["Ticket", "Type", "Status"]} rows={[["4071", "Complaint", <Badge key="a" tone="warning">Open</Badge>], ["5281", "Service", <Badge key="b" tone="success">Closed</Badge>]]} caption="Example table" />
      </Section>

      <Section title="Layout pieces" icon="layers">
        <SectionHeading eyebrow="Eyebrow" icon="sparkles" title="Section heading" lead="A short lead paragraph under the heading." />
        <Steps items={[
          { title: "Scan", body: "QR on the counter box.", icon: "qr" },
          { title: "Speak", body: "Any language.", icon: "mic" },
          { title: "Rate", body: "AI reads the words.", icon: "sparkles" },
          { title: "Hear", body: "Owner gets a summary.", icon: "speaker" },
        ]} />
        <div className="grid gap-4 md:grid-cols-3">
          <Card>Plain card</Card><Card tone="glass">Glass card</Card><Card tone="indigo">Indigo card</Card>
        </div>
        <Accordion items={[{ q: "Accordion question", a: "Answer text, built on native details so it works without JavaScript.", icon: "info" }, { q: "Second item", a: "More text.", icon: "shield" }]} />
        <EmptyState icon="inbox" title="No feedback yet">Summaries appear here after customers call.</EmptyState>
      </Section>

      <Section title={`Icons (${ICON_NAMES.length})`} icon="sparkles">
        <ul className="grid grid-cols-2 gap-3 sm:grid-cols-4 lg:grid-cols-6">
          {ICON_NAMES.map((n) => (
            <li key={n} className="flex flex-col items-center gap-2 rounded-2xl border border-line bg-surface p-3 text-center shadow-soft">
              <Icon name={n} className="size-7 text-indigo-700 dark:text-sky-200" />
              <span className="font-mono text-xs font-semibold text-ink-soft">{n}</span>
            </li>
          ))}
        </ul>
      </Section>
    </>
  );
}
