import type { Metadata, Viewport } from "next";
import { AuroraBackdrop } from "@clientbox/ui/components";
import { Shell } from "@/components/Shell";
import "./globals.css";

// The vendor app is private: it is never indexed.
export const metadata: Metadata = { title: "ClientBox for shops", robots: { index: false, follow: false } };
export const viewport: Viewport = { width: "device-width", initialScale: 1 };

export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <AuroraBackdrop />
        <Shell>{children}</Shell>
      </body>
    </html>
  );
}
