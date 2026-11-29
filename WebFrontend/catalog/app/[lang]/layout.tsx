import type { Metadata, Viewport } from "next";
import { notFound } from "next/navigation";
import { Alert, AuroraBackdrop, Icon, Logo, Pill } from "@clientbox/ui/components";
import { JsonLd } from "@/components/JsonLd";
import { isLocale, LOCALES } from "@/lib/i18n";
import { website } from "@/lib/jsonld";
import { MESSAGES } from "@/lib/messages";
import { USING_SAMPLE_DATA } from "@/lib/shops";
import { siteUrl } from "@/lib/site";
import "../globals.css";

// SITE_URL and SITE_INDEXABLE are read at request time, so one image serves every environment.
export const dynamic = "force-dynamic";
export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#f4faf3" },
    { media: "(prefers-color-scheme: dark)", color: "#0d0b26" },
  ],
};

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
      <body className="flex min-h-dvh flex-col">
        <JsonLd data={website(siteUrl(), m.siteName)} />
        <AuroraBackdrop />
        <header className="sticky top-0 z-30 border-b border-white/50 glass dark:border-white/10">
          <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3 sm:px-6">
            <a href={`/${lang}`} className="no-underline" aria-label={m.siteName}>
              <Logo name={m.siteName} tagline={m.tagline} />
            </a>
            <nav aria-label={m.languages} className="flex items-center gap-1 rounded-pill border border-line bg-surface/70 p-1">
              <Icon name="globe" className="mx-1.5 size-4.5 text-ink-soft" />
              {LOCALES.map((l) => (
                <Pill key={l} href={`/${l}`} hrefLang={l} lang={l} active={l === lang}>{LOCALE_NAMES[l]}</Pill>
              ))}
            </nav>
          </div>
        </header>
        <main className="mx-auto w-full max-w-6xl flex-1 space-y-10 px-4 py-8 sm:px-6 sm:py-12">
          {USING_SAMPLE_DATA && <Alert tone="warning">{m.sampleNotice}</Alert>}
          {children}
        </main>
        <footer className="border-t border-line bg-surface/60">
          <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-4 py-8 text-sm sm:px-6">
            <Logo name={m.siteName} />
            <nav className="flex flex-wrap gap-5 font-semibold">
              <a href={`/${lang}#shops`} className="inline-flex items-center gap-1.5 text-ink-soft no-underline hover:text-ink">
                <Icon name="store" className="size-4" />{m.shops}
              </a>
              <a href={`/${lang}/how-ratings-work`} className="inline-flex items-center gap-1.5 text-ink-soft no-underline hover:text-ink">
                <Icon name="shield" className="size-4" />{m.howTitle}
              </a>
            </nav>
          </div>
        </footer>
      </body>
    </html>
  );
}
