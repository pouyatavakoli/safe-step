import { screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import tehran from "@/features/cities/maps/tehran";
import type { MapArea, Score } from "@/lib/types";
import { connectSampleApi } from "@/test/api";
import { show } from "@/test/render";
import { PlaceList } from "./PlaceList";
import { sortPlaces, type ListedPlace } from "./sortPlaces";

const { find: findPlace, places } = tehran;

afterEach(() => vi.unstubAllGlobals());

const row = (name: string, overall: number | null, status: MapArea["status"] = "open"): ListedPlace => ({
  place: findPlace("bazaar")!,
  name,
  area: { id: 1, slug: name, status, score: status === "open" ? ({ overall } as Score) : null },
});

describe("sorting", () => {
  it("puts places without a score after the others, and locked places last", () => {
    const rows = [row("locked", null, "locked"), row("unknown", null), row("low", 2), row("high", 4)];
    expect(sortPlaces(rows, "overall", "en").map((r) => r.name)).toEqual(["high", "low", "unknown", "locked"]);
  });

  it("sorts names in the reader's language", () => {
    const rows = [row("پونک", 1), row("آرارات", 1), row("تجریش", 1)];
    expect(sortPlaces(rows, "name", "fa").map((r) => r.name)).toEqual(["آرارات", "پونک", "تجریش"]);
  });
});

describe("neighbourhood list", () => {
  it("shows open places first, and finds others by name and district", async () => {
    connectSampleApi();
    const { user } = show(<PlaceList first="tehran" />);
    expect(await screen.findByText(`${places.length} found`)).toBeInTheDocument();
    const main = within(screen.getByRole("main"));
    expect(main.getAllByRole("link")).toHaveLength(40);
    expect(main.getAllByRole("link")[0]).not.toHaveTextContent("Not open yet");
    await user.click(screen.getByRole("button", { name: "Show more" }));
    expect(main.getAllByRole("link")).toHaveLength(80);
    await user.type(screen.getByLabelText("Search a neighbourhood"), "punak");
    expect(main.getAllByRole("link").length).toBeLessThan(6);
    expect(main.getByRole("link", { name: /^Punak District 5/ })).toHaveAttribute("href", "/tehran?place=punak");
    await user.selectOptions(screen.getByLabelText("District"), "1");
    expect(screen.getByText(/No neighbourhood matches/)).toBeInTheDocument();
  });
});
