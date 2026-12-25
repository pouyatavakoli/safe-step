import type { Landmark } from "@/features/map/city";

/** Longitude and latitude turned into a point on the board. The same sums as for the shapes. */
const at = (longitude: number, latitude: number) => [(longitude - 51.09) * 3018.87, (35.835 - latitude) * 3717.4] as const;

/** Places people know in Tehran, where they really stand. Positions come from OpenStreetMap. */
export const tehranLandmarks: Landmark[] = [
  { kind: "cablecar", at: at(51.3985, 35.81), en: "Tochal cable car", fa: "تله‌کابین توچال" },
  { kind: "palace", at: at(51.424, 35.8165), en: "Sa'dabad Palace", fa: "کاخ سعدآباد" },
  { kind: "palace", at: at(51.4733, 35.8118), en: "Niavaran Palace", fa: "کاخ نیاوران" },
  {
    kind: "mound", at: at(51.4495, 35.7934), en: "Gheytarieh hills", fa: "تپه‌های قیطریه",
    ancient: { en: "In the Iron Age, around 3,000 years ago or more, people were buried here with fine grey pots.", fa: "در عصر آهن، حدود ۳۰۰۰ سال پیش یا بیشتر، مردم را اینجا با کوزه‌های خاکستری زیبا به خاک می‌سپردند." },
  },
  // No tile covers the water itself, so the lake belongs to its shore.
  { kind: "lake", slug: "daryacheh", at: at(51.2121, 35.7462), en: "Chitgar Lake", fa: "دریاچهٔ چیتگر" },
  { kind: "bridge", at: at(51.4202, 35.7543), en: "Tabiat Bridge", fa: "پل طبیعت" },
  { kind: "milad", at: at(51.3753, 35.7447), en: "Milad Tower", fa: "برج میلاد" },
  { kind: "stadium", at: at(51.2756, 35.7245), en: "Azadi Stadium", fa: "ورزشگاه آزادی" },
  { kind: "gate", at: at(51.3957, 35.702), en: "University of Tehran gate", fa: "سردر دانشگاه تهران" },
  { kind: "theatre", at: at(51.4053, 35.7007), en: "City Theatre", fa: "تئاتر شهر" },
  { kind: "azadi", at: at(51.3381, 35.6997), en: "Azadi Tower", fa: "برج آزادی" },
  { kind: "plane", at: at(51.312, 35.6892), en: "Mehrabad Airport", fa: "فرودگاه مهرآباد" },
  {
    kind: "museum", at: at(51.4146, 35.6871), en: "National Museum of Iran", fa: "موزهٔ ملی ایران",
    ancient: { en: "Its doorway copies a palace arch of the Persian empire. Inside are stone reliefs from Persepolis.", fa: "سردر آن از طاق کاخ‌های ایران باستان الگو گرفته است و درونش سنگ‌نگاره‌های تخت جمشید نگهداری می‌شود." },
  },
  { kind: "golestan", at: at(51.4206, 35.6804), en: "Golestan Palace", fa: "کاخ گلستان" },
  { kind: "bazaar", at: at(51.4232, 35.6717), en: "Grand Bazaar", fa: "بازار بزرگ" },
  { kind: "station", at: at(51.3978, 35.6581), en: "Tehran Railway Station", fa: "ایستگاه راه‌آهن تهران" },
  {
    kind: "spring", at: at(51.4454, 35.607), en: "Cheshmeh Ali", fa: "چشمه‌علی",
    ancient: { en: "People settled beside this spring more than 7,000 years ago. They made red pots with black drawings.", fa: "بیش از ۷۰۰۰ سال پیش مردم کنار این چشمه ساکن شدند. آن‌ها سفال قرمز با نقش سیاه می‌ساختند." },
  },
  { kind: "tower", at: at(51.4456, 35.6007), en: "Toghrol Tower", fa: "برج طغرل" },
];
