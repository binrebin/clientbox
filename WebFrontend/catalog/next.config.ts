import path from "node:path";
import type { NextConfig } from "next";
import { securityHeaders } from "../security-headers";

const config: NextConfig = {
  output: "standalone",
  outputFileTracingRoot: path.join(__dirname, ".."),
  poweredByHeader: false,
  transpilePackages: ["@glovebox/ui"],
  async headers() {
    return [{ source: "/:path*", headers: securityHeaders() }];
  },
  async rewrites() {
    // Markdown twin of each shop page: /en/s/<slug>.md
    return [{ source: "/:lang/s/:slug.md", destination: "/:lang/s/:slug/md" }];
  },
};

export default config;
