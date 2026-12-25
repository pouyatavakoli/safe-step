import { describe, expect, it } from "vitest";
import { shift } from "./useCamera";

describe("moving a finished picture", () => {
  it("puts every point where a new drawing would put it", () => {
    const drawn = { zoom: 2, x: 30, y: -10 };
    const live = { zoom: 3, x: -50, y: 40 };
    const [, x, y, zoom] = shift(live, drawn).match(/translate3d\((.+?)px, (.+?)px, 0\) scale\((.+?)\)/)!.map(Number);
    const point = 17;
    expect(x! + zoom! * (drawn.x + point * drawn.zoom)).toBeCloseTo(live.x + point * live.zoom);
    expect(y! + zoom! * (drawn.y + point * drawn.zoom)).toBeCloseTo(live.y + point * live.zoom);
  });

  it("does nothing when nothing moved", () => {
    const camera = { zoom: 2, x: 30, y: -10 };
    expect(shift(camera, camera)).toBe("translate3d(0px, 0px, 0) scale(1)");
  });
});
