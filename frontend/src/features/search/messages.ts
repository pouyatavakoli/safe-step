import { defineMessages } from "@/lib/i18n";

export const searchMessages = defineMessages(
  {
    label: "Search places and cats",
    short: "Search",
    cities: "Cities",
    places: "Neighbourhoods",
    cats: "Cats",
    recent: "Recent searches",
    clearRecent: "Clear recent searches",
    in: (place: string, city: string) => `${place}, ${city}`,
    all: (count: string, city: string) => `See all ${count} in ${city}`,
    none: (text: string) => `Nothing found for “${text}”.`,
    try: "Try fewer letters, another spelling, or the name of a city or a cat.",
    found: (count: string) => `${count} found`,
    locked: "Not open yet",
  },
  {
    fa: {
      label: "جست‌وجوی محله، شهر و گربه",
      short: "جست‌وجو",
      cities: "شهرها",
      places: "محله‌ها",
      cats: "گربه‌ها",
      recent: "جست‌وجوهای اخیر",
      clearRecent: "پاک کردن جست‌وجوهای اخیر",
      in: (place, city) => `${place}، ${city}`,
      all: (count, city) => `دیدن هر ${count} مورد در ${city}`,
      none: (text) => `چیزی برای «${text}» پیدا نشد.`,
      try: "حرف‌های کمتر، املای دیگر، یا نام یک شهر یا گربه را امتحان کنید.",
      found: (count) => `${count} مورد`,
      locked: "هنوز باز نشده",
    },
  },
);
