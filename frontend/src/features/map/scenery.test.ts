import { describe, expect, it } from "vitest";
import { centreOn, fit, zoomAt } from "./camera";
import { findPlace, places } from "./city";
import { confidenceDots, mountains, parkTaxi, scatter } from "./scenery";
import { layoutTokens } from "./tokens";

describe("scenery", () => {
  it("gives a tile the same drawings on every visit", () => {
    const place = findPlace("tajrish")!;
    expect(scatter(place)).toEqual(scatter(place));
    expect(scatter(place).length).toBeGreaterThan(0);
  });

  it("draws mountains with snow", () => expect(mountains(places).some((peak) => peak.snow)).toBe(true));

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
