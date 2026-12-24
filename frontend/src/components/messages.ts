import type { ApiErrorCode } from "@/lib/api";
import { defineMessages } from "@/lib/i18n";

type Shared = {
  skip: string; map: string; cities: string; about: string; login: string; register: string; logout: string; account: string;
  profile: string; settings: string; admin: string; menu: string; close: string; cancel: string; save: string; saved: string;
  loading: string; retry: string; previous: string; next: string; more: string; pageOf: (page: string, pages: string) => string; description: string;
  errors: Record<ApiErrorCode, string>;
  waitMinutes: (minutes: string) => string;
  banned: string;
  bannedUntil: (date: string) => string;
};

export const shared = defineMessages<Shared>(
  {
    skip: "Skip to content",
    map: "Map",
    cities: "Cities",
    about: "About",
    login: "Log in",
    register: "Sign up",
    logout: "Log out",
    account: "My dashboard",
    profile: "Public profile",
    settings: "Settings",
    admin: "Admin",
    menu: "Menu",
    close: "Close",
    cancel: "Cancel",
    save: "Save",
    saved: "Saved",
    loading: "Loading…",
    retry: "Try again",
    previous: "Previous",
    next: "Next",
    more: "Show more",
    pageOf: (page, pages) => `${page} of ${pages}`,
    description: "A map of Tehran's neighbourhoods, with safety scores and tips from people who know them.",
    errors: {
      invalid: "Something in the form is not right. Check it and try again.",
      unauthenticated: "Log in to do this.",
      not_allowed: "You are not allowed to do this.",
      not_found: "This no longer exists, or it is not open yet.",
      conflict: "This has already been done.",
      too_many_attempts: "Too many attempts. Try again later.",
      email_not_verified: "Verify your email first.",
      network: "We cannot reach SafeStep. Check your connection and try again.",
      internal: "Something went wrong on our side. Try again soon.",
    },
    waitMinutes: (minutes) => `Too many attempts. Try again in ${minutes} min.`,
    banned: "Your account is banned. You can read, but not write, vote or rate.",
    bannedUntil: (date) => `Your account is banned until ${date}. You can read, but not write, vote or rate.`,
  },
  {
    fa: {
      skip: "رفتن به محتوا",
      map: "نقشه",
      cities: "شهرها",
      about: "درباره",
      login: "ورود",
      register: "ثبت‌نام",
      logout: "خروج",
      account: "داشبورد من",
      profile: "نمایهٔ عمومی",
      settings: "تنظیمات",
      admin: "مدیریت",
      menu: "منو",
      close: "بستن",
      cancel: "انصراف",
      save: "ذخیره",
      saved: "ذخیره شد",
      loading: "در حال بارگذاری…",
      retry: "تلاش دوباره",
      previous: "قبلی",
      next: "بعدی",
      more: "نمایش بیشتر",
      pageOf: (page, pages) => `${page} از ${pages}`,
      description: "نقشهٔ محله‌های تهران، با امتیاز امنیت و نکته‌هایی از کسانی که آن‌ها را می‌شناسند.",
      errors: {
        invalid: "بخشی از فرم درست نیست. آن را بررسی و دوباره تلاش کنید.",
        unauthenticated: "برای این کار وارد شوید.",
        not_allowed: "اجازهٔ این کار را ندارید.",
        not_found: "این مورد دیگر وجود ندارد یا هنوز باز نشده است.",
        conflict: "این کار قبلاً انجام شده است.",
        too_many_attempts: "تعداد تلاش‌ها زیاد بود. بعداً دوباره تلاش کنید.",
        email_not_verified: "ابتدا ایمیل خود را تأیید کنید.",
        network: "به سیف‌استپ دسترسی نداریم. اتصال خود را بررسی و دوباره تلاش کنید.",
        internal: "مشکلی از سمت ما پیش آمد. کمی بعد دوباره تلاش کنید.",
      },
      waitMinutes: (minutes) => `تعداد تلاش‌ها زیاد بود. ${minutes} دقیقهٔ دیگر دوباره تلاش کنید.`,
      banned: "حساب شما مسدود است. می‌توانید بخوانید، اما نمی‌توانید بنویسید، رأی یا امتیاز بدهید.",
      bannedUntil: (date) => `حساب شما تا ${date} مسدود است. می‌توانید بخوانید، اما نمی‌توانید بنویسید، رأی یا امتیاز بدهید.`,
    },
  },
);
