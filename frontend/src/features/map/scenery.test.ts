import { describe, expect, it } from "vitest";
import { centreOn, fit, keepNear, zoomAt } from "./camera";
import hamedan from "@/features/cities/maps/hamedan";
import tehran from "@/features/cities/maps/tehran";
import { emblemNames } from "./emblems";
import { contains, edgeDistance, liftAt, project } from "./geometry";
import { carving, confidenceDots, mountains, parkTaxi, scatter, standClear } from "./scenery";
import { layoutTokens } from "./tokens";

const { find: findPlace, landmarksIn, places } = tehran;

describe("scenery", () => {
  it("gives a tile the same drawings on every visit", () => {
    const place = findPlace("tajrish")!;
    expect(scatter(place)).toEqual(scatter(place));
    expect(scatter(place).length).toBeGreaterThan(0);
  });

  it("fills every tile, large or small, and keeps drawings inside it", () => {
    for (const place of places) {
      const pieces = scatter(place, landmarksIn(place.slug).map(({ at }) => at));
      expect(pieces.length, place.slug).toBeGreaterThan(0);
      const lift = liftAt(place.centre, true);
      const flat = place.rings[0]!.map((point) => project(point, lift));
      for (const { x, y } of pieces) expect(contains(flat, [x, y]), place.slug).toBe(true);
    }
  });

  it("shows what a tile is known for", () => {
    const names = (slug: string) => scatter(findPlace(slug)!).map((piece) => piece.name);
    expect(names("bazaar")).toContain("shop");
    expect(names("yaft-abad-18")).toContain("field");
    expect(names("shahid-beheshti")).toContain("train");
  });

  it("gives every locked tile a carving that fits", () => {
    const names = new Set(places.map((place) => carving(place).name));
    expect(names.size).toBe(emblemNames.length);
    for (const place of places) expect(carving(place).scale * 12).toBeLessThan(edgeDistance(place.rings[0]!, place.centre));
  });

  it("keeps landmarks out from behind the score", () => {
    const bazaar = findPlace("bazaar")!;
    const [x] = standClear(bazaar.centre, bazaar);
    expect(Math.abs(x - bazaar.centre[0])).toBeGreaterThan(20);
    expect(standClear([0, 0], bazaar)).toEqual([0, 0]);
  });

  it("draws mountains with snow", () => expect(mountains(tehran).peaks.some((peak) => peak.snow)).toBe(true));

  it("keeps mountains in the south clear of every neighbourhood", () => {
    const { peaks, ground } = mountains(hamedan);
    expect(ground).not.toBeNull();
    const tiles = hamedan.places.flatMap((place) => place.rings.map((ring) => ring.map((point) => project(point, liftAt(place.centre, false)))));
    for (const { front } of peaks) {
      const summit = front.split("L")[1]!.split(" ").map(Number) as [number, number];
      expect(tiles.some((ring) => contains(ring, summit))).toBe(false);
      // Nothing of the city lies below a summit.
      for (const ring of tiles) for (const [x, y] of ring) if (Math.abs(x - summit[0]) < 20) expect(y).toBeLessThan(summit[1]);
    }
  });

  it("parks the taxi away from other scores", () => {
    expect(parkTaxi([0, 0], [[0, 0]])).toEqual([-30, 8]);
    expect(parkTaxi([0, 0], [[0, 0], [-30, 8]])).toEqual([30, 8]);
  });

  it("gives more dots to more ratings", () => expect([0, 1, 8, 20, 40, 65].map(confidenceDots)).toEqual([0, 1, 2, 3, 4, 5]));
});

describe("camera", () => {
  it("fits an area in the middle", () => {
    const camera = fit({ left: 0, right: 100, top: 0, bottom: 100 }, { width: 200, height: 200 }, { width: 0, height: 0 });
    expect(camera).toEqual({ zoom: 2, x: 0, y: 0 });
  });

  it("never loses the board", () => {
    const box = { left: 0, right: 100, top: 0, bottom: 100 };
    expect(keepNear({ zoom: 1, x: 5000, y: -5000 }, box, { width: 400, height: 200 })).toEqual({ zoom: 1, x: 200, y: 0 });
    expect(keepNear({ zoom: 1, x: 150, y: 50 }, box, { width: 400, height: 200 })).toEqual({ zoom: 1, x: 150, y: 50 });
  });

  it("keeps the point under the pointer still while zooming", () => {
    const before = centreOn([50, 50], 1, { width: 400, height: 400 });
    const after = zoomAt(before, 2, [100, 120]);
    expect((100 - after.x) / after.zoom).toBeCloseTo((100 - before.x) / before.zoom);
    expect(zoomAt(before, 1000, [0, 0]).zoom).toBe(7);
  });
});

describe("token names", () => {
  const token = (slug: string, x: number) => ({ slug, name: slug, at: [x, 0] as const, room: 14 });

  it("hides a name that would cover another, and the first one wins", () => {
    const layout = layoutTokens([token("chosen-place", 0), token("other-place", 30)], 1.45);
    expect([...layout.values()].map((t) => t.nameShown)).toEqual([true, false]);
    const apart = layoutTokens([token("chosen-place", 0), token("other-place", 300)], 1.45);
    expect([...apart.values()].map((t) => t.nameShown)).toEqual([true, true]);
  });
});
