import type { MapArea } from "@/lib/types";

export const maxName = 100;
/** The API adds at most this many neighbourhoods in one step. */
export const maxPlaces = 500;

export const isName = (name: string) => name.trim() !== "" && [...name.trim()].length <= maxName;
export const isSlug = (slug: string) => /^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(slug) && slug.length <= maxName;
/** Suggests an address name. Names in other alphabets give nothing, and the admin types one. */
export const slugFrom = (name: string) =>
  name
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .toLowerCase()
    .replace(/['’]/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");

export type NewPlace = { /** Counted from 1. */ line: number; name: string; slug: string; problem?: "name" | "slug" | "twice" | "exists" };

/** Reads one neighbourhood from each line: `Name`, or `Name | address-name`. Empty lines do not count. */
export function readPlaces(text: string, existing: readonly Pick<MapArea, "slug" | "name">[]): NewPlace[] {
  const [names, slugs] = [new Set(existing.map((area) => area.name)), new Set(existing.map((area) => area.slug))];
  const [newNames, newSlugs] = [new Set<string>(), new Set<string>()];
  return text.split("\n").flatMap((row, i) => {
    if (!row.trim()) return [];
    const at = row.lastIndexOf("|");
    const name = (at < 0 ? row : row.slice(0, at)).trim();
    const slug = at < 0 ? slugFrom(name) : row.slice(at + 1).trim();
    const problem = !isName(name) ? "name" : !isSlug(slug) ? "slug" : names.has(name) || slugs.has(slug) ? "exists" : newNames.has(name) || newSlugs.has(slug) ? "twice" : undefined;
    newNames.add(name);
    newSlugs.add(slug);
    return [{ line: i + 1, name, slug, problem }];
  });
}
