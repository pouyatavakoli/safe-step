import type { CatActivity, CatBreed, CatShop, City, PermissionKey, PostKind, SafetyDimension } from "@/lib/types";

/** Invented accounts for trying the site locally. They all use this password. */
export const samplePassword = "walk-safely-1";
/** The only token that the sample reset and verify pages accept. */
export const sampleToken = "sample-token";

type SeedUser = {
  id: number;
  name: string;
  email: string;
  karma: [post: number, comment: number];
  bio?: string;
  role?: "admin" | "owner";
  verified?: boolean;
  banned?: boolean;
  joined: string;
};

export const users: SeedUser[] = [
  { id: 1, name: "Parisa", email: "owner@example.test", karma: [320, 85], role: "owner", joined: "2026-08-01" },
  { id: 2, name: "Arash", email: "admin@example.test", karma: [160, 52], role: "admin", joined: "2026-08-14" },
  { id: 3, name: "Neda", email: "neda@example.test", karma: [48, 16], bio: "Walks everywhere, even when there is a bus.", joined: "2026-09-02" },
  { id: 4, name: "Mina", email: "mina@example.test", karma: [96, 35], bio: "اهل سنگلج و عاشق کوچه‌های قدیمی", joined: "2026-08-20" },
  { id: 5, name: "Kian", email: "kian@example.test", karma: [-6, -2], banned: true, joined: "2026-11-03" },
  { id: 6, name: "Omid", email: "omid@example.test", karma: [88, 30], joined: "2026-10-11" },
  { id: 7, name: "Sara", email: "sara@example.test", karma: [12, 4], verified: false, joined: "2026-12-10" },
];

export const adminGrants: { admin: number; key: PermissionKey; city: number | null }[] = [
  { admin: 2, key: "neighborhoods.manage", city: 1 },
  { admin: 2, key: "content.moderate", city: 1 },
  { admin: 2, key: "reports.review", city: 1 },
  { admin: 2, key: "stats.view", city: 1 },
  { admin: 2, key: "users.view", city: null },
  { admin: 2, key: "users.ban", city: null },
];

export const cities: Omit<City, "open_count" | "total_count">[] = [
  { id: 1, name: "Tehran", slug: "tehran", status: "open" },
  { id: 6, name: "Hamedan", slug: "hamedan", status: "open" },
  { id: 3, name: "Shiraz", slug: "shiraz", status: "open" },
  { id: 2, name: "Isfahan", slug: "isfahan", status: "locked" },
  { id: 4, name: "Tabriz", slug: "tabriz", status: "locked" },
  { id: 5, name: "Yazd", slug: "yazd", status: "locked" },
];

/** Sample prices for a week, in toman. */
export const catPrices: Record<CatBreed, number> = { lotus: 60_000, lion: 80_000, griffin: 90_000, immortal: 80_000, scribe: 50_000, ibex: 70_000, courier: 50_000, gardener: 60_000 };
export const catStays: CatShop["stays"] = [
  { days: 7, weeks_paid: 1 },
  { days: 30, weeks_paid: 3 },
  { days: 90, weeks_paid: 7 },
];

/** Cats that already live on the map. */
export const cats: { owner: number; breed: CatBreed; name: string; city: string; slug: string; activity: CatActivity; anonymous?: boolean; daysLeft: number }[] = [
  { owner: 4, breed: "lion", name: "Kourosh", city: "tehran", slug: "tajrish", activity: "guard", daysLeft: 41 },
  { owner: 3, breed: "gardener", name: "Anar", city: "tehran", slug: "bazaar", activity: "play", daysLeft: 12 },
  { owner: 6, breed: "griffin", name: "Homa", city: "tehran", slug: "vanak", activity: "walk", daysLeft: 23 },
  { owner: 1, breed: "scribe", name: "دبیر", city: "tehran", slug: "tehran-university", activity: "sleep", anonymous: true, daysLeft: 5 },
  { owner: 2, breed: "lotus", name: "Atossa", city: "tehran", slug: "keshavarz-park-laleh", activity: "groom", daysLeft: 64 },
  { owner: 6, breed: "courier", name: "Chapar", city: "tehran", slug: "saadat-abad", activity: "walk", daysLeft: 30 },
  { owner: 4, breed: "immortal", name: "Arash", city: "hamedan", slug: "hegmataneh", activity: "guard", daysLeft: 52 },
  { owner: 2, breed: "lion", name: "Alvand", city: "hamedan", slug: "sang-e-shir", activity: "sleep", daysLeft: 18 },
  { owner: 6, breed: "scribe", name: "Shirin", city: "hamedan", slug: "ganjnameh", activity: "groom", daysLeft: 27 },
  { owner: 6, breed: "lotus", name: "Golnar", city: "shiraz", slug: "eram", activity: "sleep", daysLeft: 34 },
  { owner: 2, breed: "griffin", name: "Simorgh", city: "shiraz", slug: "darvazeh-ghoran", activity: "guard", daysLeft: 71 },
  { owner: 4, breed: "gardener", name: "Bahar", city: "shiraz", slug: "hafezieh", activity: "play", daysLeft: 9 },
];

/** The neighbourhoods that are open, for each city. */
export const openSlugs: Record<string, Set<string>> = {
  tehran: new Set(
    `tajrish zaferanieh niavaran darband elahieh gheytarieh velenjak evin gholhak vanak mirdamad mahmudieh
  jordan-park-melat yusef-abad amir-abad keshavarz-park-laleh valiasr tehran-university iranshahr behjat-abad
  abbas-abad arazi-abas-abad baharestan bazaar sanglaj ferdowsi monirieh emamzadeh-yahya pamenar darakeh
  bagh-ferdous kaveh saeei nezami-ganjavi fatemi sanaei shahrak-e-ghods saadat-abad valfajr jahad`.split(/\s+/),
  ),
  hamedan: new Set(
    `hegmataneh hegmataneh-boulevard bu-ali-tomb baba-taher emamzadeh-abdollah sang-e-shir ganjnameh abbas-abad abbas-abad-hill eram-park eram-boulevard
  shohada-street ekbatan-street shariati-street takhti-street mosalla-hill jolan hammam-e-ghaleh shahnaz pardis ostadan etemadieh kuche-meshki
  upper-saidieh lower-saidieh jahad-square bu-ali-sina-university darreh-morad-beyg honarestan farhang`.split(/\s+/),
  ),
  shiraz: new Set(
    `eram zand hafezieh darvazeh-ghoran shahcheragh-astaneh dezak shahrdari god-e-araban-darb-e-sheikh siah-sang golkub shah-dai-dabbagh-khaneh
  baharestan-hejrat darvazeh-esfahan rahnamaei ferdowsi saadi-cinema molla-sadra afif-abad ghasrodasht khold-e-barin bagh-e-takht-1 bagh-e-takht-3
  atlasi adabiat-crossroads golestan-haft-tanan neyestan-saadi saadi-town south-saadieh mahdi-abad chogia shiraz-university
  ghasr-e-abu-nasr sattarkhan neshat abiverdi`.split(/\s+/),
  ),
};

/** Open, but with too few ratings to have scores yet. */
export const unratedSlugs = new Set(["jahad", "kaveh"]);

type SeedPost = { kind: PostKind; author: number; title: string; body: string; score: number; days: number; options?: number[] };

export const posts: SeedPost[] = [
  { kind: "review", author: 3, score: 128, days: 6, title: "Lovely after sunset, bring a coat", body: "The main street stays busy until late. Side lanes get quiet after eleven." },
  { kind: "tip", author: 2, score: 86, days: 3, title: "Agree the taxi fare first", body: "Or use a ride app and skip the maths." },
  { kind: "note", author: 4, score: 41, days: 15, title: "", body: "Two lamps are out on the north side.", options: [2, 5, 9] },
  { kind: "review", author: 6, score: -3, days: 24, title: "Nice, but no parking at all", body: "Take the metro. Truly." },
  { kind: "review", author: 4, score: 57, days: 9, title: "صبح‌ها بهترین وقت است", body: "نان تازه، پیاده‌روهای خلوت و آدم‌های خوش‌برخورد." },
  { kind: "tip", author: 6, score: 33, days: 12, title: "کفش راحت بپوشید", body: "سربالایی‌ها جدی‌تر از چیزی است که روی نقشه می‌بینید." },
  { kind: "note", author: 3, score: 22, days: 2, title: "", body: "Shops are open late, so there are always people around.", options: [1, 4, 8] },
  { kind: "post", author: 2, score: 19, days: 1, title: "Where is the best tea near here?", body: "Asking for a friend. The friend is me." },
  { kind: "tip", author: 3, score: 27, days: 5, title: "Carry small notes for the bakery", body: "The card reader has moods." },
  { kind: "review", author: 6, score: 45, days: 18, title: "A quiet place to sit and read", body: "Benches under the plane trees. Bring something for the cats." },
  { kind: "tip", author: 4, score: 38, days: 7, title: "عصرها دیدنی‌تر است", body: "بعد از ساعت پنج مغازه‌ها باز می‌شوند و خیابان جان می‌گیرد." },
  { kind: "review", author: 2, score: 14, days: 21, title: "Steep, but the view pays you back", body: "Go up slowly and stop for tea on the way." },
  { kind: "post", author: 6, score: 9, days: 4, title: "Is the pedestrian bridge open again?", body: "It was closed for repairs when I last passed." },
  { kind: "review", author: 3, score: 61, days: 28, title: "Easy to walk with children", body: "Wide pavements and two playgrounds close together." },
  { kind: "tip", author: 2, score: 52, days: 11, title: "Use the metro exit on the south side", body: "It saves you two busy crossings." },
  { kind: "review", author: 4, score: 24, days: 16, title: "شلوغ اما دوست‌داشتنی", body: "آخر هفته‌ها جمعیت زیاد است، ولی همه راهنمایی می‌کنند." },
  { kind: "note", author: 6, score: 17, days: 8, title: "", body: "Hardly anyone around after the offices close.", options: [1, 5, 9] },
  { kind: "note", author: 2, score: 12, days: 10, title: "", body: "Families in the park until late.", options: [1, 4, 8] },
  { kind: "post", author: 3, score: 31, days: 13, title: "Thank you to the florist on the corner", body: "I was lost. I left with directions and a carnation." },
  { kind: "tip", author: 6, score: 20, days: 19, title: "Ask before you take photos in shops", body: "Most people say yes, and some pose." },
];

export const replies = [
  { author: 6, body: "Same here. The corner shop sells very good saffron ice cream.", score: 12 },
  { author: 4, body: "ممنون، خیلی به درد خورد.", score: 5 },
];

const options = (dimension: number, first: number, labels: [string, string][]) =>
  labels.map(([key, label], i) => ({ id: first + i, dimension_id: dimension, key, label, is_active: true, sort_order: i + 1 }));

export const dimensions: SafetyDimension[] = [
  { id: 1, key: "lighting", label: "Lighting", is_required: true, is_active: true, sort_order: 1, options: options(1, 1, [["well_lit", "Well lit"], ["poorly_lit", "Poorly lit"], ["dark", "Dark"]]) },
  { id: 2, key: "crowd", label: "Crowd", is_required: true, is_active: true, sort_order: 2, options: options(2, 4, [["busy", "Busy"], ["quiet", "Quiet"], ["empty", "Empty"]]) },
  { id: 3, key: "time", label: "Time of day", is_required: false, is_active: true, sort_order: 3, options: options(3, 7, [["day", "Day"], ["evening", "Evening"], ["night", "Night"]]) },
];

export const reports = [
  { post: 3, reporter: 4, reason: "Unkind language", details: "The replies under it are worse.", days: 1 },
  { post: 2, reporter: 6, reason: "Out of date", details: "The lamps were fixed last week.", days: 2 },
  { post: 1, reporter: 3, reason: "Spam", details: "Looks like an advert to me.", days: 4 },
];

export const applications = [
  { user: 4, message: "I live in Sanglaj and check the notes most evenings.", days: 5 },
  { user: 6, message: "Happy to help with the north of the city.", days: 3 },
];

/** Defaults from docs/RULES.md. */
export const settings: Record<string, number> = {
  trust_max: 3,
  half_life_days: 180,
  min_ratings: 3,
  min_confirmations: 3,
  ban_base_days: 1,
  max_timed_bans: 5,
  min_karma_to_apply: 100,
};
