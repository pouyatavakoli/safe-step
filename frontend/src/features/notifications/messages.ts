import { defineMessages } from "@/lib/i18n";

export const notificationMessages = defineMessages(
  {
    title: "Notifications",
    bell: (n: number, text: string) => (n ? `Notifications, ${text} new` : "Notifications"),
    empty: "Nothing new. Write about a place you know, and see who answers.",
    isNew: "New",
    reply: (name: string, place: string) => `${name} replied to you in ${place}`,
    post_removed: (place: string) => `An admin removed your post in ${place}`,
    application_approved: "Your admin application was accepted",
    application_rejected: "Your admin application was not accepted this time",
    reason: (reason: string) => `Reason: ${reason}`,
    someone: "Somebody",
  },
  {
    fa: {
      title: "اعلان‌ها",
      bell: (n, text) => (n ? `اعلان‌ها، ${text} تازه` : "اعلان‌ها"),
      empty: "چیز تازه‌ای نیست. دربارهٔ جایی که می‌شناسید بنویسید و ببینید چه کسی پاسخ می‌دهد.",
      isNew: "تازه",
      reply: (name, place) => `${name} در ${place} به شما پاسخ داد`,
      post_removed: (place) => `یک مدیر مطلب شما را در ${place} حذف کرد`,
      application_approved: "درخواست مدیریت شما پذیرفته شد",
      application_rejected: "درخواست مدیریت شما این بار پذیرفته نشد",
      reason: (reason) => `دلیل: ${reason}`,
      someone: "کسی",
    },
  },
);
