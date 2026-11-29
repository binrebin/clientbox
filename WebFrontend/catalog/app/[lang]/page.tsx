import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { ButtonLink, Card, Eyebrow, IconBadge, type IconName, SectionHeading } from "@clientbox/ui/components";
import { HeroArt } from "@/components/HeroArt";
import { ShopCard } from "@/components/ShopCard";
import { ShopMap } from "@/components/ShopMap";
import { isLocale } from "@/lib/i18n";
import { MESSAGES } from "@/lib/messages";
import { listShops } from "@/lib/shops";
import { pageMetadata } from "@/lib/site";

export async function generateMetadata({ params }: PageProps<"/[lang]">): Promise<Metadata> {
  const { lang } = await params;
  if (!isLocale(lang)) return {};
  const m = MESSAGES[lang];
  return pageMetadata(lang, "", `${m.siteName} — ${m.tagline}`, m.intro);
}

const FEATURE_ICONS: IconName[] = ["phone-wave", "users", "sparkles"];

export default async function Home({ params }: PageProps<"/[lang]">) {
  const { lang } = await params;
  if (!isLocale(lang)) notFound();
  const m = MESSAGES[lang];
  const shops = await listShops();
  const tileUrl = process.env.MAP_TILE_URL || "https://tile.openstreetmap.org/{z}/{x}/{y}.png";
  return (
    <>
      <section className="grid items-center gap-10 lg:grid-cols-[1.15fr_1fr]">
        <div className="animate-rise space-y-6">
          <Eyebrow icon="badge-check">{m.scoreNote}</Eyebrow>
          <h1 className="text-4xl leading-[1.05] text-gradient-indigo sm:text-6xl">{m.tagline}</h1>
          <p className="max-w-xl text-lg text-ink-soft sm:text-xl">{m.intro}</p>
          <div className="flex flex-wrap gap-3">
            <ButtonLink href="#shops" size="lg" icon="store" iconRight="arrow-right">{m.shops}</ButtonLink>
            <ButtonLink href={`/${lang}/how-ratings-work`} size="lg" variant="outline" icon="shield">{m.howTitle}</ButtonLink>
          </div>
        </div>
        <HeroArt />
      </section>

      <section aria-label={m.howTitle} className="grid gap-4 md:grid-cols-3">
        {m.faq.slice(0, 3).map((f, i) => (
          <Card key={f.q} tone="glass" className="space-y-3">
            <IconBadge name={FEATURE_ICONS[i]} tone={i === 1 ? "plum" : i === 2 ? "sunrise" : "indigo"} />
            <h2 className="text-lg">{f.q}</h2>
            <p className="text-sm text-ink-soft">{f.a}</p>
          </Card>
        ))}
      </section>

      <section className="space-y-6" aria-labelledby="shops">
        <SectionHeading id="shops" eyebrow={m.rating} icon="map" title={m.shops} lead={m.scoreNote} />
        <ShopMap
          label={m.shops}
          tileUrl={tileUrl}
          pins={shops.map((s) => ({ name: s.name, href: `/${lang}/s/${s.slug}`, lat: s.lat, lng: s.lng }))}
        />
        <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          {shops.map((s) => <ShopCard key={s.slug} shop={s} lang={lang} />)}
        </ul>
      </section>
    </>
  );
}
