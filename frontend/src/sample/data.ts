import type { Aspect, CatActivity, CatBreed, CatShop, City, PermissionKey } from "@/lib/types";
import { pictures } from "./pictures";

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

/** Open, but with only one rating, so their scores do not count as enough yet. */
export const unratedSlugs = new Set(["jahad", "kaveh"]);

export type Stars = { day?: number; night?: number; phone?: number; theft?: number; solo?: number; harassment?: number; lighting?: number; traffic?: number };
export type Picture = keyof typeof pictures;
type SeedPost = { author: number; title?: string; body: string; score: number; days: number; stars?: Stars; pictures?: Picture[]; /** A picture on another site, as older reviews have. */ link?: string; anonymous?: boolean };

/** The reviews of the bazaar, which the reports and tests point to. New ones go to the end. */
export const posts: SeedPost[] = [
  { author: 3, score: 128, days: 6, title: "Lovely after sunset, bring a coat", body: "The main street stays busy until late. Side lanes get quiet after eleven.", stars: { day: 5, night: 5 } },
  { author: 2, score: 86, days: 3, title: "Agree the taxi fare first", body: "Or use a ride app and skip the maths.", stars: { traffic: 2 } },
  { author: 4, score: 41, days: 15, body: "Two lamps are out on the north side.", stars: { lighting: 2, night: 3 } },
  { author: 6, score: -3, days: 24, title: "Nice, but no parking at all", body: "Take the metro. Truly.", stars: { traffic: 1, day: 4 } },
  { author: 4, score: 57, days: 9, title: "صبح‌ها بهترین وقت است", body: "نان تازه، پیاده‌روهای خلوت و آدم‌های خوش‌برخورد.", stars: { day: 5, theft: 4 } },
  { author: 6, score: 33, days: 12, title: "کفش راحت بپوشید", body: "سربالایی‌ها جدی‌تر از چیزی است که روی نقشه می‌بینید." },
  { author: 3, score: 22, days: 2, body: "Shops are open late, so there are always people around.", stars: { night: 4, lighting: 4, solo: 4 } },
  { author: 2, score: 19, days: 1, title: "Where is the best tea near here?", body: "Asking for a friend. The friend is me." },
  { author: 6, score: 40, days: 4, body: "Lovely but watch your phone.", stars: { night: 5, phone: 3 } },
  { author: 3, score: 0, days: 30, body: "", stars: { day: 4, night: 3, theft: 4, solo: 4 }, anonymous: true },
  { author: 4, score: 12, days: 5, body: "The lane behind the gate, and the tea at the end of it.", stars: { day: 4 }, pictures: ["lane", "tea"], link: "/share/tehran-en.jpg" },
  { author: 2, score: 6, days: 8, body: "Hold your bag in front of you when it is crowded.", stars: { phone: 3, theft: 3 } },
  { author: 3, score: 9, days: 11, body: "Somebody reached for my phone on the metro stairs.", stars: { phone: 2 } },
];

/** The people who write in every other neighbourhood. */
export const writers = [2, 3, 4, 6];

/**
 * What people write elsewhere, in turn. `{place}` becomes the name of the neighbourhood. The number of texts must be
 * odd: then each of the four writers uses all of them before one comes back.
 */
export const texts: { title: string; body: string; fa?: true; /** A question or a message, which rates nothing. */ talk?: true }[] = [
  { title: "A quiet place to sit and read", body: "Benches under the plane trees. Bring something for the cats." },
  { title: "Carry small notes for the bakery", body: "The card reader has moods." },
  { title: "", body: "Families in the park until late." },
  { fa: true, title: "شلوغ اما دوست‌داشتنی", body: "آخر هفته‌ها جمعیت زیاد است، ولی همه راهنمایی می‌کنند." },
  { talk: true, title: "Is there a pharmacy open at night in {place}?", body: "Nothing serious. I like to know before I need it." },
  { title: "{place} surprised me", body: "I came for ten minutes and stayed for lunch." },
  { fa: true, title: "عصرها دیدنی‌تر است", body: "بعد از ساعت پنج مغازه‌ها باز می‌شوند و خیابان جان می‌گیرد." },
  { title: "", body: "Hardly anyone around after the offices close." },
  { title: "Easy to walk with children", body: "Wide pavements and two playgrounds close together." },
  { talk: true, title: "Thank you to the florist on the corner", body: "I was lost. I left with directions and a carnation." },
  { title: "Ask before you take photos in shops", body: "Most people say yes, and some pose." },
  { fa: true, title: "{place} برای پیاده‌روی عالی است", body: "درخت‌ها سایه می‌اندازند و هر چند قدم یک نیمکت هست." },
  { title: "", body: "The lamps by the bus stop work again." },
  { title: "Steep, but the view pays you back", body: "Go up slowly and stop for tea on the way." },
  { title: "Cross at the lights in {place}", body: "It takes a minute longer and is much calmer." },
  { talk: true, fa: true, title: "کسی کلید پیدا نکرده؟", body: "دیروز نزدیک میدان افتاد. جاکلیدی‌اش یک انار سرخ است." },
  { title: "Friendly, even at rush hour", body: "Someone carried my suitcase up the steps before I could ask." },
  { fa: true, title: "کفش راحت بپوشید", body: "سربالایی‌ها جدی‌تر از چیزی است که روی نقشه می‌بینید." },
  { title: "", body: "One dark stretch behind the school. The main street is fine." },
  { title: "Come early for warm bread", body: "By nine the queue goes round the corner." },
  { talk: true, title: "Is the footbridge open again?", body: "It was closed for repairs when I last passed." },
  { fa: true, title: "بوی نان، صدای دوچرخه", body: "صبح زود بیایید تا محله را همان‌طور ببینید که اهالی‌اش می‌بینند." },
  { title: "Keep some water with you in summer", body: "There is little shade between noon and four." },
  { fa: true, title: "", body: "تا دیروقت خانواده‌ها بیرون‌اند و خیابان روشن است." },
  { title: "Good for an evening walk", body: "The bookshop stays open late and the owner recommends well." },
  { talk: true, title: "Which bus goes to {place} after ten?", body: "The timetable at the stop has faded away." },
  { title: "Pretty lanes, narrow pavements", body: "With a pushchair, stay on the main street." },
  { fa: true, title: "قبل از سوار شدن، کرایه را بپرسید", body: "راننده‌ها معمولاً خودشان می‌گویند، ولی پرسیدن خیال را راحت می‌کند." },
  { title: "", body: "Busy with students in the afternoon." },
  { title: "I felt at home in {place}", body: "On the second day the greengrocer already knew my order." },
  { title: "Save the address in Persian", body: "Show it to the driver and everything gets easier." },
  { talk: true, fa: true, title: "بهترین فالودهٔ {place} کجاست؟", body: "دو نفر دو جای مختلف گفته‌اند و هر دو خیلی مطمئن بودند." },
  { title: "Calm in the morning, lively at night", body: "Choose the hour that suits you." },
  { title: "", body: "Quiet on Friday mornings, and everything is closed." },
  { title: "Take the wide street back after dark", body: "The short way is lovely by day and badly lit at night." },
  { fa: true, title: "محله‌ای آرام با همسایه‌های خوب", body: "گربه‌ها هم این را می‌دانند و همه‌جا خوابیده‌اند." },
  { talk: true, title: "Found a blue umbrella", body: "It waits for you at the stationery shop." },
  { title: "Worth the detour", body: "The old houses have doors you will want to draw." },
  { fa: true, title: "برای عکس گرفتن، غروب بیایید", body: "نور روی دیوارهای آجری می‌افتد و همه‌چیز طلایی می‌شود." },
  { fa: true, title: "", body: "چراغ کوچهٔ کنار پارک خاموش است." },
  { title: "Simple, clean and easy to find", body: "The signs in {place} are in both languages." },
];

export const replies = [
  "Same here. The corner shop sells very good saffron ice cream.",
  "ممنون، خیلی به درد خورد.",
  "I went yesterday and you are right.",
  "Good to know before the weekend.",
  "من هم همین را دیدم.",
  "It depends on the day, but mostly yes.",
  "Try the street behind it too.",
  "چه خوب که نوشتید.",
  "Thank you, this saved my evening.",
  "Still true this week.",
  "دفعهٔ بعد حتماً امتحان می‌کنم.",
];

/** The same as in docs/RULES.md. */
export const aspects: Aspect[] = (
  [
    ["day", "Daytime safety"],
    ["night", "Night safety"],
    ["phone", "Phone safety"],
    ["theft", "Safe from theft"],
    ["solo", "Comfortable alone"],
    ["harassment", "Free from harassment"],
    ["lighting", "Street lighting"],
    ["traffic", "Traffic safety"],
  ] as const
).map(([key, label], i) => ({ id: i + 1, key, label, is_active: true, sort_order: i + 1 }));

/** A neighbourhood with so many reviews that its list has more than one part. */
export const busySlug = "vanak";

export const reports = [
  { post: 3, reporter: 4, reason: "Unkind language", details: "The replies under it are worse.", days: 1 },
  { post: 2, reporter: 6, reason: "Out of date", details: "The lamps were fixed last week.", days: 2 },
  { post: 1, reporter: 3, reason: "Spam", details: "Looks like an advert to me.", days: 4 },
];

/** Reports about reviews of the busy neighbourhood, so that the list of reports has more than one page. Each goes to the next review, and two people report the first. */
export const moreReports = { reporters: [1, 2, 3, 4, 6], reasons: ["Spam", "Out of date", "Unkind language", "Not about this place"], count: 24 };

export const applications = [
  { user: 4, message: "I live in Sanglaj and check the notes most evenings.", days: 5 },
  { user: 6, message: "Happy to help with the north of the city.", days: 3 },
];

/** Defaults from docs/RULES.md. */
export const settings: Record<string, number> = {
  trust_max: 3,
  half_life_days: 180,
  min_ratings: 3,
  ban_base_days: 1,
  max_timed_bans: 5,
  min_karma_to_apply: 100,
};
