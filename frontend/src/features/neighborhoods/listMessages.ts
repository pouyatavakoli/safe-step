import { defineMessages } from "@/lib/i18n";
import type { PlaceSort } from "./sortPlaces";

export const listMessages = defineMessages(
  {
    title: "Neighbourhoods",
    lead: (city: string) => `Every neighbourhood of ${city}, without the map.`,
    district: "District",
    everyDistrict: "All districts",
    sort: "Sort by",
    sorts: { overall: "Overall score", night: "Safest at night", theft_safety: "Safest from theft", rating_count: "Most ratings", name: "Name" } as Record<PlaceSort, string>,
    found: (n: string) => `${n} found`,
    none: "No neighbourhood matches. Try another name or district.",
    noScore: "No score yet",
  },
  {
    fa: {
      title: "محله‌ها",
      lead: (city) => `همهٔ محله‌های ${city}، بدون نقشه.`,
      district: "منطقه",
      everyDistrict: "همهٔ منطقه‌ها",
      sort: "ترتیب",
      sorts: { overall: "نمرهٔ کلی", night: "امن‌ترین در شب", theft_safety: "امن‌ترین از سرقت", rating_count: "بیشترین امتیاز", name: "نام" },
      found: (n) => `${n} مورد`,
      none: "محله‌ای پیدا نشد. نام یا منطقهٔ دیگری را امتحان کنید.",
      noScore: "هنوز نمره ندارد",
    },
  },
);
