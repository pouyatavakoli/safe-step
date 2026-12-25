import { describe, expect, it } from "vitest";
import { area, bounds, contains, edgeDistance, liftAt, project, raisedTile, type Ring } from "./geometry";

const square: Ring = [[0, 0], [10, 0], [10, 10], [0, 10]];

describe("geometry", () => {
  it("measures area in both directions", () => {
    expect(area(square)).toBe(100);
    expect(area([...square].reverse())).toBe(-100);
  });

  it("knows inside from outside", () => {
    expect(contains(square, [5, 5])).toBe(true);
    expect(contains(square, [15, 5])).toBe(false);
  });

  it("measures the distance to the edge", () => {
    expect(edgeDistance(square, [3, 5])).toBe(3);
    expect(edgeDistance(square, [13, 14])).toBe(5);
  });

  it("finds the bounds", () => {
    expect(bounds(square)).toEqual({ left: 0, top: 0, right: 10, bottom: 10 });
  });
});

describe("raised tile", () => {
  it("rises towards the north and when open", () => {
    expect(liftAt([0, 100], false)).toBeGreaterThan(liftAt([0, 500], false));
    expect(liftAt([0, 100], true)).toBeGreaterThan(liftAt([0, 100], false));
    expect(project([4, 100], 10)).toEqual([4, 66]);
  });

  it("includes its side: the lower face and one wall for each edge", () => {
    const tile = raisedTile([square], [5, 5], true);
    expect(tile.top.match(/M/g)).toHaveLength(1);
    expect(tile.side.match(/M/g)).toHaveLength(5);
  });

  it("looks the same whichever way the outline was drawn", () => {
    const walls = (ring: Ring) => raisedTile([ring], [5, 5], true).side.split("M").length;
    expect(walls(square)).toBe(walls([...square].reverse()));
  });
});
