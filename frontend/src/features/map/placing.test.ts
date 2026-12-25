import { describe, expect, it } from "vitest";
import hamedan from "@/features/cities/maps/hamedan";
import shiraz from "@/features/cities/maps/shiraz";
import tehran from "@/features/cities/maps/tehran";
import { openSlugs } from "@/sample/data";
import { edgeDistance } from "./geometry";
import { arrange, overlap, placeLandmarks, tokenPoint, type Box } from "./placing";

const token = (slug: string, x: number) => ({ slug, name: slug, at: [x, 0] as const, room: 14 });
const names = (...tokens: ReturnType<typeof token>[]) => [...arrange({ tokens, zoom: 1.45 }).tokens.values()].map(({ name }) => name && Math.sign(name.y));

describe("scores and names", () => {
  it("moves a name above its score when another name is below, and hides it when both are taken", () => {
    expect(names(token("chosen-place", 0), token("other-place", 300))).toEqual([1, 1]);
    expect(names(token("chosen-place", 0), token("other-place", 30))).toEqual([1, -1]);
    expect(names(token("chosen-place", 0), token("other-place", 30), token("third-place", 60))).toEqual([1, -1, null]);
  });

  it("turns a score without room into a dot, and the first one wins", () => {
    const { tokens } = arrange({ tokens: [token("first", 0), token("second", 19), token("third", 4)], zoom: 1.45 });
    expect(["first", "second", "third"].map((slug) => tokens.get(slug)?.dot)).toEqual([false, true, undefined]);
  });
});

describe.each([tehran, hamedan, shiraz])("the map of $slug", (city) => {
  const open = city.places.filter((place) => openSlugs[city.slug]!.has(place.slug));
  const standing = placeLandmarks(city, open);

  it("keeps landmarks near their real position", () => {
    for (const { en, at } of city.landmarks) {
      const { spot } = standing.landmarks.get(en)!;
      expect(Math.hypot(spot[0] - at[0], spot[1] - at[1]), en).toBeLessThan(56);
    }
  });

  it.each([0.5, 0.8, 1.2, 2, 3.5, 6])("lets no score cover a landmark or another score at zoom %s", (zoom) => {
    const scale = Math.min(1.35, (1.45 / zoom) ** 0.6);
    const tokens = open.map((place) => ({ slug: place.slug, name: place.en, at: tokenPoint(place), room: edgeDistance(place.rings[0]!, place.centre) }));
    const layout = arrange({ tokens, landmarks: standing.landmarks, zoom });
    const boxes = tokens.flatMap(({ slug, at: [x, y] }): Box[] => {
      const { scale: own, dot } = layout.tokens.get(slug) ?? { scale: 0, dot: true };
      expect(own).toBeLessThanOrEqual(scale + 0.001);
      return dot ? [] : [{ left: x - 13 * own, right: x + 13 * own, top: y - 13 * own, bottom: y + 15 * own }];
    });
    boxes.forEach((a, i) => boxes.slice(i + 1).forEach((b) => expect(overlap(a, b)).toBeLessThan(0.07)));
    for (const [name, { box }] of standing.landmarks) if (!layout.hidden.has(name)) for (const score of boxes) expect(overlap(box, score), name).toBeLessThan(0.15);
  });

  it("shows every landmark to people who come close", () => {
    const tokens = open.map((place) => ({ slug: place.slug, name: place.en, at: tokenPoint(place), room: edgeDistance(place.rings[0]!, place.centre) }));
    expect([...arrange({ tokens, landmarks: standing.landmarks, zoom: 6 }).hidden]).toEqual([]);
  });
});
