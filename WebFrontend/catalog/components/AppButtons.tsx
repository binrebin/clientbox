import { ButtonLink } from "@glovebox/ui/components";
import { androidAppUrl, appleAppUrl, storeUrl, type Device } from "@/lib/applinks";
import type { Messages } from "@/lib/messages";

type Props = { code: string; device: Device; fallbackUrl: string; m: Messages };

/** "Call through the app" buttons for the scanned shop. A phone sees only its own platform. */
export function AppButtons({ code, device, fallbackUrl, m }: Props) {
  const apps = [
    {
      kind: "android" as const,
      label: m.openAndroid,
      href: androidAppUrl(code, storeUrl("android") ?? fallbackUrl),
    },
    { kind: "apple" as const, label: m.openApple, href: appleAppUrl(code) },
  ].filter((app) => device === "other" || device === app.kind);

  return (
    <div className="space-y-3">
      {apps.map((app) => {
        const store = storeUrl(app.kind);
        return (
          <div key={app.kind} className="space-y-1">
            <ButtonLink href={app.href} variant="outline" size="lg" block icon="phone-wave">
              {app.label}
            </ButtonLink>
            {store && (
              <a href={store} className="text-sm font-bold">
                {m.getApp}
              </a>
            )}
          </div>
        );
      })}
      <p className="text-sm text-ink-soft">{m.appHint}</p>
    </div>
  );
}
