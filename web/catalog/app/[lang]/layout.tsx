import type { Metadata, Viewport } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { JsonLd } from "@/components/JsonLd";
import { isLocale, LOCALES } from "@/lib/i18n";
import { website } from "@/lib/jsonld";
import { MESSAGES } from "@/lib/messages";
import { USING_SAMPLE_DATA } from "@/lib/shops";
import { siteUrl } from "@/lib/site";
import "../globals.css";

// SITE_URL and SITE_INDEXABLE are read at request time, so one image serves every environment.
export const dynamic = "force-dynamic";
export const viewport: Viewport = { width: "device-width", initialScale: 1 };

const LOCALE_NAMES = { en: "English", hi: "हिन्दी", ta: "தமிழ்", ml: "മലയാളം" };

export async function generateMetadata(): Promise<Metadata> {
  return { metadataBase: new URL(siteUrl()) };
}

export default async function Layout({ children, params }: LayoutProps<"/[lang]">) {
  const { lang } = await params;
  if (!isLocale(lang)) notFound();
  const m = MESSAGES[lang];
  return (
    <html lang={lang}>
      <body>
        <JsonLd data={website(siteUrl(), m.siteName)} />
        <header>
          <Link href={`/${lang}`}><strong>{m.siteName}</strong></Link>
          <nav aria-label={m.languages}>
            {LOCALES.map((l) => (
              <Link key={l} href={`/${l}`} hrefLang={l} lang={l}>{LOCALE_NAMES[l]}</Link>
            ))}
          </nav>
        </header>
        <main>
          {USING_SAMPLE_DATA && <p className="notice">{m.sampleNotice}</p>}
          {children}
        </main>
        <footer>
          <Link href={`/${lang}/how-ratings-work`}>{m.howTitle}</Link>
        </footer>
      </body>
    </html>
  );
}
