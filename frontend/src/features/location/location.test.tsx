import { screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { cityNear } from "@/features/cities/world";
import tehran from "@/features/cities/maps/tehran";
import { connectSampleApi } from "@/test/api";
import { show } from "@/test/render";
import { hereStore, whereIs } from "./locate";
import { LocateButton } from "./LocateButton";

const push = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ useRouter: () => ({ push }), usePathname: () => "/tehran", useSearchParams: () => new URLSearchParams() }));

/* Known points in the real world. */
const grandBazaar = [51.4209, 35.6735] as const;
const punak = [51.33, 35.765] as const;
const hafez = [52.5583, 29.6255] as const;
const isfahan = [51.677, 32.657] as const;
const london = [-0.12, 51.5] as const;

const stand = ([longitude, latitude]: readonly [number, number]) =>
  vi.stubGlobal("navigator", { ...navigator, geolocation: { getCurrentPosition: (found: (p: unknown) => void) => found({ coords: { longitude, latitude } }) } });
const refuse = (code: number) =>
  vi.stubGlobal("navigator", { ...navigator, geolocation: { getCurrentPosition: (_: unknown, failed: (e: unknown) => void) => failed({ code }) } });

afterEach(() => {
  vi.unstubAllGlobals();
  hereStore.set(null);
  push.mockClear();
});

describe("where somebody is", () => {
  it("knows the neighbourhood, whether it is open or not", async () => {
    connectSampleApi();
    expect(await whereIs(...grandBazaar)).toMatchObject({ kind: "open", city: "tehran", place: "bazaar" });
    const locked = await whereIs(...punak);
    expect(locked).toMatchObject({ kind: "building", city: "tehran" });
    expect(tehran.find((locked as { place: string }).place)).toBeDefined();
    expect(await whereIs(...hafez)).toMatchObject({ kind: "open", city: "shiraz" });
  });

  it("knows cities without a map, and says when somebody is far away", async () => {
    connectSampleApi();
    expect(await whereIs(...isfahan)).toEqual({ kind: "building", city: "isfahan", place: null, at: null });
    expect(await whereIs(...london)).toEqual({ kind: "far" });
    expect(cityNear(51.4, 35.7)).toBe("tehran");
  });

  it("never sends the position", async () => {
    const { fetch } = connectSampleApi();
    await whereIs(...grandBazaar);
    expect(fetch.mock.calls.map(([path]) => path)).toEqual(["/api/cities/tehran/map"]);
  });
});

describe("location button", () => {
  const press = async () => {
    const { user } = show(<LocateButton city="tehran" className="" />);
    await user.click(screen.getByRole("button", { name: "Show where I am" }));
    return user;
  };

  it("opens the neighbourhood on this map, or on the map of another city", async () => {
    connectSampleApi();
    const pushState = vi.spyOn(window.history, "pushState").mockImplementation(() => {});
    stand(grandBazaar);
    await press();
    await vi.waitFor(() => expect(pushState).toHaveBeenCalledWith(null, "", "/tehran?place=bazaar"));
    expect(hereStore.get()).toMatchObject({ city: "tehran" });
    stand(hafez);
    await (await import("@testing-library/user-event")).default.click(screen.getByRole("button", { name: "Show where I am" }));
    await vi.waitFor(() => expect(push).toHaveBeenCalledWith(expect.stringMatching(/^\/shiraz\?place=/)));
    pushState.mockRestore();
  });

  it.each([
    [punak, /^We are still building .+, Tehran$/],
    [isfahan, "We are still building Isfahan"],
    [london, "Your city is not on the map yet"],
  ])("shows the same card for every place that is not open: %s", async (place, title) => {
    connectSampleApi();
    stand(place);
    await press();
    expect(await screen.findByRole("heading", { name: title })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Open cities" })).toHaveAttribute("href", "/cities");
  });

  it.each([
    [1, "SafeStep may not see your location"],
    [2, "Your location is not available"],
    [3, "Finding you takes too long"],
  ])("says how to fix error %s, and can try again", async (code, title) => {
    connectSampleApi();
    refuse(code);
    const user = await press();
    expect(await screen.findByRole("heading", { name: title })).toBeInTheDocument();
    stand(london);
    await user.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByRole("heading", { name: "Your city is not on the map yet" })).toBeInTheDocument();
  });
});
