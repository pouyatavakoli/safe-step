import { defineMessages } from "@/lib/i18n";

export const cityMessages = defineMessages(
  {
    title: "Cities",
    city: "City",
    lead: "We open one city at a time, once people who live there have checked it.",
    open: (n: string) => `${n} neighbourhoods open`,
    visit: "Explore the map",
    locked: "Not open yet",
    change: (city: string) => `${city}, change city`,
    offline: "Save for offline",
    all: "See all cities",
  },
  {
    fa: {
      title: "شهرها",
      city: "شهر",
      lead: "هر بار یک شهر را باز می‌کنیم، وقتی اهالی آن را بررسی کرده باشند.",
      open: (n) => `${n} محلهٔ باز`,
      visit: "گشت در نقشه",
      locked: "هنوز باز نشده",
      change: (city) => `${city}، تغییر شهر`,
      offline: "ذخیره برای بدون اینترنت",
      all: "دیدن همهٔ شهرها",
    },
  },
);
