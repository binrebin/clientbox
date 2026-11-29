import type { Metadata } from "next";

// The vendor app is private: it is never indexed.
export const metadata: Metadata = { title: "VoiceCRM Vendor", robots: { index: false, follow: false } };

export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body style={{ fontFamily: "system-ui, sans-serif", margin: "2rem" }}>{children}</body>
    </html>
  );
}
