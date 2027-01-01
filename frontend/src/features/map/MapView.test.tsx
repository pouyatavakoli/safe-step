import { act, within, fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { connectSampleApi } from "@/test/api";
import { show } from "@/test/render";
import type { Cat } from "@/lib/types";
import { MapView } from "./MapView";

const address = vi.hoisted(() => ({ query: "" }));
const push = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({
  usePathname: () => "/tehran",
  useRouter: () => ({ push, refresh: vi.fn() }),
  useSearchParams: () => new URLSearchParams(address.query),
}));

let pushState: ReturnType<typeof vi.spyOn>;
beforeEach(() => {
  address.query = "";
  pushState = vi.spyOn(window.history, "pushState").mockImplementation(() => {});
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const tile = (slug: string) => document.querySelector(`[data-slug="${slug}"]`)!;

describe("map", () => {
  it("offers open tiles with their score, and keeps locked ones shut", async () => {
    connectSampleApi();
    const { user } = show(<MapView city="tehran" />);
    expect(await screen.findByRole("button", { name: /^Tajrish, \d\.\d out of 5$/ })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Jahad, not enough reviews yet" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^Punak/ })).not.toBeInTheDocument();

    await user.click(tile("punak"));
    expect(screen.getByRole("status")).toHaveTextContent("Punak is not open yet");
    expect(tile("punak")).toHaveClass("is-shaking");
    expect(pushState).not.toHaveBeenCalled();
  });

  it("names the place under a mouse, open or locked, and not under a finger", async () => {
    connectSampleApi();
    show(<MapView city="tehran" />);
    await screen.findByRole("button", { name: /^Tajrish/ });
    const tag = () => document.querySelector(".place-tag");
    const point = (slug: string, pointerType: string) => fireEvent.pointerOver(tile(slug).querySelector(".face")!, { pointerType });
    point("tajrish", "touch");
    expect(tag()).toBeNull();
    point("tajrish", "mouse");
    expect(tag()).toHaveTextContent(/^Tajrish$/);
    point("punak", "mouse");
    expect(tag()).toHaveTextContent("PunakNot open yet");
    // The tile of this place has no score yet, so the name says why.
    point("jahad", "mouse");
    expect(tag()).toHaveTextContent("JahadNot enough reviews yet");
  });

  it("opens a tile with the keyboard", async () => {
    connectSampleApi();
    show(<MapView city="tehran" />);
    fireEvent.keyDown(await screen.findByRole("button", { name: /^Tajrish/ }), { key: "Enter" });
    expect(pushState).toHaveBeenCalledWith(null, "", "/tehran?place=tajrish");
  });

  it("asks for a review only when the address names an open neighbourhood", async () => {
    connectSampleApi();
    for (const [query, asks] of [["rate=1", false], ["place=nowhere&rate=1", false], ["place=punak&rate=1", false], ["place=tajrish&rate=1", true]] as const) {
      address.query = query;
      const page = show(<MapView city="tehran" />);
      await screen.findByRole("button", { name: /^Tajrish/ });
      if (asks) expect(await screen.findByRole("dialog", { name: "This needs an account" })).toBeInTheDocument();
      else expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
      page.unmount();
    }
  });

  it("shows night scores at night", async () => {
    connectSampleApi();
    const { user } = show(<MapView city="tehran" />);
    const day = (await screen.findByRole("button", { name: /^Tajrish/ })).getAttribute("aria-label");
    await user.click(screen.getByRole("button", { name: "Night" }));
    expect(screen.getByRole("button", { name: /^Tajrish/ })).not.toHaveAccessibleName(day!);
    expect(screen.getByText("Night safety, out of 5")).toBeInTheDocument();
  });

  it("marks the same score in the panel, by day and by night", async () => {
    connectSampleApi();
    address.query = "place=tajrish";
    const { user } = show(<MapView city="tehran" />);
    expect((await screen.findByText(/On the map now$/)).closest("button")).toHaveTextContent("Daytime safety");
    await user.click(screen.getByRole("button", { name: "Night" }));
    expect(screen.getByText(/On the map now$/).closest("button")).toHaveTextContent("Night safety");
  });

  it("opens the place from the address", async () => {
    connectSampleApi();
    address.query = "place=tajrish";
    show(<MapView city="tehran" />);
    expect(await screen.findByRole("button", { name: /^Tajrish/ })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByRole("region", { name: "Tajrish" })).toBeInTheDocument();
  });

  it("steps through the open places by name, without filling the history", async () => {
    connectSampleApi();
    address.query = "place=tajrish";
    const replaceState = vi.spyOn(window.history, "replaceState").mockImplementation(() => {});
    const { user } = show(<MapView city="tehran" />);
    const next = await screen.findByRole("button", { name: /^Next: / });
    const name = next.getAttribute("title")!;
    expect(name > "Tajrish").toBe(true);
    await user.click(next);
    expect(replaceState).toHaveBeenCalledWith(null, "", `/tehran?place=${name.toLowerCase().replace(/ /g, "-")}`);
    expect(pushState).not.toHaveBeenCalled();
  });

  it("explains a locked place from the address", async () => {
    connectSampleApi();
    address.query = "place=punak";
    show(<MapView city="tehran" />);
    expect(await screen.findByRole("region", { name: "Punak" })).toHaveTextContent("Not open yet");
    expect(within(screen.getByRole("region", { name: "Punak" })).getAllByRole("link", { name: /km away/ })).toHaveLength(3);
    expect(screen.queryByRole("button", { name: "Rate it" })).not.toBeInTheDocument();
  });

  describe("a cat in the address", () => {
    const title = "This cat is not on the map";

    it("says when a cat is not on the map", async () => {
      const { call } = connectSampleApi("owner");
      const [hidden, living] = call("GET", "/api/cities/tehran/cats").body as Cat[];
      expect(call("PATCH", `/api/admin/cats/${hidden!.id}`, { hidden: true, reason: "Not kind" }).status).toBe(200);
      const texts = [];
      // One that never existed, and one that an admin hid.
      for (const id of [999999, hidden!.id]) {
        window.history.replaceState(null, "", `/tehran?place=tajrish&cat=${id}`);
        address.query = `place=tajrish&cat=${id}`;
        const { user, unmount } = show(<MapView city="tehran" />);
        const dialog = await screen.findByRole("dialog", { name: title });
        expect(within(dialog).getByRole("link", { name: "See all cats" })).toHaveAttribute("href", "/cats/friends");
        expect(within(dialog).getByRole("link", { name: "Give a cat a home" })).toHaveAttribute("href", "/cats");
        texts.push(dialog.textContent);
        await user.click(within(dialog).getByRole("button", { name: "Close" }));
        expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
        expect(window.location.pathname + window.location.search).toBe("/tehran?place=tajrish");
        unmount();
      }
      expect(texts[0]).toBe(texts[1]);

      address.query = `cat=${living!.id}`;
      show(<MapView city="tehran" />);
      expect(await screen.findByRole("dialog", { name: living!.name })).toBeInTheDocument();
      expect(screen.queryByRole("dialog", { name: title })).not.toBeInTheDocument();
      window.history.replaceState(null, "", "/");
    });

    it("stays quiet when the cats cannot load", async () => {
      const { fetch } = connectSampleApi();
      const answer = fetch.getMockImplementation()!;
      let fail = () => {};
      fetch.mockImplementation((path, init) => (path.endsWith("/tehran/cats") ? new Promise((_, reject) => (fail = () => reject(new TypeError("down")))) : answer(path, init)));
      address.query = "cat=999999";
      const { user } = show(<MapView city="tehran" />);
      await screen.findByRole("button", { name: /^Tajrish/ });
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
      await act(async () => fail());
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
      await user.click(tile("tajrish"));
      expect(pushState).toHaveBeenCalledWith(null, "", expect.stringContaining("place=tajrish"));
    });
  });

  it("wakes the cat", async () => {
    connectSampleApi();
    const { user } = show(<MapView city="tehran" />);
    await user.click(await screen.findByRole("button", { name: "Sleeping cat" }));
    expect(screen.getByText("Meow")).toBeInTheDocument();
  });

  it("offers another try when the API is down", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => Promise.reject(new TypeError("down"))));
    const { user } = show(<MapView city="tehran" />);
    expect(await screen.findByRole("alert")).toHaveTextContent("cannot reach");
    connectSampleApi();
    await user.click(screen.getByRole("button", { name: "Try again" }));
    await waitFor(() => expect(tile("tajrish")).toBeInTheDocument());
  });
});
