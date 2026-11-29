import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Accordion, Card, Eyebrow, type IconName, Steps } from "@clientbox/ui/components";
import { JsonLd } from "@/components/JsonLd";
import { isLocale } from "@/lib/i18n";
import { faqPage } from "@/lib/jsonld";
import { MESSAGES } from "@/lib/messages";
import { pageMetadata } from "@/lib/site";

export async function generateMetadata({ params }: PageProps<"/[lang]/how-ratings-work">): Promise<Metadata> {
  const { lang } = await params;
  if (!isLocale(lang)) return {};
  const m = MESSAGES[lang];
  return pageMetadata(lang, "/how-ratings-work", `${m.howTitle} — ${m.siteName}`, m.intro);
}

const ICONS: IconName[] = ["phone-wave", "users", "sparkles", "badge-check", "lock", "eye-off"];

export default async function HowRatingsWork({ params }: PageProps<"/[lang]/how-ratings-work">) {
  const { lang } = await params;
  if (!isLocale(lang)) notFound();
  const m = MESSAGES[lang];
  return (
    <article className="space-y-10">
      <JsonLd data={faqPage(m.faq)} />
      <Card tone="aurora" className="space-y-5 p-8 sm:p-12">
        <Eyebrow icon="shield">{m.scoreNote}</Eyebrow>
        <h1 className="text-4xl text-gradient-indigo sm:text-5xl">{m.howTitle}</h1>
        <p className="max-w-2xl text-lg text-ink-soft">{m.intro}</p>
      </Card>
      {/* Short visual summary; the full answers follow and match the FAQ markup. */}
      <Steps items={m.faq.slice(0, 4).map((f, i) => ({ title: f.q, body: f.a.split(". ")[0] + ".", icon: ICONS[i] }))} />
      <Accordion items={m.faq.map((f, i) => ({ q: f.q, a: f.a, icon: ICONS[i] }))} />
    </article>
  );
}
