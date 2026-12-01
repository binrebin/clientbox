/** Response headers shared by both web apps. */
export function securityHeaders(dev = process.env.NODE_ENV === "development") {
  const csp = [
    "default-src 'self'",
    // Next.js starts pages with inline scripts. Nonces would make every page dynamic.
    // Its development server also needs eval and a websocket.
    `script-src 'self' 'unsafe-inline'${dev ? " 'unsafe-eval'" : ""}`,
    "style-src 'self' 'unsafe-inline'",
    // Any https host: these headers are fixed at build time, but MAP_TILE_URL is
    // read at run time. A tile server must therefore use https.
    "img-src 'self' data: blob: https:",
    `connect-src 'self' https:${dev ? " ws:" : ""}`,
    "font-src 'self' data:",
    // The map draws in a web worker.
    "worker-src 'self' blob:",
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join("; ");

  return [
    { key: "Content-Security-Policy", value: csp },
    // Browsers ignore this over plain http, so local testing is unaffected.
    { key: "Strict-Transport-Security", value: "max-age=31536000" },
    { key: "X-Frame-Options", value: "DENY" },
    { key: "X-Content-Type-Options", value: "nosniff" },
    // Sends only the origin to other sites; OpenStreetMap's tile policy needs it.
    { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
  ];
}
