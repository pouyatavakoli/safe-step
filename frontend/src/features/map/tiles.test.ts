import { expect, it } from "vitest";
import { contains } from "./geometry";
import { tileCity } from "./tiles";

const areas = (count: number) => Array.from({ length: count }, (_, i) => ({ slug: `place-${i}`, name: `Place ${i}` }));

it("gives every place its own tile, and none overlap", () => {
  for (const count of [1, 2, 7, 60]) {
    const { places } = tileCity(`city-${count}`, areas(count));
    expect(new Set(places.map((place) => place.slug)).size).toBe(count);
    for (const place of places) {
      // A little inside each corner, and the middle.
      const inside = [place.centre, ...place.rings[0]!.map(([x, y]) => [x * 0.98 + place.centre[0] * 0.02, y * 0.98 + place.centre[1] * 0.02] as const)];
      for (const point of inside) expect(places.filter((other) => contains(other.rings[0]!, point)).map((other) => other.slug)).toEqual([place.slug]);
    }
  }
});

it("does not depend on the order of the list", () => {
  const layout = (slug: string, list: ReturnType<typeof areas>) => tileCity(slug, list).places;
  expect(layout("one", areas(12))).toEqual(layout("two", areas(12).reverse()));
});

it("keeps the same board while the places stay the same", () => {
  const first = tileCity("steady", areas(3));
  expect(tileCity("steady", areas(3).reverse())).toBe(first);
  expect(tileCity("steady", areas(4))).not.toBe(first);
});
