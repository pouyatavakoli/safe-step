import type { Horizon, Landmark } from "@/features/map/city";

/** Longitude and latitude turned into a point on the board. The same sums as for the shapes. */
const at = (longitude: number, latitude: number) => [(longitude - 52.36) * 5000, (29.79 - latitude) * 5752.75] as const;

/** Places people know in Shiraz, where they really stand. Positions come from OpenStreetMap. */
export const shirazLandmarks: Landmark[] = [
  // The old village lies just outside the map, at the end of this road.
  { kind: "village", slug: "north-golestan", at: at(52.392, 29.757), en: "Road to Ghalat village", fa: "جادهٔ روستای قلات" },
  { kind: "station", at: at(52.4314, 29.7641), slug: "north-golestan", en: "Shiraz Railway Station", fa: "ایستگاه راه‌آهن شیراز" },
  { kind: "eram", at: at(52.5257, 29.6357), slug: "eram", en: "Eram Garden", fa: "باغ ارم" },
  { kind: "qurangate", at: at(52.5619, 29.6356), slug: "darvazeh-ghoran", en: "Quran Gate", fa: "دروازه قرآن" },
  { kind: "hafez", at: at(52.5585, 29.6258), en: "Tomb of Hafez", fa: "آرامگاه حافظ" },
  { kind: "saadi", at: at(52.5831, 29.6225), slug: "saadi-town", en: "Tomb of Saadi", fa: "آرامگاه سعدی" },
  { kind: "arg", at: at(52.5447, 29.6176), en: "Citadel of Karim Khan", fa: "ارگ کریم‌خان" },
  { kind: "bazaar", at: at(52.5459, 29.6143), en: "Vakil Bazaar", fa: "بازار وکیل" },
  { kind: "mirrorshrine", at: at(52.5434, 29.6096), en: "Shah Cheragh", fa: "شاهچراغ" },
  { kind: "pinkmosque", at: at(52.5485, 29.6085), en: "Nasir ol-Molk Mosque", fa: "مسجد نصیرالملک" },
  { kind: "plane", at: at(52.5876, 29.5415), en: "Shiraz Airport", fa: "فرودگاه شیراز" },
  {
    kind: "fortress", at: at(52.6248, 29.5845), slug: "ghasr-e-abu-nasr", en: "Ghasr-e Abu Nasr", fa: "قصر ابونصر",
    ancient: {
      en: "A fortress from the time of the Sasanian kings. Its stone doorways are older: people carried them here from Persepolis.",
      fa: "دژی از روزگار شاهان ساسانی. درگاه‌های سنگی آن کهن‌ترند و مردم آن‌ها را از تخت جمشید به اینجا آورده‌اند.",
    },
  },
];

/** The middle of Shiraz, from where the directions and distances count. */
const [middleX, middleY] = at(52.54, 29.62);
const towards = (longitude: number, latitude: number, share: number) => {
  const [x, y] = at(longitude, latitude);
  return [middleX + (x - middleX) * share, middleY + (y - middleY) * share] as const;
};

export const shirazHorizon: Horizon[] = [
  { kind: "cyrus", at: towards(53.1671, 30.194, 0.15), en: "Tomb of Cyrus", fa: "آرامگاه کوروش", kilometres: 90 },
  { kind: "persepolis", at: towards(52.8904, 29.9352, 0.165), en: "Persepolis", fa: "تخت جمشید", kilometres: 50 },
];
