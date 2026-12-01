import type { Metadata } from "next";
import { headers } from "next/headers";
import { notFound } from "next/navigation";
import { Alert, ButtonLink, Card, Icon, LogoMark } from "@glovebox/ui/components";
import { AppButtons } from "@/components/AppButtons";
import { ReserveCall } from "@/components/ReserveCall";
import { deviceKind } from "@/lib/applinks";
import { isLocale } from "@/lib/i18n";
import { MESSAGES } from "@/lib/messages";
import { poolEnabled } from "@/lib/pool";
import { telHref } from "@/lib/qr";
import { getShop } from "@/lib/shops";
import { siteUrl } from "@/lib/site";
import { testCallNumber } from "@/lib/testmode";

export async function generateMetadata({ params }: PageProps<"/[lang]/s/[slug]/call">): Promise<Metadata> {
  const { lang, slug } = await params;
  const shop = await getShop(slug);
  if (!isLocale(lang) || !shop) return {};
  // A scan landing page, not content: the shop page is the one to index.
  return { title: `${MESSAGES[lang].call} — ${shop.name}`, robots: { index: false, follow: true } };
}

export default async function CallPage({ params }: PageProps<"/[lang]/s/[slug]/call">) {
  const { lang, slug } = await params;
  const shop = await getShop(slug);
  if (!isLocale(lang) || !shop) notFound();
  const m = MESSAGES[lang];
  const device = deviceKind((await headers()).get("user-agent"));
  // In test mode a configured tester number replaces the shop's number, and the page says so.
  const testNumber = testCallNumber();
  const number = testNumber ?? shop.phone;
  const href = testNumber ? `tel:${testNumber}` : telHref(shop);
  return (
    <article className="mx-auto max-w-lg">
      <Card tone="glass" className="space-y-6 p-7 text-center sm:p-10">
        <div className="mx-auto grid size-28 place-items-center rounded-full bg-indigo-deep shadow-lift ring-8 ring-white/70 dark:ring-white/10">
          <LogoMark className="size-16" />
        </div>
        <div className="space-y-2">
          <h1 className="text-3xl text-gradient-indigo sm:text-4xl">{shop.name}</h1>
          <p className="inline-flex items-center gap-1.5 font-semibold text-ink-soft"><Icon name="map-pin" className="size-4.5" />{shop.category} · {shop.locality}</p>
        </div>
        {testNumber && <Alert tone="warning" title="TEST MODE">This calls the tester&apos;s number, not the shop.</Alert>}
        {/* A shop with no number gets no app buttons or dialer notice: there is nothing to call. */}
        {href ? (
          <>
            <div className="space-y-3">
              <ButtonLink href={href} size="xl" block icon="phone-wave">{m.call}</ButtonLink>
              <p className="font-mono text-lg font-bold tracking-wider">{number}</p>
            </div>
            <AppButtons code={shop.qrCode} device={device} fallbackUrl={`${siteUrl()}/${lang}/s/${slug}/call`} m={m} />
            <div className="flex gap-3 rounded-2xl bg-surface-muted p-4 text-left text-sm text-ink-soft">
              <Icon name="lock" className="mt-0.5 size-5 text-plum-600 dark:text-plum-300" />
              <p>{m.callNotice}</p>
            </div>
          </>
        ) : poolEnabled() && !shop.sample ? (
          // No number of its own: one is lent from the pool when the customer taps.
          <>
            <ReserveCall slug={shop.slug} labels={{ call: m.call, dialWithin: m.dialWithin, busy: m.linesBusy }} />
            <div className="flex gap-3 rounded-2xl bg-surface-muted p-4 text-left text-sm text-ink-soft">
              <Icon name="lock" className="mt-0.5 size-5 text-plum-600 dark:text-plum-300" />
              <p>{m.callNotice}</p>
            </div>
          </>
        ) : (
          <Alert tone="warning">{m.callUnavailable}</Alert>
        )}
        <a href={`/${lang}/s/${slug}`} className="inline-flex items-center gap-1.5 font-bold">
          <Icon name="star" className="size-4.5" />{m.rating}<Icon name="arrow-right" className="size-4" />
        </a>
      </Card>
    </article>
  );
}
