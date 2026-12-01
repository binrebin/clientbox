import type { Metadata } from "next";
import { DEFAULT_LOCALE, LOCALES, type Locale } from "./i18n";
import { usingSampleData } from "./shops";

export const siteUrl = (env = process.env): string => (env.SITE_URL || "http://localhost:3000").replace(/\/+$/, "");

/** Off unless explicitly enabled, and never on while fixtures are being served. */
export const isIndexable = (env: Record<string, string | undefined> = process.env, sample = usingSampleData(env)): boolean =>
  env.SITE_INDEXABLE === "true" && !sample;

/** path is the part after the locale: "" or "/s/slug". */
export function pageMetadata(lang: Locale, path: string, title: string, description: string): Metadata {
  const url = (l: Locale) => `${siteUrl()}/${l}${path}`;
  return {
    title,
    description,
    alternates: {
      canonical: url(lang),
      languages: { ...Object.fromEntries(LOCALES.map((l) => [l, url(l)])), "x-default": url(DEFAULT_LOCALE) },
    },
    openGraph: { type: "website", title, description, url: url(lang), locale: `${lang}_IN` },
    robots: isIndexable() ? { index: true, follow: true } : { index: false, follow: false },
  };
}
