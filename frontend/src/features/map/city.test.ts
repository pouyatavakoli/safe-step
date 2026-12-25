import { describe, expect, it } from "vitest";
import hamedan from "@/features/cities/maps/hamedan";
import shiraz from "@/features/cities/maps/shiraz";
import tehran from "@/features/cities/maps/tehran";
import { contains } from "./geometry";

const { find: findPlace, landmarks, landmarksIn, search: searchPlaces } = tehran;

describe.each([tehran, hamedan, shiraz])("shapes of $slug", ({ places }) => {
  it("has unique slugs that the API accepts", () => {
    expect(new Set(places.map((p) => p.slug)).size).toBe(places.length);
    expect(places.filter((p) => !/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(p.slug))).toEqual([]);
  });

  it("puts every centre inside its shape", () => {
    expect(places.filter((p) => !p.rings.some((ring) => contains(ring, p.centre))).map((p) => p.slug)).toEqual([]);
  });

  it("names every place in both languages", () => {
    expect(places.filter((p) => !p.en.trim() || !/[\u0600-\u06ff]/.test(p.fa)).map((p) => p.slug)).toEqual([]);
  });
});

it("covers all 22 districts of Tehran", () => {
  expect(tehran.districts).toEqual(Array.from({ length: 22 }, (_, i) => i + 1));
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

  it("stand in the right neighbourhood of Hamedan", () => {
    const home = Object.fromEntries(hamedan.landmarks.map((landmark) => [landmark.en, landmark.slug]));
    expect(hamedan.landmarks.filter((landmark) => !landmark.slug || !hamedan.find(landmark.slug))).toEqual([]);
    expect(home).toMatchObject({ Hegmataneh: "hegmataneh", "Stone Lion": "sang-e-shir", "Tomb of Avicenna": "bu-ali-tomb", "Tomb of Baba Taher": "baba-taher", "Ganjnameh inscriptions": "ganjnameh" });
    expect(hamedan.landmarks.filter((landmark) => landmark.ancient)).toHaveLength(3);
  });

  it("stand in the right neighbourhood of Shiraz", () => {
    const home = Object.fromEntries(shiraz.landmarks.map((landmark) => [landmark.en, landmark.slug]));
    expect(shiraz.landmarks.filter((landmark) => !landmark.slug || !shiraz.find(landmark.slug))).toEqual([]);
    expect(home).toMatchObject({ "Tomb of Hafez": "hafezieh", "Eram Garden": "eram", "Shiraz Airport": "shiraz-airport", "Shah Cheragh": "shahcheragh-astaneh" });
  });

  it("show Persepolis and the tomb of Cyrus in the north-east of Shiraz, off every tile", () => {
    const [cyrus, persepolis] = shiraz.horizon;
    expect([cyrus!.en, persepolis!.en]).toEqual(["Tomb of Cyrus", "Persepolis"]);
    for (const { at } of shiraz.horizon) {
      expect(shiraz.places.some((place) => place.rings.some((ring) => contains(ring, at)))).toBe(false);
      const zand = shiraz.find("zand")!.centre;
      expect(at[0]).toBeGreaterThan(zand[0]);
      expect(at[1]).toBeLessThan(zand[1]);
    }
    expect(cyrus!.kilometres).toBeGreaterThan(persepolis!.kilometres);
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
