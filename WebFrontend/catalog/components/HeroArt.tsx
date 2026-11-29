import { Icon, LogoMark, RatingStars } from "@clientbox/ui/components";

/** Decorative hero art: the poster's rounded "play" triangle with floating chips. */
export function HeroArt() {
  return (
    <div aria-hidden className="relative mx-auto aspect-square w-full max-w-md">
      <svg viewBox="0 0 400 400" className="absolute inset-0 size-full drop-shadow-[0_30px_40px_rgb(34_28_89/0.25)]">
        <defs>
          <linearGradient id="hero-tri" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0" stopColor="#f3f191" />
            <stop offset="0.35" stopColor="#f4faf3" />
            <stop offset="0.7" stopColor="#b8e4f6" />
            <stop offset="1" stopColor="#6ec6af" />
          </linearGradient>
        </defs>
        <path d="M70 60c0-30 32-48 58-33l230 133c26 15 26 52 0 67L128 360c-26 15-58-3-58-33Z" fill="url(#hero-tri)" stroke="#fff" strokeWidth="6" />
      </svg>
      <div className="absolute top-[40%] left-[12%] grid size-36 place-items-center rounded-full bg-indigo-deep shadow-lift ring-8 ring-white/80">
        <LogoMark className="size-20" />
      </div>
      <div className="absolute top-[14%] right-[6%] flex animate-rise items-center gap-2 rounded-2xl bg-surface px-3 py-2 shadow-lift">
        <span className="font-display text-2xl font-black">4.3</span>
        <RatingStars value={4.3} label="" size="sm" />
      </div>
      <div className="absolute right-[2%] bottom-[22%] flex animate-rise items-center gap-2 rounded-2xl bg-ember px-3.5 py-2.5 text-white shadow-glow [animation-delay:120ms]">
        <Icon name="sound-wave" className="size-6" />
        <Icon name="mic" className="size-5" />
      </div>
      <div className="absolute bottom-[6%] left-[22%] flex animate-rise items-center gap-2 rounded-2xl bg-surface px-3 py-2 shadow-lift [animation-delay:240ms]">
        <span className="grid size-8 place-items-center rounded-full bg-mint-200 text-mint-700 dark:bg-mint-700/50 dark:text-mint-200"><Icon name="thumbs-up" className="size-4.5" /></span>
        <span className="grid size-8 place-items-center rounded-full bg-sky-200 text-indigo-700 dark:bg-indigo-700/50 dark:text-sky-200"><Icon name="lightbulb" className="size-4.5" /></span>
        <span className="grid size-8 place-items-center rounded-full bg-plum-300/40 text-plum-700 dark:bg-plum-700/60 dark:text-plum-300"><Icon name="message-heart" className="size-4.5" /></span>
      </div>
    </div>
  );
}
