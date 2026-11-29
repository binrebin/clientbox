import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { isLocale } from "@/lib/i18n";
import { MESSAGES } from "@/lib/messages";
import { telHref } from "@/lib/qr";
import { getShop } from "@/lib/shops";
import { testCallNumber } from "@/lib/testmode";

// A scan landing page, not content: the shop page is the one to index.
export const metadata: Metadata = { robots: { index: false, follow: true } };

export default async function CallPage({ params }: PageProps<"/[lang]/s/[slug]/call">) {
  const { lang, slug } = await params;
  const shop = await getShop(slug);
  if (!isLocale(lang) || !shop) notFound();
  const m = MESSAGES[lang];
  // In test mode a configured tester number replaces the shop's number, and the page says so.
  const testNumber = testCallNumber();
  const number = testNumber ?? shop.phone;
  const href = testNumber ? `tel:${testNumber}` : telHref(shop);
  return (
    <article className="call">
      <h1>{shop.name}</h1>
      <p className="muted">{shop.category} · {shop.locality}</p>
      <p>{m.callNotice}</p>
      {testNumber && <p className="notice">TEST MODE: this calls the tester's number, not the shop.</p>}
      {href ? (
        <>
          <a className="call-button" href={href}>{m.call}</a>
          <p>{number}</p>
        </>
      ) : (
        <p className="notice">{m.callUnavailable}</p>
      )}
      <p><Link href={`/${lang}/s/${slug}`}>{m.rating}</Link></p>
    </article>
  );
}
