import { defineMessages } from "@/lib/i18n";

/** Words for stars and pictures. `names` translates the aspects that come with the site. One that an admin adds or renames shows as they typed it. */
export const reviewMessages = defineMessages<{
  names: Record<string, string>;
  outOf: (stars: string) => string;
  rate: string; rateHint: string; clear: (aspect: string) => string;
  pictures: string; picturesHint: (most: string) => string; addPictures: string; picture: (n: string, all: string) => string; openPicture: (n: string, all: string) => string; removePicture: (n: string) => string; tryPicture: (n: string) => string;
  preparing: string; sending: (ready: string, all: string) => string; ready: string;
  notPicture: string; tooBig: string; tooMany: (most: string) => string; tooManyWaiting: string; offline: string;
  missing: string; openAddress: string;
}>(
  {
    names: {},
    outOf: (stars) => `${stars} out of 5`,
    rate: "Rate what you know",
    rateHint: "1 is the worst, 5 is the best. Leave out what you do not know.",
    clear: (aspect) => `Clear ${aspect}`,
    pictures: "Pictures",
    picturesHint: (most) => `Up to ${most}. We remove hidden details, such as where a picture was taken.`,
    addPictures: "Add pictures",
    picture: (n, all) => `Picture ${n} of ${all}`,
    openPicture: (n, all) => `Open picture ${n} of ${all}`,
    removePicture: (n) => `Remove picture ${n}`,
    tryPicture: (n) => `Send picture ${n} again`,
    preparing: "On its way…",
    sending: (ready, all) => `Pictures ready: ${ready} of ${all}`,
    ready: "Ready",
    notPicture: "We cannot read this file as a picture. Try a JPEG or PNG.",
    tooBig: "This picture is too big. Try a smaller one.",
    tooMany: (most) => `A review holds ${most} pictures. We left out the rest.`,
    tooManyWaiting: "You sent many pictures without publishing them. Publish with fewer, or try again tomorrow.",
    offline: "No connection, so this picture was not sent.",
    missing: "This picture cannot be shown.",
    openAddress: "Open the picture's address",
  },
  {
    fa: {
      names: {
        "Daytime safety": "امنیت در روز",
        "Night safety": "امنیت در شب",
        "Phone safety": "امنیت تلفن همراه",
        "Safe from theft": "امنیت از سرقت",
        "Comfortable alone": "راحتی در تنهایی",
        "Free from harassment": "امنیت از آزار و مزاحمت",
        "Street lighting": "روشنایی خیابان",
        "Traffic safety": "ایمنی رفت‌وآمد",
      },
      outOf: (stars) => `${stars} از ۵`,
      rate: "به آنچه می‌شناسید امتیاز بدهید",
      rateHint: "۱ بدترین و ۵ بهترین است. آنچه را نمی‌دانید خالی بگذارید.",
      clear: (aspect) => `پاک کردن ${aspect}`,
      pictures: "عکس‌ها",
      picturesHint: (most) => `حداکثر ${most} عکس. جزئیات پنهان عکس، مانند جای گرفتن آن، را حذف می‌کنیم.`,
      addPictures: "افزودن عکس",
      picture: (n, all) => `عکس ${n} از ${all}`,
      openPicture: (n, all) => `باز کردن عکس ${n} از ${all}`,
      removePicture: (n) => `برداشتن عکس ${n}`,
      tryPicture: (n) => `فرستادن دوبارهٔ عکس ${n}`,
      preparing: "در حال فرستادن…",
      sending: (ready, all) => `عکس آماده: ${ready} از ${all}`,
      ready: "آماده",
      notPicture: "این پرونده را نمی‌توانیم به‌عنوان عکس بخوانیم. JPEG یا PNG را امتحان کنید.",
      tooBig: "این عکس بیش از حد بزرگ است. عکس کوچک‌تری را امتحان کنید.",
      tooMany: (most) => `هر نقد ${most} عکس جا دارد. بقیه را کنار گذاشتیم.`,
      tooManyWaiting: "عکس‌های زیادی فرستاده‌اید که منتشر نشده‌اند. با عکس کمتری منتشر کنید یا فردا دوباره تلاش کنید.",
      offline: "اتصال ندارید و این عکس فرستاده نشد.",
      missing: "این عکس را نمی‌توان نشان داد.",
      openAddress: "باز کردن نشانی عکس",
    },
  },
);
