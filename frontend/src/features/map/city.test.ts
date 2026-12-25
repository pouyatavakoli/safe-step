import { describe, expect, it } from "vitest";
import tehran from "@/features/cities/maps/tehran";
import { contains } from "./geometry";

const { find: findPlace, landmarks, landmarksIn, places, search: searchPlaces } = tehran;

describe("Tehran shapes", () => {
  it("has unique slugs that the API accepts", () => {
    expect(new Set(places.map((p) => p.slug)).size).toBe(places.length);
    expect(places.filter((p) => !/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(p.slug))).toEqual([]);
  });

  it("puts every centre inside its shape", () => {
    expect(places.filter((p) => !p.rings.some((ring) => contains(ring, p.centre))).map((p) => p.slug)).toEqual([]);
  });

  it("covers all 22 districts", () => {
    expect(tehran.districts).toEqual(Array.from({ length: 22 }, (_, i) => i + 1));
  });

  it("names every place in both languages", () => {
    expect(places.filter((p) => !p.en.trim() || !/[\u0600-\u06ff]/.test(p.fa)).map((p) => p.slug)).toEqual([]);
  });
});

describe("landmarks", () => {
  it("stand in the right neighbourhood", () => {
    expect(landmarks.filter((landmark) => !landmark.slug || !findPlace(landmark.slug))).toEqual([]);
    expect(landmarks.length).toBeGreaterThanOrEqual(12);
    const home = (name: string) => landmarks.find((landmark) => landmark.en === name)!.slug;
    expect(home("Grand Bazaar")).toBe("bazaar");
    expect(home("Mehrabad Airport")).toBe("mehrabad-airport");
    expect(findPlace(home("Cheshmeh Ali")!)!.district).toBe(20);
  });

  it("tell what happened at the oldest places", () => {
    const old = landmarks.filter((landmark) => landmark.ancient).map((landmark) => landmark.en);
    expect(old).toEqual(expect.arrayContaining(["Cheshmeh Ali", "Gheytarieh hills"]));
    expect(landmarksIn("bazaar").map((landmark) => landmark.en)).toContain("Grand Bazaar");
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
