import type { ReactNode } from "react";
import { Badge, Icon, type IconName, Logo } from "@glovebox/ui/components";

const NAV: { label: string; icon: IconName; href?: string }[] = [
  { label: "Dashboard", icon: "home", href: "/" },
  { label: "Feedback inbox", icon: "inbox", href: "/#inbox" },
  { label: "Tickets", icon: "ticket", href: "/#tickets" },
  { label: "Ratings", icon: "star" },
  { label: "Shop details & FAQ", icon: "store" },
  { label: "Design system", icon: "palette", href: "/design" },
  { label: "Settings", icon: "settings" },
];

/** App frame: sidebar on wide screens, a top bar with scrolling links on phones. */
export function Shell({ children }: { children: ReactNode }) {
  return (
    <div className="lg:grid lg:min-h-dvh lg:grid-cols-[17rem_1fr]">
      <aside className="glass sticky top-0 z-30 border-b border-line lg:h-dvh lg:border-r lg:border-b-0">
        <div className="flex items-center justify-between gap-3 px-5 py-4 lg:py-6">
          <a href="/" className="no-underline"><Logo tagline="For shops" /></a>
        </div>
        <nav aria-label="Main" className="flex gap-1 overflow-x-auto px-3 pb-3 lg:flex-col lg:overflow-visible">
          {NAV.map((n) =>
            n.href ? (
              <a key={n.label} href={n.href} className="flex shrink-0 items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-bold text-ink no-underline hover:bg-surface-muted">
                <Icon name={n.icon} className="size-5 text-plum-600 dark:text-plum-300" />{n.label}
              </a>
            ) : (
              <span key={n.label} aria-disabled className="flex shrink-0 items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-semibold text-ink-soft/70">
                <Icon name={n.icon} className="size-5" />{n.label}
                <span className="ml-auto"><Badge>Soon</Badge></span>
              </span>
            ),
          )}
        </nav>
        <div className="mx-4 mt-auto hidden rounded-2xl bg-indigo-deep p-4 text-sm text-indigo-100 lg:absolute lg:inset-x-0 lg:bottom-4 lg:block">
          <Icon name="speaker" className="mb-2 size-6 text-sun-300" />
          Later, summaries will also play on a box at your counter.
        </div>
      </aside>
      <main className="mx-auto w-full max-w-6xl space-y-8 px-4 py-8 sm:px-8">{children}</main>
    </div>
  );
}
