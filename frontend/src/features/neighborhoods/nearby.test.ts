import { describe, expect, it } from "vitest";
import tehran from "@/features/cities/maps/tehran";
import type { MapArea } from "@/lib/types";
import { nearbyOpen } from "./nearby";

const area = (slug: string, status: MapArea["status"] = "open") => ({ id: 1, slug, status, score: null }) as unknown as MapArea;
const punak = tehran.find("punak")!;

describe("open neighbourhoods near a locked one", () => {
  it("come in order of distance, without locked ones", () => {
    const found = nearbyOpen(tehran, punak, [area("bazaar"), area("vanak"), area("saadat-abad"), area("tajrish"), area("evin", "locked"), area("punak")]);
    expect(found.map(({ place }) => place.slug)).toEqual(["saadat-abad", "vanak", "tajrish"]);
    // Punak and Saadat Abad share the west of the city, a few kilometres apart.
    expect(found[0]!.kilometres).toBeGreaterThan(1);
    expect(found[0]!.kilometres).toBeLessThan(8);
  });

  it("show a score only when enough reviews stand behind it", () => {
    const rated = (slug: string, enough: boolean) => ({ ...area(slug), score: { overall: 4, enough, confidence: 0.1, review_count: 1, aspects: [] } });
    expect(nearbyOpen(tehran, punak, [rated("vanak", false), rated("tajrish", true)]).map(({ score }) => score)).toEqual([null, 4]);
  });

  it("are none in a city where everything is locked", () => {
    expect(nearbyOpen(tehran, punak, [area("bazaar", "locked")])).toEqual([]);
  });
});
