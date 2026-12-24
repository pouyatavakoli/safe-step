import { defineMessages } from "@/lib/i18n";

export const cityMessages = defineMessages(
  {
    title: "Cities",
    lead: "We open one city at a time, once people who live there have checked it.",
    open: (n: string) => `${n} neighbourhoods open`,
    visit: "Explore the map",
    locked: "Not open yet",
  },
  {
    fa: {
      title: "شهرها",
      lead: "هر بار یک شهر را باز می‌کنیم، وقتی اهالی آن را بررسی کرده باشند.",
      open: (n) => `${n} محلهٔ باز`,
      visit: "گشت در نقشه",
      locked: "هنوز باز نشده",
    },
  },
);
