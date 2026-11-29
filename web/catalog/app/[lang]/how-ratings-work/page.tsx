import type { Metadata } from "next";
import { notFound } from "next/navigation";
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

export default async function HowRatingsWork({ params }: PageProps<"/[lang]/how-ratings-work">) {
  const { lang } = await params;
  if (!isLocale(lang)) notFound();
  const m = MESSAGES[lang];
  return (
    <article>
      <JsonLd data={faqPage(m.faq)} />
      <h1>{m.howTitle}</h1>
      <p>{m.intro}</p>
      {m.faq.map((f) => (
        <section key={f.q}>
          <h2>{f.q}</h2>
          <p>{f.a}</p>
        </section>
      ))}
    </article>
  );
}
