import type { Metadata, Viewport } from "next";
import { AuroraBackdrop } from "@clientbox/ui/components";
import "../globals.css";

export const metadata: Metadata = { title: "Manual test", robots: { index: false, follow: false } };
export const viewport: Viewport = { width: "device-width", initialScale: 1 };

export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <AuroraBackdrop />
        <main className="mx-auto max-w-5xl space-y-8 px-4 py-10 sm:px-6">{children}</main>
      </body>
    </html>
  );
}
