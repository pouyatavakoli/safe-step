import { describe, expect, it } from "vitest";
import { enoughScore } from "./score";
import type { Score } from "./types";

const aspect = (key: string, score: number, enough: boolean) => ({ aspect_id: 1, key, label: key, score, review_count: 1, enough });
const score: Score = { overall: 4.1, enough: true, confidence: 0.5, review_count: 4, aspects: [aspect("day", 4.5, true), aspect("night", 2, false)] };

describe("scores for the map and lists", () => {
  it("gives only what enough reviews stand behind", () => {
    expect(enoughScore(score)).toBe(4.1);
    expect(enoughScore(score, "day")).toBe(4.5);
    expect(enoughScore(score, "night")).toBeNull();
    expect(enoughScore(score, "phone")).toBeNull();
    expect(enoughScore({ ...score, enough: false })).toBeNull();
    expect(enoughScore(null)).toBeNull();
  });

  it("treats a saved answer of an older version as no score", () => {
    const old = { overall: 4, day: 4, night: 3, rating_count: 9 } as unknown as Score;
    expect([enoughScore(old), enoughScore(old, "day")]).toEqual([null, null]);
  });
});
