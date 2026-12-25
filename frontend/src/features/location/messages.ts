import { defineMessages } from "@/lib/i18n";
import type { Failure } from "./locate";

export const locationMessages = defineMessages(
  {
    button: "Show where I am",
    looking: "Looking for you…",
    here: "You are here",
    buildingTitle: (place: string) => `We are still building ${place}`,
    buildingLead: "This part of the map is waiting for its first local reviews. It opens as soon as people who know it have checked it.",
    outsideTitle: "Your city is not on the map yet",
    outsideLead: "We open one city at a time. Until yours is ready, look around in the open ones.",
    both: (place: string, city: string) => `${place}, ${city}`,
    openCities: "Open cities",
    failTitle: { refused: "SafeStep may not see your location", slow: "Finding you takes too long", missing: "Your location is not available" } satisfies Record<Failure, string>,
    failLead: {
      refused: "Allow location for this site in the settings of your browser, then try again.",
      slow: "Go near a window or outside, then try again.",
      missing: "Turn on location on your device, then try again.",
    } satisfies Record<Failure, string>,
    private: "Your location stays on this device. We never send or save it.",
    again: "Try again",
  },
  {
    fa: {
      button: "نشان بده کجا هستم",
      looking: "در حال یافتن شما…",
      here: "شما اینجا هستید",
      buildingTitle: (place) => `هنوز در حال ساختن ${place} هستیم`,
      buildingLead: "این بخش از نقشه منتظر نخستین نظرهای اهالی است. به محض اینکه کسانی که آن را می‌شناسند بررسی‌اش کنند، باز می‌شود.",
      outsideTitle: "شهر شما هنوز روی نقشه نیست",
      outsideLead: "هر بار یک شهر را باز می‌کنیم. تا شهر شما آماده شود، در شهرهای باز گشتی بزنید.",
      both: (place, city) => `${place}، ${city}`,
      openCities: "شهرهای باز",
      failTitle: { refused: "سیف‌استپ اجازهٔ دیدن موقعیت شما را ندارد", slow: "یافتن شما بیش از حد طول کشید", missing: "موقعیت شما در دسترس نیست" },
      failLead: {
        refused: "در تنظیمات مرورگر، دسترسی این سایت به موقعیت را مجاز کنید و دوباره تلاش کنید.",
        slow: "نزدیک پنجره یا بیرون بروید و دوباره تلاش کنید.",
        missing: "موقعیت‌یاب دستگاه را روشن کنید و دوباره تلاش کنید.",
      },
      private: "موقعیت شما روی همین دستگاه می‌ماند. ما آن را نمی‌فرستیم و ذخیره نمی‌کنیم.",
      again: "تلاش دوباره",
    },
  },
);
