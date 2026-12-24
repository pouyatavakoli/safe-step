import { defineMessages } from "@/lib/i18n";

/** Names for the choices that come with the site. Choices that admins add later use the label they typed. */
export const safetyMessages = defineMessages<{
  title: string; empty: string; confirmed: string; agree: (n: string) => string; disagree: (n: string) => string; names: Record<string, string>;
}>(
  {
    title: "What people noticed",
    empty: "No safety notes yet.",
    confirmed: "Confirmed",
    agree: (n) => `${n} agree`,
    disagree: (n) => `${n} disagree`,
    names: {},
  },
  {
    fa: {
      title: "آنچه مردم دیده‌اند",
      empty: "هنوز یادداشت امنیتی نوشته نشده است.",
      confirmed: "تأییدشده",
      agree: (n) => `${n} نفر موافق`,
      disagree: (n) => `${n} نفر مخالف`,
      names: {
        lighting: "نور",
        well_lit: "روشن",
        poorly_lit: "کم‌نور",
        dark: "تاریک",
        crowd: "شلوغی",
        busy: "شلوغ",
        quiet: "خلوت",
        empty: "خالی",
        time: "زمان روز",
        day: "روز",
        evening: "عصر",
        night: "شب",
      },
    },
  },
);
