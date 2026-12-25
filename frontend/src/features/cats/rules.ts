import type { CatShop } from "@/lib/types";

export const maxCatName = 20;
/** Letters in any script, numbers, spaces and a few marks. This keeps out links and codes. */
export const catNamePattern = /^[\p{L}\p{M}\p{N} '’.\u200c-]+$/u;

export const priceOf = (shop: CatShop, breed: string, days: number) =>
  (shop.cats.find((cat) => cat.breed === breed)?.weekly_price ?? 0) * (shop.stays.find((stay) => stay.days === days)?.weeks_paid ?? 0);
