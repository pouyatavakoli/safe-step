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
        "What is the problem?": "مشکل چیست؟",
        "Theft or pickpocketing": "دزدی یا جیب‌بری",
        "Robbery or threats": "زورگیری یا تهدید",
        Harassment: "آزار و مزاحمت",
        "Fights or disorder": "دعوا یا بی‌نظمی",
        "Poor lighting": "نور کم",
        "Dangerous traffic": "رفت‌وآمد خطرناک",
        "Who is most at risk?": "چه کسی بیشتر در خطر است؟",
        Women: "زنان",
        "People on their own": "افراد تنها",
        "Visitors and tourists": "مسافران و گردشگران",
        "Children and teenagers": "کودکان و نوجوانان",
        "When does it happen?": "چه زمانی رخ می‌دهد؟",
        Daytime: "در روز",
        "After dark": "پس از تاریکی",
        "How serious is it?": "چقدر جدی است؟",
        "Be aware": "حواستان باشد",
        "Take care": "مراقب باشید",
        "Avoid if possible": "اگر می‌شود نروید",
        // The choices of the sample API.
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
