import { NextResponse, type NextRequest } from "next/server";
import { pickLocale } from "./lib/i18n";

// Only "/" is negotiated. Every other URL names its language, so crawlers get stable pages.
export function proxy(request: NextRequest) {
  const url = request.nextUrl.clone();
  url.pathname = `/${pickLocale(request.headers.get("accept-language"))}`;
  const res = NextResponse.redirect(url, 307);
  res.headers.set("Vary", "Accept-Language");
  return res;
}

export const config = { matcher: "/" };
