import type { Cat, CatActivity, CatShop, PlaceRef } from "@/lib/types";

export const maxCatName = 20;
/** Letters in any script, numbers, spaces and a few marks. This keeps out links and codes. */
export const catNamePattern = /^[\p{L}\p{M}\p{N} '’.\u200c-]+$/u;

export const priceOf = (shop: CatShop, breed: string, days: number) =>
  (shop.cats.find((cat) => cat.breed === breed)?.weekly_price ?? 0) * (shop.stays.find((stay) => stay.days === days)?.weeks_paid ?? 0);

export const activities: CatActivity[] = ["sleep", "walk", "groom", "play", "guard"];

/** Full days until a moment, counting the day that has started. 0 when it has passed. */
export const daysUntil = (iso: string, now = Date.now()) => Math.max(0, Math.ceil((new Date(iso).getTime() - now) / 86_400_000));

/** The shop, with a neighbourhood already chosen. */
export const catHomeLink = ({ city_slug, neighborhood_slug }: PlaceRef) => `/cats?city=${city_slug}&place=${neighborhood_slug}`;

/** The shop, with the choices of a cat filled in. */
export function catLink(cat: Pick<Cat, "breed" | "name" | "city_slug" | "neighborhood_slug" | "activity"> & { anonymous?: boolean }, days?: number): string {
  const choices = new URLSearchParams({ cat: cat.breed, name: cat.name, city: cat.city_slug, place: cat.neighborhood_slug, does: cat.activity });
  if (days) choices.set("days", String(days));
  if (cat.anonymous) choices.set("unnamed", "1");
  return `/cats?${choices}`;
}

/** The gift form, with its choices filled in. */
export const giveLink = (amount: number, anonymous: boolean) => `/cats/give?amount=${amount}${anonymous ? "&unnamed=1" : ""}`;

/** A person's own cats, with the window to add time open. */
export const timeLink = (cat: Pick<Cat, "id">, days: number) => `/account?tab=cats&cat=${cat.id}&days=${days}`;
