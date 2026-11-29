import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Alert, Badge, Breadcrumbs, ButtonLink, Card, Icon, IconBadge, Progress, RatingStars, Stat } from "@clientbox/ui/components";
import { JsonLd } from "@/components/JsonLd";
import { isLocale } from "@/lib/i18n";
import { breadcrumbs, localBusiness } from "@/lib/jsonld";
import { MESSAGES } from "@/lib/messages";
import { telHref } from "@/lib/qr";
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
  const tel = telHref(shop);
  return (
    <article className="space-y-8">
      <JsonLd data={localBusiness(shop, `${home}/s/${slug}`)} />
      <JsonLd data={breadcrumbs([{ name: m.shops, url: home }, { name: shop.name, url: `${home}/s/${slug}` }])} />
      <Breadcrumbs items={[{ label: m.shops, href: `/${lang}#shops` }, { label: shop.name }]} />

      <Card tone="aurora" className="grid gap-8 p-6 sm:p-10 lg:grid-cols-[1.4fr_1fr]">
        <div className="space-y-5">
          <IconBadge name="store" size="lg" />
          <h1 className="text-4xl text-gradient-indigo sm:text-5xl">{shop.name}</h1>
          <p className="inline-flex items-center gap-2 text-lg font-semibold text-ink-soft">
            <Icon name="map-pin" />{shop.category} · {shop.locality}, {shop.region}
          </p>
          <p className="max-w-xl text-ink-soft">{shopSummary(shop, lang)}</p>
          {tel && <ButtonLink href={tel} size="lg" icon="phone-wave">{m.call}</ButtonLink>}
        </div>
        <Card className="flex flex-col items-center justify-center gap-3 text-center">
          <p className="text-sm font-bold tracking-wider text-ink-soft uppercase">{m.rating}</p>
          {shop.rating === null ? (
            <>
              <IconBadge name="sparkles" tone="sky" size="lg" />
              <Badge tone="info">{m.newShop}</Badge>
            </>
          ) : (
            <>
              <p className="font-display text-7xl leading-none font-black text-gradient-sunrise">{shop.rating.toFixed(1)}</p>
              <RatingStars value={shop.rating} size="lg" label={`${m.rating}: ${shop.rating.toFixed(1)} / 5`} />
              <p className="inline-flex items-center gap-1.5 font-semibold text-ink-soft"><Icon name="phone" className="size-4" />{shop.votes} {m.calls}</p>
              <Badge tone="brand" icon="sparkles">{m.scoreNote}</Badge>
            </>
          )}
        </Card>
      </Card>

      <section className="grid gap-4 sm:grid-cols-3">
        {shop.resolutionRate !== null && (
          <Card className="space-y-4">
            <div className="flex items-center gap-3"><IconBadge name="check-circle" tone="mint" size="sm" /><p className="font-bold">{m.resolved}</p></div>
            <Progress value={shop.resolutionRate} label={m.resolved} hideLabel />
          </Card>
        )}
        {shop.medianCloseHours !== null && <Stat icon="clock" tone="sky" label={m.closeTime} value={`${shop.medianCloseHours} ${m.hours}`} />}
        <Card className="space-y-3">
          <div className="flex items-center gap-3"><IconBadge name="language" tone="plum" size="sm" /><p className="font-bold">{m.languages}</p></div>
          <div className="flex flex-wrap gap-2">{shop.languages.map((l) => <Badge key={l} tone="info">{l.toUpperCase()}</Badge>)}</div>
        </Card>
      </section>

      <Alert tone="info" title={m.howTitle}>
        <a href={`/${lang}/how-ratings-work`} className="inline-flex items-center gap-1 font-bold">{m.faq[2].q}<Icon name="arrow-right" className="size-4" /></a>
      </Alert>
    </article>
  );
}
