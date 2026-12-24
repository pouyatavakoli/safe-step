import { defineMessages } from "@/lib/i18n";

/** Translations of the choices that come with the site. A choice that an admin adds or renames shows as they typed it. */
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
        Lighting: "نور",
        "Well lit": "روشن",
        "Poorly lit": "کم‌نور",
        Dark: "تاریک",
        Crowd: "شلوغی",
        Busy: "شلوغ",
        Quiet: "خلوت",
        Empty: "خالی",
        "Time of day": "زمان روز",
        Day: "روز",
        Evening: "عصر",
        Night: "شب",
      },
    },
  },
);
