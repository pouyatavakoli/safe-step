import type { Landmark } from "@/features/map/city";

/** Longitude and latitude turned into a point on the board. The same sums as for the shapes. */
const at = (longitude: number, latitude: number) => [(longitude - 48.43) * 6923.08, (34.895 - latitude) * 8431.72] as const;

/** Places people know in Hamedan, where they really stand. Positions come from OpenStreetMap. */
export const hamedanLandmarks: Landmark[] = [
  { kind: "station", at: at(48.6199, 34.8693), en: "Hamedan Railway Station", fa: "ایستگاه راه‌آهن همدان", slug: "railway-station" },
  { kind: "plane", at: at(48.548, 34.868), en: "Hamedan Airport", fa: "فرودگاه همدان", slug: "hamedan-airport" },
  { kind: "babataher", at: at(48.5087, 34.8091), en: "Tomb of Baba Taher", fa: "آرامگاه باباطاهر" },
  {
    kind: "sevenwalls", at: at(48.5157, 34.8068), en: "Hegmataneh", fa: "هگمتانه",
    ancient: {
      en: "Ecbatana, the capital of the Medes. Herodotus wrote of seven round walls, each higher than the last, and the two inside shone with silver and gold.",
      fa: "هگمتانه، پایتخت مادها. هرودوت از هفت دیوار تودرتو نوشته است که هر یک بلندتر از دیگری بود و دو دیوار درونی با نقره و طلا می‌درخشید.",
    },
  },
  { kind: "alavian", at: at(48.5105, 34.804), en: "Alavian Dome", fa: "گنبد علویان" },
  { kind: "plaza", slug: "shohada-street", at: at(48.5149, 34.7985), en: "Emam Khomeini Square", fa: "میدان امام خمینی" },
  { kind: "shrine", at: at(48.5128, 34.798), en: "Tomb of Esther and Mordechai", fa: "آرامگاه استر و مردخای" },
  { kind: "avicenna", at: at(48.5131, 34.7915), en: "Tomb of Avicenna", fa: "آرامگاه بوعلی سینا" },
  {
    kind: "stonelion", at: at(48.5242, 34.7861), en: "Stone Lion", fa: "شیر سنگی",
    ancient: {
      en: "One of two lions that guarded a gate of the old city. Many date it to the 4th century BC, the time of Alexander.",
      fa: "یکی از دو شیری که نگهبان دروازهٔ شهر کهن بودند. بسیاری آن را از سدهٔ چهارم پیش از میلاد و روزگار اسکندر می‌دانند.",
    },
  },
  {
    kind: "inscription", at: at(48.4374, 34.7624), en: "Ganjnameh inscriptions", fa: "سنگ‌نوشته‌های گنجنامه", slug: "ganjnameh",
    ancient: {
      en: "Darius the Great and his son Xerxes had these words cut into the rock in three languages, about 2,500 years ago.",
      fa: "داریوش بزرگ و پسرش خشایارشا حدود ۲۵۰۰ سال پیش این نوشته‌ها را به سه زبان بر سنگ کندند.",
    },
  },
];
