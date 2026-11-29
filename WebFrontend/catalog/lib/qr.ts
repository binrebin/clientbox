import { pickLocale } from "./i18n";
import type { Shop } from "./shops";

/** Codes are lowercase letters and digits; anything else is rejected before lookup. */
export const isQrCode = (code: string): boolean => /^[a-z0-9]{6,16}$/i.test(code);

export const callPagePath = (shop: Shop, acceptLanguage: string | null): string =>
  `/${pickLocale(acceptLanguage)}/s/${shop.slug}/call`;

/** Returns a dialer link only for a real shop with a well-formed E.164 number. */
export const telHref = (shop: Shop): string | null =>
  !shop.sample && shop.phone && /^\+[1-9]\d{7,14}$/.test(shop.phone) ? `tel:${shop.phone}` : null;
