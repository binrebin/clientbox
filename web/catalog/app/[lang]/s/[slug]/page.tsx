import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { JsonLd } from "@/components/JsonLd";
import { isLocale } from "@/lib/i18n";
import { breadcrumbs, localBusiness } from "@/lib/jsonld";
import { MESSAGES } from "@/lib/messages";
import { getShop } from "@/lib/shops";
import { pageMetadata, siteUrl } from "@/lib/site";
import { shopSummary } from "@/lib/summary";

export async function generateMetadata({ params }: PageProps<"/[lang]/s/[slug]">): Promise<Metadata> {
  const { lang, slug } = await params;
  const shop = await getShop(slug);
  if (!isLocale(lang) || !shop) return {};
  const meta = pageMetadata(lang, `/s/${slug}`, `${shop.name}, ${shop.locality} — ${MESSAGES[lang].rating}`, shopSummary(shop, lang));
  meta.alternates!.types = { "text/markdown": `${siteUrl()}/${lang}/s/${slug}.md` };
  return meta;
}

export default async function ShopPage({ params }: PageProps<"/[lang]/s/[slug]">) {
  const { lang, slug } = await params;
  const shop = await getShop(slug);
  if (!isLocale(lang) || !shop) notFound();
  const m = MESSAGES[lang];
  const home = `${siteUrl()}/${lang}`;
  return (
    <article>
      <JsonLd data={localBusiness(shop, `${home}/s/${slug}`)} />
      <JsonLd data={breadcrumbs([{ name: m.shops, url: home }, { name: shop.name, url: `${home}/s/${slug}` }])} />
      <h1>{shop.name}</h1>
      <p>{shopSummary(shop, lang)}</p>
      <dl>
        <dt>{m.rating}</dt>
        <dd>{shop.rating === null ? m.newShop : `★ ${shop.rating.toFixed(1)}/5 · ${shop.votes} ${m.calls}`}</dd>
        {shop.rating !== null && <dd className="muted">{m.scoreNote}</dd>}
        {shop.resolutionRate !== null && (<><dt>{m.resolved}</dt><dd>{Math.round(shop.resolutionRate * 100)}%</dd></>)}
        {shop.medianCloseHours !== null && (<><dt>{m.closeTime}</dt><dd>{shop.medianCloseHours} {m.hours}</dd></>)}
        <dt>{m.languages}</dt>
        <dd>{shop.languages.join(", ")}</dd>
      </dl>
      {shop.phone && <p><a href={`tel:${shop.phone}`}>{m.call}</a></p>}
    </article>
  );
}
