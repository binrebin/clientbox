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
};

export default config;
