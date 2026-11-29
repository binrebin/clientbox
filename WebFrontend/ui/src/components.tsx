// ClientBox UI components. Server-safe (no hooks), styled only with Tailwind
// classes from theme.css. Colours follow the poster: aurora surfaces, indigo
// text, ember (deep gold-to-plum) actions, sunrise accents.
import type { AnchorHTMLAttributes, ButtonHTMLAttributes, InputHTMLAttributes, ReactNode, SelectHTMLAttributes } from "react";
import { Icon, type IconName, LogoMark } from "./icons";

export const cx = (...parts: (string | false | null | undefined)[]) => parts.filter(Boolean).join(" ");

// ---------------------------------------------------------------- brand
export function Logo({ name = "ClientBox", tagline, className }: { name?: string; tagline?: string; className?: string }) {
  return (
    <span className={cx("inline-flex items-center gap-2.5 no-underline", className)}>
      <LogoMark className="size-9" />
      <span className="flex flex-col leading-none">
        <span className="font-display text-xl font-black tracking-tight text-gradient-indigo">{name}</span>
        {tagline && <span className="mt-1 text-[0.7rem] font-semibold tracking-wide text-ink-soft uppercase">{tagline}</span>}
      </span>
    </span>
  );
}

// ---------------------------------------------------------------- buttons
type Variant = "primary" | "secondary" | "outline" | "ghost" | "danger";
type Size = "sm" | "md" | "lg" | "xl";
const VARIANT: Record<Variant, string> = {
  primary: "bg-ember text-white shadow-glow hover:brightness-110 active:brightness-95",
  secondary: "bg-indigo-deep text-white shadow-soft hover:brightness-125",
  outline: "ring-sunrise text-ink hover:bg-surface-muted",
  ghost: "text-ink hover:bg-surface-muted",
  danger: "bg-danger-600 text-white hover:bg-danger-700",
};
const SIZE: Record<Size, string> = {
  sm: "h-9 px-3.5 text-sm gap-1.5",
  md: "h-11 px-5 text-[0.95rem] gap-2",
  lg: "h-13 px-6 text-base gap-2.5",
  xl: "h-16 px-8 text-lg gap-3",
};
export const buttonClass = (variant: Variant = "primary", size: Size = "md", block = false) =>
  cx(
    "inline-flex items-center justify-center rounded-pill font-bold no-underline transition duration-200",
    "disabled:pointer-events-none disabled:opacity-50 cursor-pointer select-none",
    VARIANT[variant], SIZE[size], block && "w-full",
  );

type BtnBase = { variant?: Variant; size?: Size; block?: boolean; icon?: IconName; iconRight?: IconName; children: ReactNode };
export function Button({ variant, size, block, icon, iconRight, children, className, ...rest }: BtnBase & ButtonHTMLAttributes<HTMLButtonElement>) {
  return (
    <button className={cx(buttonClass(variant, size, block), className)} {...rest}>
      {icon && <Icon name={icon} className={size === "xl" ? "size-6" : "size-5"} />}
      {children}
      {iconRight && <Icon name={iconRight} className="size-4.5" />}
    </button>
  );
}
export function ButtonLink({ variant, size, block, icon, iconRight, children, className, ...rest }: BtnBase & AnchorHTMLAttributes<HTMLAnchorElement>) {
  return (
    <a className={cx(buttonClass(variant, size, block), className)} {...rest}>
      {icon && <Icon name={icon} className={size === "xl" ? "size-6" : "size-5"} />}
      {children}
      {iconRight && <Icon name={iconRight} className="size-4.5" />}
    </a>
  );
}

// ---------------------------------------------------------------- surfaces
export function Card({ children, className, tone = "plain", as: As = "div" }: { children: ReactNode; className?: string; tone?: "plain" | "glass" | "indigo" | "aurora"; as?: "div" | "section" | "article" | "li" }) {
  const tones = {
    plain: "bg-surface border border-line shadow-soft",
    glass: "glass border border-white/60 shadow-soft dark:border-white/10",
    indigo: "bg-indigo-deep text-white shadow-lift",
    aurora: "bg-aurora border border-white/70 shadow-soft dark:border-white/10",
  };
  return <As className={cx("rounded-card p-6", tones[tone], className)}>{children}</As>;
}

/** Full-page aurora backdrop with two soft orbs, as on the poster. */
export function AuroraBackdrop() {
  return (
    <div aria-hidden className="pointer-events-none fixed inset-0 -z-10 overflow-hidden bg-aurora">
      <div className="absolute -top-40 -left-32 size-[34rem] rounded-full bg-lemon-300/50 blur-3xl dark:bg-sun-400/10" />
      <div className="absolute top-1/3 -right-40 size-[38rem] rounded-full bg-sky-300/60 blur-3xl dark:bg-sky-400/10" />
      <div className="absolute -bottom-48 left-1/4 size-[30rem] rounded-full bg-mint-300/40 blur-3xl dark:bg-mint-400/10" />
      <div className="absolute inset-0 bg-[radial-gradient(rgb(19_16_58/0.06)_1px,transparent_1px)] [background-size:22px_22px] dark:bg-[radial-gradient(rgb(255_255_255/0.05)_1px,transparent_1px)]" />
    </div>
  );
}

export function IconBadge({ name, tone = "indigo", size = "md" }: { name: IconName; tone?: "indigo" | "sunrise" | "mint" | "sky" | "plum"; size?: "sm" | "md" | "lg" }) {
  const tones = {
    indigo: "bg-indigo-deep text-sun-300",
    sunrise: "bg-sunrise text-white",
    mint: "bg-mint-200 text-mint-700 dark:bg-mint-700/40 dark:text-mint-200",
    sky: "bg-sky-200 text-indigo-700 dark:bg-indigo-700/40 dark:text-sky-200",
    plum: "bg-plum-300/40 text-plum-700 dark:bg-plum-700/40 dark:text-plum-300",
  };
  const sizes = { sm: "size-9 rounded-xl [&>svg]:size-4.5", md: "size-12 rounded-2xl [&>svg]:size-6", lg: "size-16 rounded-[1.4rem] [&>svg]:size-8" };
  return (
    <span className={cx("inline-grid shrink-0 place-items-center shadow-soft", tones[tone], sizes[size])}>
      <Icon name={name} />
    </span>
  );
}

// ---------------------------------------------------------------- text
export function Eyebrow({ children, icon }: { children: ReactNode; icon?: IconName }) {
  return (
    <span className="inline-flex items-center gap-2 rounded-pill ring-sunrise px-3 py-1 text-xs font-bold tracking-wider text-ink uppercase">
      {icon && <Icon name={icon} className="size-4 text-plum-600 dark:text-plum-300" />}
      {children}
    </span>
  );
}
export function SectionHeading({ title, lead, eyebrow, icon, id }: { title: ReactNode; lead?: ReactNode; eyebrow?: string; icon?: IconName; id?: string }) {
  return (
    <div className="max-w-2xl space-y-3">
      {eyebrow && <Eyebrow icon={icon}>{eyebrow}</Eyebrow>}
      <h2 id={id} className="text-3xl text-gradient-indigo sm:text-4xl">{title}</h2>
      {lead && <p className="text-lg text-ink-soft">{lead}</p>}
    </div>
  );
}

// ---------------------------------------------------------------- status
type Tone = "neutral" | "success" | "warning" | "danger" | "info" | "brand";
const BADGE: Record<Tone, string> = {
  neutral: "bg-surface-muted text-ink-soft border-line",
  success: "bg-mint-200 text-mint-700 border-mint-300 dark:bg-mint-700/30 dark:text-mint-200 dark:border-mint-700",
  warning: "bg-warning-50 text-warning-700 border-sun-300 dark:bg-sun-400/15 dark:text-sun-300 dark:border-sun-500/40",
  danger: "bg-danger-50 text-danger-700 border-danger-600/30 dark:bg-danger-600/20 dark:text-[#ffb3b8]",
  info: "bg-sky-100 text-indigo-700 border-sky-300 dark:bg-indigo-700/30 dark:text-sky-200 dark:border-indigo-600",
  brand: "bg-ember text-white border-transparent",
};
export function Badge({ children, tone = "neutral", icon }: { children: ReactNode; tone?: Tone; icon?: IconName }) {
  return (
    <span className={cx("inline-flex items-center gap-1 rounded-pill border px-2.5 py-0.5 text-xs font-bold whitespace-nowrap", BADGE[tone])}>
      {icon && <Icon name={icon} className="size-3.5" strokeWidth={2.25} />}
      {children}
    </span>
  );
}

const ALERT: Record<Exclude<Tone, "neutral" | "brand">, { cls: string; icon: IconName }> = {
  info: { cls: "border-sky-300 bg-sky-100/80 text-indigo-900 dark:bg-indigo-800/40 dark:text-sky-100 dark:border-indigo-600", icon: "info" },
  success: { cls: "border-mint-300 bg-mint-200/70 text-mint-700 dark:bg-mint-700/25 dark:text-mint-200 dark:border-mint-700", icon: "check-circle" },
  warning: { cls: "border-sun-300 bg-warning-50 text-warning-700 dark:bg-sun-400/10 dark:text-sun-300 dark:border-sun-500/40", icon: "alert-triangle" },
  danger: { cls: "border-danger-600/30 bg-danger-50 text-danger-700 dark:bg-danger-600/15 dark:text-[#ffb3b8]", icon: "alert-triangle" },
};
export function Alert({ tone = "info", title, children, className }: { tone?: keyof typeof ALERT; title?: ReactNode; children: ReactNode; className?: string }) {
  const a = ALERT[tone];
  return (
    <div role={tone === "danger" ? "alert" : "note"} className={cx("flex gap-3 rounded-2xl border p-4 text-left text-sm", a.cls, className)}>
      <Icon name={a.icon} className="mt-0.5 size-5" />
      <div className="space-y-1">
        {title && <p className="font-bold">{title}</p>}
        <div>{children}</div>
      </div>
    </div>
  );
}

// ---------------------------------------------------------------- data
export function Stat({ label, value, icon, hint, tone = "indigo" }: { label: ReactNode; value: ReactNode; icon?: IconName; hint?: ReactNode; tone?: "indigo" | "sunrise" | "mint" | "sky" | "plum" }) {
  return (
    <Card className="flex items-start gap-4 p-5">
      {icon && <IconBadge name={icon} tone={tone} />}
      <div className="min-w-0">
        <p className="text-sm font-semibold text-ink-soft">{label}</p>
        <p className="font-display text-3xl font-black tracking-tight text-ink">{value}</p>
        {hint && <p className="mt-1 text-xs text-ink-soft">{hint}</p>}
      </div>
    </Card>
  );
}

/** Stars with partial fill. `label` is read by screen readers instead of the stars. */
export function RatingStars({ value, label, size = "md" }: { value: number; label: string; size?: "sm" | "md" | "lg" }) {
  const px = { sm: "size-4", md: "size-5", lg: "size-7" }[size];
  return (
    <span className="inline-flex items-center gap-0.5" role="img" aria-label={label}>
      {[0, 1, 2, 3, 4].map((i) => {
        const fill = Math.max(0, Math.min(1, value - i));
        return (
          <span key={i} className={cx("relative inline-block", px)}>
            <Icon name="star-filled" className={cx("absolute inset-0 text-line", px)} />
            <span className="absolute inset-0 overflow-hidden" style={{ width: `${fill * 100}%` }}>
              <Icon name="star-filled" className={cx("text-sun-400 drop-shadow-[0_1px_0_rgb(168_87_31/0.35)]", px)} />
            </span>
          </span>
        );
      })}
    </span>
  );
}

export function Progress({ value, label, hideLabel }: { value: number; label: string; hideLabel?: boolean }) {
  const pct = Math.round(Math.max(0, Math.min(1, value)) * 100);
  return (
    <div className="space-y-1.5">
      <div className="flex justify-between gap-3 text-sm font-semibold"><span className={hideLabel ? "sr-only" : undefined}>{label}</span><span className="ml-auto">{pct}%</span></div>
      <div className="h-2.5 overflow-hidden rounded-pill bg-surface-muted" role="progressbar" aria-valuenow={pct} aria-valuemin={0} aria-valuemax={100} aria-label={label}>
        <div className="h-full rounded-pill bg-sunrise" style={{ width: `${pct}%` }} />
      </div>
    </div>
  );
}

export function Avatar({ name, tone = "indigo" }: { name: string; tone?: "indigo" | "sunrise" }) {
  const initials = name.split(/\s+/).map((w) => w[0]).join("").slice(0, 2).toUpperCase();
  return (
    <span aria-hidden className={cx("inline-grid size-10 shrink-0 place-items-center rounded-full text-sm font-black text-white ring-2 ring-surface", tone === "indigo" ? "bg-indigo-deep" : "bg-ember")}>
      {initials}
    </span>
  );
}

export function EmptyState({ icon, title, children }: { icon: IconName; title: ReactNode; children?: ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-3 rounded-card border border-dashed border-line px-6 py-10 text-center">
      <IconBadge name={icon} tone="sky" size="lg" />
      <p className="font-display text-lg font-extrabold">{title}</p>
      {children && <div className="max-w-md text-sm text-ink-soft">{children}</div>}
    </div>
  );
}

// ---------------------------------------------------------------- forms
const FIELD = "h-11 w-full rounded-xl border border-line bg-surface px-3.5 text-[0.95rem] text-ink shadow-[inset_0_1px_2px_rgb(19_16_58/0.06)] placeholder:text-ink-soft/70 focus:border-plum-500 focus:ring-4 focus:ring-plum-300/40 focus:outline-none";
export function Field({ label, hint, children, htmlFor }: { label: ReactNode; hint?: ReactNode; children: ReactNode; htmlFor: string }) {
  return (
    <div className="space-y-1.5">
      <label htmlFor={htmlFor} className="block text-sm font-bold">{label}</label>
      {children}
      {hint && <p className="text-xs text-ink-soft">{hint}</p>}
    </div>
  );
}
export function Input({ icon, className, ...rest }: InputHTMLAttributes<HTMLInputElement> & { icon?: IconName }) {
  return (
    <span className="relative block">
      {icon && <Icon name={icon} className="pointer-events-none absolute top-1/2 left-3.5 size-4.5 -translate-y-1/2 text-ink-soft" />}
      <input className={cx(FIELD, icon && "pl-10", className)} {...rest} />
    </span>
  );
}
export function Select({ className, children, ...rest }: SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <span className="relative block">
      <select className={cx(FIELD, "appearance-none pr-10", className)} {...rest}>{children}</select>
      <Icon name="chevron-down" className="pointer-events-none absolute top-1/2 right-3.5 size-4.5 -translate-y-1/2 text-ink-soft" />
    </span>
  );
}
/** A native checkbox styled as a switch, so it works without JavaScript. */
export function Switch({ label, ...rest }: InputHTMLAttributes<HTMLInputElement> & { label: ReactNode }) {
  return (
    <label className="inline-flex cursor-pointer items-center gap-3 text-sm font-semibold">
      <input type="checkbox" className="peer sr-only" {...rest} />
      <span className="relative h-6 w-11 rounded-pill bg-line transition peer-checked:bg-ember peer-focus-visible:ring-4 peer-focus-visible:ring-plum-300/50 after:absolute after:top-0.5 after:left-0.5 after:size-5 after:rounded-full after:bg-white after:shadow after:transition peer-checked:after:translate-x-5" />
      {label}
    </label>
  );
}
export function Checkbox({ label, ...rest }: InputHTMLAttributes<HTMLInputElement> & { label: ReactNode }) {
  return (
    <label className="inline-flex cursor-pointer items-center gap-2.5 text-sm font-semibold">
      <input type="checkbox" className="size-5 rounded-md accent-plum-600" {...rest} />
      {label}
    </label>
  );
}

// ---------------------------------------------------------------- tables, lists, nav
export function Table({ head, rows, caption }: { head: ReactNode[]; rows: ReactNode[][]; caption?: string }) {
  return (
    <div className="overflow-x-auto rounded-card border border-line bg-surface shadow-soft">
      <table className="w-full text-left text-sm">
        {caption && <caption className="sr-only">{caption}</caption>}
        <thead className="bg-indigo-deep text-white">
          <tr>{head.map((h, i) => <th key={i} scope="col" className="px-4 py-3 font-bold whitespace-nowrap">{h}</th>)}</tr>
        </thead>
        <tbody className="divide-y divide-line">
          {rows.map((r, i) => (
            <tr key={i} className="transition hover:bg-surface-muted">
              {r.map((c, j) => <td key={j} className="px-4 py-3 align-middle">{c}</td>)}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export function Steps({ items }: { items: { title: ReactNode; body: ReactNode; icon: IconName }[] }) {
  return (
    <ol className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {items.map((s, i) => (
        <li key={i} className="relative rounded-card border border-line bg-surface p-5 shadow-soft">
          <span className="absolute top-4 right-5 font-display text-4xl font-black text-gradient-sunrise">{i + 1}</span>
          <IconBadge name={s.icon} tone={i % 2 ? "plum" : "indigo"} />
          <p className="mt-4 font-display text-lg font-extrabold">{s.title}</p>
          <p className="mt-1 text-sm text-ink-soft">{s.body}</p>
        </li>
      ))}
    </ol>
  );
}

export function Pill({ href, active, children, lang, hrefLang }: { href: string; active?: boolean; children: ReactNode; lang?: string; hrefLang?: string }) {
  return (
    <a
      href={href}
      lang={lang}
      hrefLang={hrefLang}
      aria-current={active ? "page" : undefined}
      className={cx(
        "rounded-pill px-3 py-1.5 text-sm font-bold no-underline transition",
        active ? "bg-indigo-deep text-white shadow-soft" : "text-ink hover:bg-surface-muted",
      )}
    >
      {children}
    </a>
  );
}

export function Breadcrumbs({ items }: { items: { label: ReactNode; href?: string }[] }) {
  return (
    <nav aria-label="Breadcrumb">
      <ol className="flex flex-wrap items-center gap-1.5 text-sm font-semibold text-ink-soft">
        {items.map((it, i) => (
          <li key={i} className="inline-flex items-center gap-1.5">
            {i > 0 && <Icon name="chevron-right" className="size-4" />}
            {it.href ? <a href={it.href} className="text-ink-soft no-underline hover:text-ink">{it.label}</a> : <span aria-current="page" className="text-ink">{it.label}</span>}
          </li>
        ))}
      </ol>
    </nav>
  );
}

export function Accordion({ items }: { items: { q: ReactNode; a: ReactNode; icon?: IconName }[] }) {
  return (
    <div className="space-y-3">
      {items.map((it, i) => (
        <details key={i} className="group rounded-card border border-line bg-surface shadow-soft open:shadow-lift" open={i === 0}>
          <summary className="flex cursor-pointer list-none items-center gap-4 p-5 [&::-webkit-details-marker]:hidden">
            {it.icon && <IconBadge name={it.icon} tone={i % 2 ? "plum" : "indigo"} size="sm" />}
            <span className="flex-1 font-display text-lg font-extrabold">{it.q}</span>
            <Icon name="chevron-down" className="size-5 text-ink-soft transition group-open:rotate-180" />
          </summary>
          <div className="px-5 pb-5 text-ink-soft sm:pl-[4.75rem]">{it.a}</div>
        </details>
      ))}
    </div>
  );
}

export { Icon, LogoMark };
export type { IconName };
