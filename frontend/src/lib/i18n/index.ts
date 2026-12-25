export const locales = {
  en: { name: "English", dir: "ltr", tag: "en-GB" },
  fa: { name: "فارسی", dir: "rtl", tag: "fa-IR" },
} as const;

export type Locale = keyof typeof locales;
export const defaultLocale: Locale = "en";
export const localeCookie = "locale";

const isLocale = (value: string | undefined): value is Locale => value !== undefined && Object.hasOwn(locales, value);

/** Uses the saved choice, then the first browser language we have, then English. */
export function pickLocale(saved: string | undefined, acceptLanguage: string | null): Locale {
  if (isLocale(saved)) return saved;
  const wanted = (acceptLanguage ?? "")
    .split(",")
    .map((part) => {
      const [tag = "", quality] = part.trim().split(";q=");
      return { language: tag.split("-")[0]!.toLowerCase(), weight: quality === undefined ? 1 : Number(quality) || 0 };
    })
    .sort((a, b) => b.weight - a.weight);
  for (const { language, weight } of wanted) if (weight > 0 && isLocale(language)) return language;
  return defaultLocale;
}

export type Messages<T> = Record<Locale, T>;

/** Texts in every language. The type check fails when a language misses one. */
export function defineMessages<T extends object>(en: T, others: Record<Exclude<Locale, "en">, NoInfer<T>>): Messages<T> {
  return { en, ...others };
}

export type Format = {
  number: (value: number) => string;
  /** The number of a thing, such as a donation: digits of the language and no commas. */
  id: (value: number | string) => string;
  /** A score out of 5, or a dash when there are too few ratings. */
  score: (value: number | null | undefined) => string;
  date: (iso: string) => string;
  /** The hour and minute on the clock of the reader. Only for what the browser draws, because the server has another clock. */
  time: (at: number) => string;
};

export function createFormat(locale: Locale): Format {
  const { tag } = locales[locale];
  const whole = new Intl.NumberFormat(tag, { maximumFractionDigits: 2 });
  const score = new Intl.NumberFormat(tag, { minimumFractionDigits: 1, maximumFractionDigits: 1 });
  // One time zone, so the server and the browser always write the same day.
  const date = new Intl.DateTimeFormat(tag, { day: "2-digit", month: "2-digit", year: "numeric", timeZone: "Asia/Tehran" });
  const time = new Intl.DateTimeFormat(tag, { hour: "2-digit", minute: "2-digit" });
  return {
    number: (value) => whole.format(value),
    id: (value) => String(value).replace(/\d/g, (digit) => whole.format(Number(digit))),
    score: (value) => (value === null || value === undefined ? "–" : score.format(value)),
    date: (iso) => date.format(new Date(iso)),
    time: (at) => time.format(at),
  };
}
