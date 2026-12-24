import { describe, expect, it } from "vitest";
import { findPlace, places, searchPlaces } from "./city";
import { contains } from "./geometry";

describe("Tehran shapes", () => {
  it("has unique slugs that the API accepts", () => {
    expect(new Set(places.map((p) => p.slug)).size).toBe(places.length);
    expect(places.filter((p) => !/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(p.slug))).toEqual([]);
  });

  it("puts every centre inside its shape", () => {
    expect(places.filter((p) => !p.rings.some((ring) => contains(ring, p.centre))).map((p) => p.slug)).toEqual([]);
  });

  it("covers all 22 districts", () => {
    expect([...new Set(places.map((p) => p.district))].sort((a, b) => a - b)).toEqual(Array.from({ length: 22 }, (_, i) => i + 1));
  });

  it("names every place in both languages", () => {
    expect(places.filter((p) => !p.en.trim() || !/[\u0600-\u06ff]/.test(p.fa)).map((p) => p.slug)).toEqual([]);
  });
});

describe("search", () => {
  const slugs = (query: string) => searchPlaces(query).map((p) => p.slug);

  it("finds places in both languages", () => {
    expect(slugs("tajr")).toContain("tajrish");
    expect(slugs("تجریش")).toContain("tajrish");
  });

  it("accepts letters from an Arabic keyboard", () => {
    expect(slugs("تجريش")).toEqual(slugs("تجریش"));
    expect(slugs("ونك")).toContain("vanak");
  });

  it("puts names that start with the text first", () => {
    const [first] = searchPlaces("vanak");
    expect(first?.slug).toBe("vanak");
  });

  it("finds nothing for an empty search", () => {
    expect(searchPlaces("  ")).toEqual([]);
    expect(findPlace("nowhere")).toBeUndefined();
  });
});
