import { HeartIcon } from "@heroicons/react/24/solid";
import { defineMessages, type Locale } from "@/lib/i18n";
import { contributors, repository } from "./links";

export const creditMessages = defineMessages(
  {
    title: "Open source",
    lead: "SafeStep belongs to everyone. Read the code, improve it, or bring it to your own city.",
    code: "See the code",
    people: "Meet the contributors",
    before: "Open source, made with",
    love: "love",
    by: "by",
    team: "the SafeStep team",
  },
  {
    fa: {
      title: "متن‌باز",
      lead: "سیف‌استپ برای همه است. کد آن را بخوانید، بهترش کنید یا به شهر خودتان ببریدش.",
      code: "دیدن کد",
      people: "آشنایی با مشارکت‌کنندگان",
      before: "متن‌باز، ساخته‌شده با",
      love: "عشق",
      by: "به دست",
      team: "گروه سیف‌استپ",
    },
  },
);

/** Open source, made with a heart by the team. */
export function Credit({ locale, className = "" }: { locale: Locale; className?: string }) {
  const t = creditMessages[locale];
  return (
    <p className={`flex flex-wrap items-center ${className}`}>
      <a href={repository} target="_blank" rel="noreferrer" className="me-1.5 inline-flex min-h-11 items-center gap-1.5 hover:underline">
        {t.before}
        <span role="img" aria-label={t.love}>
          <HeartIcon className="size-5 text-accent" />
        </span>
      </a>
      {/* One piece, so that a narrow screen never leaves "by" alone. */}
      <span className="inline-flex items-center gap-1.5">
        {t.by}
        <a href={contributors} target="_blank" rel="noreferrer" className="inline-flex min-h-11 items-center font-semibold hover:underline">
          {t.team}
        </a>
      </span>
    </p>
  );
}
