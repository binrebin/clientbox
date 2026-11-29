// ClientBox SVG icon set: 24 × 24 grid, 1.75 stroke, round joins. Drawn for this
// project. Icons inherit `currentColor`, so colour them with text-* utilities.
import type { ReactNode, SVGProps } from "react";

const P = (d: string) => <path d={d} />;

const ICONS = {
  phone: P("M5 4h3l2 5-2.5 1.5a11 11 0 0 0 6 6L15 14l5 2v3a2 2 0 0 1-2 2A16 16 0 0 1 3 6a2 2 0 0 1 2-2Z"),
  "phone-wave": (
    <>
      {P("M5 4h3l2 5-2.5 1.5a11 11 0 0 0 6 6L15 14l5 2v3a2 2 0 0 1-2 2A16 16 0 0 1 3 6a2 2 0 0 1 2-2Z")}
      {P("M15 3.5a6 6 0 0 1 5.5 5.5")}
      {P("M15 7a2.5 2.5 0 0 1 2 2")}
    </>
  ),
  mic: (
    <>
      <rect x="9" y="3" width="6" height="11" rx="3" />
      {P("M5.5 11a6.5 6.5 0 0 0 13 0M12 17.5V21M8.5 21h7")}
    </>
  ),
  "sound-wave": P("M3 12h2M7 8v8M11 5v14M15 9v6M19 7v10M22 12h-1"),
  speaker: (
    <>
      {P("M4 9h3.5L12 5v14l-4.5-4H4a1 1 0 0 1-1-1v-4a1 1 0 0 1 1-1Z")}
      {P("M16 9a4 4 0 0 1 0 6M18.5 6.5a7.5 7.5 0 0 1 0 11")}
    </>
  ),
  play: (
    <>
      <circle cx="12" cy="12" r="9" />
      {P("M10 8.5v7l5.5-3.5Z")}
    </>
  ),
  star: P("m12 3.5 2.6 5.3 5.9.9-4.25 4.15 1 5.85L12 16.95 6.75 19.7l1-5.85L3.5 9.7l5.9-.9Z"),
  "star-filled": <path fill="currentColor" d="m12 3.5 2.6 5.3 5.9.9-4.25 4.15 1 5.85L12 16.95 6.75 19.7l1-5.85L3.5 9.7l5.9-.9Z" />,
  store: (
    <>
      {P("M4 9.5 5.5 4h13L20 9.5")}
      {P("M4 9.5a2.67 2.67 0 0 0 5.33 0 2.67 2.67 0 0 0 5.34 0 2.67 2.67 0 0 0 5.33 0")}
      {P("M5 12v8h14v-8M10 20v-5h4v5")}
    </>
  ),
  "map-pin": (
    <>
      {P("M12 21s-7-6.2-7-11.5a7 7 0 0 1 14 0C19 14.8 12 21 12 21Z")}
      <circle cx="12" cy="9.5" r="2.5" />
    </>
  ),
  map: (
    <>
      {P("M3 6.5 9 4l6 2.5L21 4v13.5L15 20l-6-2.5L3 20Z")}
      {P("M9 4v13.5M15 6.5V20")}
    </>
  ),
  globe: (
    <>
      <circle cx="12" cy="12" r="9" />
      {P("M3 12h18M12 3c2.5 2.6 3.75 5.6 3.75 9S14.5 18.4 12 21c-2.5-2.6-3.75-5.6-3.75-9S9.5 5.6 12 3Z")}
    </>
  ),
  language: (
    <>
      {P("M4 5h9M8.5 3v2M6 5c.8 3.5 3.2 6.2 6 7.5M11 5c-.8 3.6-3.4 6.6-7 8")}
      {P("m12 21 4-9 4 9M13.4 18h5.2")}
    </>
  ),
  search: (
    <>
      <circle cx="11" cy="11" r="6.5" />
      {P("m16 16 4.5 4.5")}
    </>
  ),
  qr: (
    <>
      <rect x="3.5" y="3.5" width="6.5" height="6.5" rx="1.5" />
      <rect x="14" y="3.5" width="6.5" height="6.5" rx="1.5" />
      <rect x="3.5" y="14" width="6.5" height="6.5" rx="1.5" />
      {P("M14 14h2.5v2.5H14zM18 18h2.5v2.5H18zM14 20.5h1M20.5 14v1.5")}
    </>
  ),
  shield: (
    <>
      {P("M12 3 5 5.5v6c0 4.4 3 7.9 7 9.5 4-1.6 7-5.1 7-9.5v-6Z")}
      {P("m9 12 2.2 2.2L15.5 10")}
    </>
  ),
  "badge-check": (
    <>
      {P("M12 2.8 14.3 4.4 17 4.3 18 6.9 20.3 8.3 19.6 11 20.3 13.7 18 15.1 17 17.7 14.3 17.6 12 19.2 9.7 17.6 7 17.7 6 15.1 3.7 13.7 4.4 11 3.7 8.3 6 6.9 7 4.3 9.7 4.4Z")}
      {P("m8.8 11 2.2 2.2L15.3 9")}
    </>
  ),
  check: P("m5 12.5 4.5 4.5L19 7.5"),
  "check-circle": (
    <>
      <circle cx="12" cy="12" r="9" />
      {P("m8 12.3 2.8 2.8L16.2 9.6")}
    </>
  ),
  x: P("M6 6l12 12M18 6 6 18"),
  "alert-triangle": (
    <>
      {P("M10.3 4.2 2.8 17.5A2 2 0 0 0 4.5 20.5h15a2 2 0 0 0 1.7-3L13.7 4.2a2 2 0 0 0-3.4 0Z")}
      {P("M12 9.5v4.5M12 17.2v.1")}
    </>
  ),
  info: (
    <>
      <circle cx="12" cy="12" r="9" />
      {P("M12 11v5.5M12 7.8v.1")}
    </>
  ),
  "chevron-right": P("m9.5 5.5 6.5 6.5-6.5 6.5"),
  "chevron-down": P("m5.5 9.5 6.5 6.5 6.5-6.5"),
  "arrow-right": P("M4.5 12h15M13.5 6l6 6-6 6"),
  "arrow-up-right": P("M7 17 17 7M8.5 7H17v8.5"),
  plus: P("M12 5v14M5 12h14"),
  clock: (
    <>
      <circle cx="12" cy="12" r="9" />
      {P("M12 7v5l3.5 2")}
    </>
  ),
  calendar: (
    <>
      <rect x="3.5" y="5" width="17" height="15.5" rx="2.5" />
      {P("M3.5 10h17M8 3v4M16 3v4")}
    </>
  ),
  ticket: (
    <>
      {P("M3.5 8.5V6a1.5 1.5 0 0 1 1.5-1.5h14A1.5 1.5 0 0 1 20.5 6v2.5a3.5 3.5 0 0 0 0 7V18a1.5 1.5 0 0 1-1.5 1.5H5A1.5 1.5 0 0 1 3.5 18v-2.5a3.5 3.5 0 0 0 0-7Z")}
      {P("M14 4.5v2M14 10.75v2.5M14 17.5v2")}
    </>
  ),
  inbox: (
    <>
      {P("M3.5 13.5 6 5h12l2.5 8.5V19a1.5 1.5 0 0 1-1.5 1.5H5A1.5 1.5 0 0 1 3.5 19Z")}
      {P("M3.5 13.5H8l1.5 2.5h5l1.5-2.5h4.5")}
    </>
  ),
  message: P("M4 5.5h16v10.5H10l-4.5 4v-4H4Z"),
  "message-heart": (
    <>
      {P("M4 5.5h16v10.5H10l-4.5 4v-4H4Z")}
      {P("M12 13.2s-3.2-1.8-3.2-3.9a1.6 1.6 0 0 1 3.2-.5 1.6 1.6 0 0 1 3.2.5c0 2.1-3.2 3.9-3.2 3.9Z")}
    </>
  ),
  bell: (
    <>
      {P("M6 16.5V11a6 6 0 0 1 12 0v5.5l1.5 2h-15Z")}
      {P("M10 20.5a2.2 2.2 0 0 0 4 0")}
    </>
  ),
  users: (
    <>
      <circle cx="9" cy="8.5" r="3.5" />
      {P("M2.5 20a6.5 6.5 0 0 1 13 0M16 5.2a3.5 3.5 0 0 1 0 6.6M18.5 14.5a6.5 6.5 0 0 1 3 5.5")}
    </>
  ),
  "bar-chart": P("M4 20.5h16M7 17v-5M12 17V7M17 17v-8"),
  trend: (
    <>
      {P("m3.5 17 6-6 4 4 7-7.5")}
      {P("M15.5 7.5h5v5")}
    </>
  ),
  sparkles: (
    <>
      {P("M12 3.5c.6 3.8 2.7 5.9 6.5 6.5-3.8.6-5.9 2.7-6.5 6.5-.6-3.8-2.7-5.9-6.5-6.5 3.8-.6 5.9-2.7 6.5-6.5Z")}
      {P("M19 15.5c.25 1.5 1 2.25 2.5 2.5-1.5.25-2.25 1-2.5 2.5-.25-1.5-1-2.25-2.5-2.5 1.5-.25 2.25-1 2.5-2.5Z")}
    </>
  ),
  lock: (
    <>
      <rect x="5" y="10.5" width="14" height="10" rx="2.5" />
      {P("M8 10.5V8a4 4 0 0 1 8 0v2.5M12 14.5v2")}
    </>
  ),
  "eye-off": (
    <>
      {P("M3.5 12S6.5 6 12 6c1.6 0 3 .5 4.2 1.2M20.5 12s-3 6-8.5 6c-1.6 0-3-.5-4.2-1.2")}
      {P("M4 20 20 4M9.9 14.1a3 3 0 0 1 4.2-4.2")}
    </>
  ),
  home: (
    <>
      {P("M3.5 11 12 4l8.5 7")}
      {P("M5.5 9.5V20h4.5v-5.5h4V20h4.5V9.5")}
    </>
  ),
  menu: P("M4 7h16M4 12h16M4 17h10"),
  filter: P("M4 5.5h16l-6 7v6l-4 2v-8Z"),
  settings: (
    <>
      <circle cx="12" cy="12" r="3" />
      {P("M12 2.5v3M12 18.5v3M4.4 6.7l2.6 1.5M17 15.8l2.6 1.5M4.4 17.3 7 15.8M17 8.2l2.6-1.5")}
    </>
  ),
  wrench: P("M14.5 6a4 4 0 0 0 4.8 5.2l-8.6 8.6a2.3 2.3 0 0 1-3.3-3.3l8.6-8.6A4 4 0 0 1 14.5 6Zm0 0 2.4 2.4"),
  wallet: (
    <>
      {P("M4 7.5A2.5 2.5 0 0 1 6.5 5H18v2.5")}
      <rect x="4" y="7.5" width="16" height="12" rx="2.5" />
      {P("M16 13.5h.1")}
    </>
  ),
  rupee: P("M7 4.5h10M7 8.5h10M10 4.5c3.5 0 5 1.6 5 4s-1.5 4-5 4H7.5l7.5 7"),
  heart: P("M12 20s-7.5-4.6-7.5-10A4.3 4.3 0 0 1 12 7a4.3 4.3 0 0 1 7.5 3c0 5.4-7.5 10-7.5 10Z"),
  "thumbs-up": (
    <>
      {P("M7.5 10.5v9.5H4.5v-9.5Z")}
      {P("M7.5 10.5 11 3.5a2.2 2.2 0 0 1 2.2 2.4l-.5 3.6h5.4a2 2 0 0 1 2 2.4l-1.4 6.5a2 2 0 0 1-2 1.6H7.5")}
    </>
  ),
  "thumbs-down": (
    <>
      {P("M16.5 13.5V4h3v9.5Z")}
      {P("M16.5 13.5 13 20.5a2.2 2.2 0 0 1-2.2-2.4l.5-3.6H5.9a2 2 0 0 1-2-2.4l1.4-6.5a2 2 0 0 1 2-1.6h9.2")}
    </>
  ),
  lightbulb: (
    <>
      {P("M9 18h6M10 21h4")}
      {P("M8.5 15a6 6 0 1 1 7 0c-.6.5-1 1.2-1 2v1h-5v-1c0-.8-.4-1.5-1-2Z")}
    </>
  ),
  "external-link": P("M14 4.5h5.5V10M19.5 4.5 11 13M18 14v4.5a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 4 18.5v-11A1.5 1.5 0 0 1 5.5 6H10"),
  copy: (
    <>
      <rect x="8.5" y="8.5" width="12" height="12" rx="2.5" />
      {P("M15.5 8.5V6a2.5 2.5 0 0 0-2.5-2.5H6A2.5 2.5 0 0 0 3.5 6v7A2.5 2.5 0 0 0 6 15.5h2.5")}
    </>
  ),
  activity: P("M3 12h4l2.5-6.5 5 13L17 12h4"),
  server: (
    <>
      <rect x="3.5" y="4" width="17" height="7" rx="2" />
      <rect x="3.5" y="13" width="17" height="7" rx="2" />
      {P("M7.5 7.5h.1M7.5 16.5h.1M11 7.5h6M11 16.5h6")}
    </>
  ),
  layers: (
    <>
      {P("m12 3.5 9 4.75-9 4.75-9-4.75Z")}
      {P("m3 12.5 9 4.75 9-4.75M3 16.5l9 4.75 9-4.75")}
    </>
  ),
  palette: (
    <>
      {P("M12 3.5a8.5 8.5 0 1 0 0 17c1.2 0 1.8-.9 1.4-2-.5-1.3.4-2.5 1.8-2.5H17a3.5 3.5 0 0 0 3.5-3.5c0-5-3.8-9-8.5-9Z")}
      {P("M7.5 11h.1M10 7.5h.1M14.5 7.5h.1")}
    </>
  ),
} satisfies Record<string, ReactNode>;

export type IconName = keyof typeof ICONS;
export const ICON_NAMES = Object.keys(ICONS) as IconName[];

type IconProps = Omit<SVGProps<SVGSVGElement>, "name"> & {
  name: IconName;
  /** Accessible name. Without one, the icon is decorative and hidden from screen readers. */
  title?: string;
};

export function Icon({ name, title, className = "size-5", strokeWidth = 1.75, ...rest }: IconProps) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={`shrink-0 ${className}`}
      role={title ? "img" : undefined}
      aria-hidden={title ? undefined : true}
      {...rest}
    >
      {title && <title>{title}</title>}
      {ICONS[name]}
    </svg>
  );
}

/** Brand mark: a rounded "play" triangle in the sunrise gradient around an indigo call badge. */
export function LogoMark({ className = "size-9" }: { className?: string }) {
  return (
    <svg viewBox="0 0 48 48" className={className} aria-hidden>
      <defs>
        <linearGradient id="cb-sunrise" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#f7bb43" />
          <stop offset="0.5" stopColor="#c58881" />
          <stop offset="1" stopColor="#9556a2" />
        </linearGradient>
        <linearGradient id="cb-indigo" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#221c59" />
          <stop offset="1" stopColor="#3c60ad" />
        </linearGradient>
      </defs>
      <path
        d="M11 6.5c0-3.4 3.7-5.5 6.6-3.8l24.6 14.6c2.9 1.7 2.9 5.9 0 7.6L17.6 39.5C14.7 41.2 11 39.1 11 35.7Z"
        fill="url(#cb-sunrise)"
      />
      <circle cx="18" cy="24" r="12" fill="url(#cb-indigo)" stroke="#fff" strokeWidth="2.5" />
      <path
        d="M13.6 19.4h2.2l1.3 3.2-1.6 1a7 7 0 0 0 3.6 3.6l1-1.6 3.2 1.3v2.2a1.3 1.3 0 0 1-1.3 1.3 9.8 9.8 0 0 1-9.7-9.7 1.3 1.3 0 0 1 1.3-1.3Z"
        fill="#fff"
      />
    </svg>
  );
}
