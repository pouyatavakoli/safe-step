import { describe, expect, it } from "vitest";
import { speedMeter, wheelFactor, wheelMeaning } from "./gestures";

const wheel = (parts: Partial<Parameters<typeof wheelMeaning>[0]>) => ({ ctrlKey: false, deltaMode: 0, deltaX: 0, deltaY: 0, ...parts });

describe("reading the wheel", () => {
  it("knows a trackpad pinch, a mouse wheel and two sliding fingers", () => {
    expect(wheelMeaning(wheel({ ctrlKey: true, deltaY: -3.2 }))).toBe("pinch");
    expect(wheelMeaning(wheel({ deltaY: 120, wheelDeltaY: -120 }))).toBe("step");
    expect(wheelMeaning(wheel({ deltaY: 3, deltaMode: 1 }))).toBe("step");
    expect(wheelMeaning(wheel({ deltaX: 4, deltaY: 9, wheelDeltaY: -27 }))).toBe("slide");
  });

  it("treats Ctrl with a mouse wheel as a step, not as a giant pinch", () => {
    expect(wheelMeaning(wheel({ ctrlKey: true, deltaY: -120, wheelDeltaY: 120 }))).toBe("step");
  });

  it("zooms as much as the fingers spread", () => {
    const spread = [1.1, 1.2, 1.25].map((scale) => wheelFactor(wheel({ ctrlKey: true, deltaY: -100 * Math.log(scale) })));
    expect(spread.reduce((a, b) => a * b)).toBeCloseTo(1.1 * 1.2 * 1.25);
  });
});

describe("the speed of a finger", () => {
  it("measures a flick", () => {
    const meter = speedMeter();
    [0, 16, 32, 48].forEach((at) => meter.add(16, 0, at));
    expect(meter.speed(48)[0]).toBeCloseTo(1);
  });

  it("measures a flick on a slow phone, which reports few moves", () => {
    const meter = speedMeter();
    [0, 90, 180].forEach((at) => meter.add(60, 0, at));
    expect(meter.speed(260)[0]).toBeCloseTo(0.67, 1);
  });

  it("forgets the movement when the finger rested", () => {
    const meter = speedMeter();
    [0, 16, 32].forEach((at) => meter.add(16, 0, at));
    expect(meter.speed(200)).toEqual([0, 0]);
  });
});
