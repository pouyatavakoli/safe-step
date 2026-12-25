/** Something that a search can open. */
export type Hit = { kind: "city"; city: string } | { kind: "place"; city: string; place: string } | { kind: "cat"; name: string; city: string; place: string };

const key = "recent-searches";
const most = 5;

export const hitKey = (hit: Hit) => [hit.kind, hit.city, "place" in hit && hit.place, "name" in hit && hit.name].filter(Boolean).join("/");

/** What somebody opened before. It stays on this device. */
export function readRecent(): Hit[] {
  try {
    const saved: unknown = JSON.parse(localStorage.getItem(key) ?? "[]");
    return Array.isArray(saved) ? (saved as Hit[]).filter((hit) => typeof hit?.city === "string" && ["city", "place", "cat"].includes(hit.kind)).slice(0, most) : [];
  } catch {
    return [];
  }
}
export function saveRecent(hits: Hit[]) {
  try {
    if (hits.length) localStorage.setItem(key, JSON.stringify(hits.slice(0, most)));
    else localStorage.removeItem(key);
  } catch {
    // Some browsers allow no storage in private windows. The search works without it.
  }
}
export const remember = (hit: Hit) => saveRecent([hit, ...readRecent().filter((old) => hitKey(old) !== hitKey(hit))]);
