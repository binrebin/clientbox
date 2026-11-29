import { Badge, Card, Icon, IconBadge, RatingStars } from "@clientbox/ui/components";
import type { Locale } from "@/lib/i18n";
import { MESSAGES } from "@/lib/messages";
import type { Shop } from "@/lib/shops";

export function ShopCard({ shop, lang }: { shop: Shop; lang: Locale }) {
  const m = MESSAGES[lang];
  return (
    <Card as="li" className="group relative flex flex-col gap-4 transition duration-200 hover:-translate-y-0.5 hover:shadow-lift">
      <div className="flex items-start gap-4">
        <IconBadge name="store" tone={shop.rating === null ? "sky" : "indigo"} />
        <div className="min-w-0 flex-1">
          <h3 className="text-xl">
            <a href={`/${lang}/s/${shop.slug}`} className="text-ink no-underline after:absolute after:inset-0 after:rounded-card">
              {shop.name}
            </a>
          </h3>
          <p className="mt-1 inline-flex items-center gap-1.5 text-sm text-ink-soft">
            <Icon name="map-pin" className="size-4" />
            {shop.category} · {shop.locality}
          </p>
        </div>
        <Icon name="arrow-up-right" className="size-5 text-ink-soft transition group-hover:text-plum-600" />
      </div>
      {shop.rating === null ? (
        <Badge tone="info" icon="sparkles">{m.newShop}</Badge>
      ) : (
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <span className="font-display text-3xl font-black">{shop.rating.toFixed(1)}</span>
          <RatingStars value={shop.rating} label={`${m.rating}: ${shop.rating.toFixed(1)} / 5`} />
          <span className="inline-flex items-center gap-1 text-sm font-semibold text-ink-soft">
            <Icon name="phone" className="size-4" />{shop.votes} {m.calls}
          </span>
        </div>
      )}
      <div className="mt-auto flex flex-wrap gap-1.5 border-t border-line pt-4">
        <Icon name="language" className="size-4.5 text-ink-soft" />
        {shop.languages.map((l) => <Badge key={l}>{l.toUpperCase()}</Badge>)}
      </div>
    </Card>
  );
}
