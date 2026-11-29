import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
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

export default async function Home({ params }: PageProps<"/[lang]">) {
  const { lang } = await params;
  if (!isLocale(lang)) notFound();
  const m = MESSAGES[lang];
  const shops = await listShops();
  const tileUrl = process.env.MAP_TILE_URL || "https://tile.openstreetmap.org/{z}/{x}/{y}.png";
  return (
    <>
      <h1>{m.tagline}</h1>
      <p>{m.intro}</p>
      <ShopMap
        label={m.shops}
        tileUrl={tileUrl}
        pins={shops.map((s) => ({ name: s.name, href: `/${lang}/s/${s.slug}`, lat: s.lat, lng: s.lng }))}
      />
      <h2>{m.shops}</h2>
      <p className="muted">{m.scoreNote}</p>
      <ul className="list">
        {shops.map((s) => (
          <li key={s.slug}>
            <h3><Link href={`/${lang}/s/${s.slug}`}>{s.name}</Link></h3>
            <p className="muted">{s.category} · {s.locality}</p>
            <p>{s.rating === null ? m.newShop : `★ ${s.rating.toFixed(1)}/5 · ${s.votes} ${m.calls}`}</p>
          </li>
        ))}
      </ul>
    </>
  );
}
