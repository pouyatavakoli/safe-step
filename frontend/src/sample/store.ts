import hamedan from "@/features/cities/maps/hamedan";
import shiraz from "@/features/cities/maps/shiraz";
import tehran from "@/features/cities/maps/tehran";
import type { CityMap } from "@/features/map/city";
import type { Aspect, AdminDonation, DonationEvent, ReportKind, ReportStatus, Activity, ApplicationStatus, Ban, Cat, CatBreed, City, Donation, Notification, PermissionKey, PlaceStatus, Relationship, Role } from "@/lib/types";
import * as seed from "./data";
import { pictures } from "./pictures";

export type StoredUser = {
  id: number;
  email: string;
  password: string;
  display_name: string;
  bio: string;
  is_verified: boolean;
  role: Exclude<Role, "guest">;
  post_karma: number;
  comment_karma: number;
  created_at: string;
  cities: { city_id: number; relationship: Relationship }[];
  bans: (Ban & { lifted: boolean })[];
};

export type StoredContent = {
  id: number;
  kind: "review" | "comment";
  author_id: number;
  /** Nobody but the author may learn who wrote it. */
  anonymous: boolean;
  city_slug: string;
  neighborhood_slug: string;
  parent_id: number | null;
  root_id: number | null;
  depth: number;
  title: string;
  body: string;
  aspects: { aspect_id: number; stars: number }[];
  status: "visible" | "removed" | "deleted";
  /** Votes from people who are not in the sample. */
  base_score: number;
  votes: Map<number, 1 | -1>;
  edited_at: string | null;
  created_at: string;
};

export type StoredArea = {
  id: number;
  city_slug: string;
  slug: string;
  name: string;
  status: PlaceStatus;
};

/** A picture is either kept here or stands on another site. It belongs to no review until one is published with it. */
export type StoredImage = { id: number; uploader_id: number; content_id: number | null; position: number; data: Uint8Array<ArrayBuffer> | null; url: string; created_at: string };

export type StoredNotification = Omit<Notification, "actor" | "post"> & { user_id: number; actor_id: number | null };

export type StoredCat = Omit<Cat, "owner"> & { owner_id: number; anonymous: boolean; hidden_reason: string | null; /** The owner heard that it leaves soon. */ warned: boolean };
export type StoredDonation = Omit<Donation, "cat" | "pay_url" | "deleted_reason"> & { deleted: AdminDonation["deleted"]; user_id: number; cat_id: number | null };

/** Something that happened to the cat of a donation. */
export type StoredCatEvent = DonationEvent & { cat_id: number };
export type StoredReport = { id: number; kind: ReportKind; target_id: number; reporter_id: number; reason: string; details: string; status: ReportStatus; created_at: string; decided_by: string | null; decided_at: string | null };

export type Store = {
  catEvents: StoredCatEvent[];
  nextId: number;
  users: StoredUser[];
  sessions: Map<string, { userId: number; days: number }>;
  cities: Omit<City, "open_count" | "total_count">[];
  areas: StoredArea[];
  contents: StoredContent[];
  aspects: Aspect[];
  images: StoredImage[];
  reports: StoredReport[];
  applications: { id: number; user_id: number; message: string; karma: number; status: ApplicationStatus; created_at: string }[];
  grants: { id: number; admin_id: number; key: PermissionKey; city_id: number | null }[];
  settings: Record<string, number>;
  activity: Activity[];
  notifications: StoredNotification[];
  cats: StoredCat[];
  donations: StoredDonation[];
  catPrices: Record<CatBreed, number>;
};

const day = 86_400_000;
const ago = (days: number) => new Date(Date.now() - days * day).toISOString();

/** The same number from 0 to 1 every time for the same text. */
function steady(text: string): number {
  let hash = 2166136261;
  for (const char of text) hash = Math.imul(hash ^ char.charCodeAt(0), 16777619);
  return ((hash >>> 0) % 1000) / 1000;
}

const aspectIds = Object.fromEntries(seed.aspects.map(({ key, id }) => [key, id]));
const starsOf = (stars: seed.Stars = {}) => Object.entries(stars).map(([key, value]) => ({ aspect_id: aspectIds[key]!, stars: value }));

/** What one of the reviews of a neighbourhood rates. The first three always rate day and night, and the others what comes up. */
function sampleStars(slug: string, turn: number): seed.Stars {
  const base = 2.9 + steady(slug) * 1.7;
  const rate = (key: string, shift: number) => Math.min(5, Math.max(1, Math.round(base + shift + steady(`${slug} ${key}`) * 0.8 + steady(`${slug} ${key} ${turn}`) * 1.6 - 1)));
  const shifts: seed.Stars = { day: 0.4, night: -0.8, phone: -0.6, theft: -0.4, solo: -0.3, harassment: 0, lighting: -0.2, traffic: -0.9 };
  const chosen = Object.entries(shifts).filter(([key]) => (key === "day" || key === "night" ? turn < 3 || steady(`${key} ${slug} ${turn}`) < 0.5 : steady(`${key} ${slug} ${turn}`) < 0.3));
  return Object.fromEntries(chosen.map(([key, shift]) => [key, rate(key, shift)]));
}

const bytesOf = (base64: string) => Uint8Array.from(atob(base64), (letter) => letter.charCodeAt(0));
/** Every store shows the same pictures, so they are in memory only once. */
const files = Object.fromEntries(Object.entries(pictures).map(([name, base64]) => [name, bytesOf(base64)])) as Record<seed.Picture, Uint8Array<ArrayBuffer>>;
const pictureNames = Object.keys(pictures) as seed.Picture[];

/** The cities whose shapes are ready. */
const maps: CityMap[] = [tehran, hamedan, shiraz];

export function createStore(): Store {
  let nextId = 1000;
  const id = () => nextId++;

  const areas = maps.flatMap((city) => city.places.map((n) => ({ city: city.slug, ...n }))).map((n, i): StoredArea => ({
    id: i + 1,
    city_slug: n.city,
    slug: n.slug,
    name: n.en,
    status: seed.openSlugs[n.city]?.has(n.slug) ? "open" : "locked",
  }));

  const contents: StoredContent[] = [];
  const add = (c: Partial<StoredContent> & Pick<StoredContent, "kind" | "author_id" | "city_slug" | "neighborhood_slug" | "body" | "base_score" | "created_at">) => {
    const row: StoredContent = { id: id(), parent_id: null, root_id: null, depth: 0, title: "", anonymous: false, aspects: [], status: "visible", votes: new Map(), edited_at: null, ...c };
    contents.push(row);
    return row;
  };
  const reply = (root: StoredContent, turn: number, days: number, by = seed.writers.filter((writer) => writer !== root.author_id)) =>
    add({
      kind: "comment", author_id: by[turn % by.length]!, city_slug: root.city_slug, neighborhood_slug: root.neighborhood_slug, body: seed.replies[turn % seed.replies.length]!,
      parent_id: root.id, root_id: root.id, depth: 1, base_score: Math.round(steady(`reply ${turn}`) * 14), created_at: ago(days),
    });

  // The bazaar comes first, because reports and tests point to its posts.
  const images: StoredImage[] = [];
  const attach = (root: StoredContent, names: seed.Picture[], link?: string) =>
    [...names.map((name) => ({ data: files[name], url: "" })), ...(link ? [{ data: null, url: link }] : [])].forEach((file, position) =>
      images.push({ id: 1_000_000 + images.length, uploader_id: root.author_id, content_id: root.id, position, ...file, created_at: root.created_at }),
    );
  const reported = seed.posts.map((p, i) => {
    const root = add({ kind: "review", author_id: p.author, anonymous: p.anonymous ?? false, city_slug: "tehran", neighborhood_slug: "bazaar", title: p.title ?? "", body: p.body, aspects: starsOf(p.stars), base_score: p.score, created_at: ago(p.days) });
    attach(root, p.pictures ?? [], p.link);
    if (i < 2) [6, 4].forEach((author, j) => reply(root, j, p.days - 0.5 - j * 0.1, [author]));
    return root;
  });

  // Every other place has five to eight reviews, and one has many more. They take turns, so that the newest reviews of a
  // place, of a person and of the whole site all say something different.
  const others = maps
    .flatMap((city) => city.places.map((place) => ({ ...place, city: city.slug })))
    .filter((place) => seed.openSlugs[place.city]?.has(place.slug) && place.slug !== "bazaar")
    .sort((a, b) => steady(a.city + a.slug) - steady(b.city + b.slug));
  let replyTurn = 2;
  others.forEach((place, i) => {
    const usual = 5 + Math.floor(steady(`${place.slug} posts`) * 4);
    const posts = place.slug === seed.busySlug ? 34 : usual;
    let rated = 0;
    for (let n = 0; n < posts; n++) {
      const turn = i + n * others.length;
      const text = seed.texts[turn % seed.texts.length]!;
      const named = (words: string) => words.replace("{place}", text.fa ? place.fa : place.en);
      const days = n < usual ? 0.3 + turn * 0.1 : 85 + n * 2;
      const rates = !text.talk && !(seed.unratedSlugs.has(place.slug) && rated > 0);
      const root = add({
        kind: "review", author_id: seed.writers[turn % seed.writers.length]!, city_slug: place.city, neighborhood_slug: place.slug, title: named(text.title), body: named(text.body),
        aspects: rates ? starsOf(sampleStars(place.slug, rated++)) : [], base_score: Math.round(steady(`${place.slug} ${n} votes`) ** 4 * 60) - 2, created_at: ago(days),
      });
      if (!text.talk && turn % 8 === 3) attach(root, pictureNames.slice(0, 1 + Math.floor(steady(`${turn} pictures`) * 4)));
      const answers = Math.floor(steady(`${place.slug} ${n} replies`) * 2);
      for (let j = 0; j < answers; j++) reply(root, replyTurn++, days * (0.8 - j * 0.2));
    }
  });

  const busy = contents.filter((c) => c.kind === "review" && c.neighborhood_slug === seed.busySlug);
  const { reporters, reasons, count } = seed.moreReports;
  const moreReports = Array.from({ length: count }, (_, i): StoredReport => {
    const target = busy[Math.max(0, i - 1)]!;
    const others = reporters.filter((reporter) => reporter !== target.author_id);
    return { id: 0, kind: "post", target_id: target.id, reporter_id: others[i % others.length]!, reason: reasons[i % reasons.length]!, details: "", status: "open", created_at: ago(5 + i * 0.4), decided_by: null, decided_at: null };
  });

  // The newest replies in the bazaar are news for the people they answer.
  const notifications = contents
    .filter((c) => c.neighborhood_slug === "bazaar" && c.parent_id !== null)
    .map((c) => ({ reply: c, post: contents.find((p) => p.id === c.parent_id)! }))
    .filter(({ reply, post }) => reply.author_id !== post.author_id)
    .map(({ reply, post }, i): StoredNotification => ({
      id: id(), user_id: post.author_id, actor_id: reply.author_id, kind: "reply", read: i > 1, created_at: reply.created_at,
      content_id: post.id, place: { city_slug: post.city_slug, neighborhood_slug: post.neighborhood_slug }, text: reply.body.slice(0, 140),
    }));

  const cats = seed.cats.map((cat): StoredCat => ({
    id: id(), owner_id: cat.owner, breed: cat.breed, name: cat.name, city_slug: cat.city, neighborhood_slug: cat.slug, activity: cat.activity, anonymous: cat.anonymous ?? false,
    ends_at: new Date(Date.now() + cat.daysLeft * day).toISOString(), hidden_reason: null, warned: false,
  }));
  const donations = cats.map((cat, i): StoredDonation => ({
    id: id(), user_id: cat.owner_id, kind: "cat", status: "paid", deleted: null, amount: seed.catPrices[cat.breed] * 7, days: 90, anonymous: cat.anonymous, cat_id: cat.id, created_at: ago(90 - seed.cats[i]!.daysLeft),
  }));
  donations.push({ id: id(), user_id: 4, kind: "gift", status: "paid", deleted: null, amount: 200_000, days: null, anonymous: false, cat_id: null, created_at: ago(3) });
  donations.push({ id: id(), user_id: 6, kind: "gift", status: "failed", deleted: null, amount: 50_000, days: null, anonymous: true, cat_id: null, created_at: ago(2) });

  return {
    catEvents: [],
    notifications,
    cats,
    donations,
    catPrices: { ...seed.catPrices },
    users: seed.users.map((u) => ({
      id: u.id,
      email: u.email,
      password: seed.samplePassword,
      display_name: u.name,
      bio: u.bio ?? "",
      is_verified: u.verified ?? true,
      role: u.role ?? "user",
      post_karma: u.karma[0],
      comment_karma: u.karma[1],
      created_at: `${u.joined}T09:00:00.000Z`,
      cities: [{ city_id: 1, relationship: "resident" }],
      bans: u.banned ? [{ id: id(), reason: "Unkind replies", starts_at: ago(1), ends_at: new Date(Date.now() + 7 * day).toISOString(), lifted: false }] : [],
    })),
    sessions: new Map(),
    cities: structuredClone(seed.cities),
    areas,
    contents,
    aspects: structuredClone(seed.aspects),
    images,
    reports: [
      ...seed.reports.map((r): StoredReport => ({ id: id(), kind: "post", target_id: reported[r.post]!.id, reporter_id: r.reporter, reason: r.reason, details: r.details, status: "open", created_at: ago(r.days), decided_by: null, decided_at: null })),
      ...moreReports.map((r) => ({ ...r, id: id() })),
    ],
    applications: seed.applications.map((a) => {
      const [post, comment] = seed.users.find((u) => u.id === a.user)!.karma;
      return { id: id(), user_id: a.user, message: a.message, karma: post + comment, status: "pending", created_at: ago(a.days) };
    }),
    grants: seed.adminGrants.map((g) => ({ id: id(), admin_id: g.admin, key: g.key, city_id: g.city })),
    settings: { ...seed.settings },
    activity: [{ id: id(), actor: "Arash", action: "opened", target: "Sanaei", place: { city_slug: "tehran", neighborhood_slug: "sanaei" }, created_at: ago(1) }],
    nextId,
  };
}

const stores = ((globalThis as { sampleStores?: Map<string, Store> }).sampleStores ??= new Map());
const maxStores = 200;

/** Returns the store with this name. Tests use their own names so they can run at the same time. */
export function getStore(name = "default"): Store {
  let store = stores.get(name);
  if (!store) {
    if (stores.size >= maxStores) stores.delete(stores.keys().next().value!);
    store = createStore();
    stores.set(name, store);
  }
  return store;
}
