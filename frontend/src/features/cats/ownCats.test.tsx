import { screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { CatShop, Me, MyCat } from "@/lib/types";
import { signIn } from "@/test/api";
import { show } from "@/test/render";
import { MyCats } from "./MyCats";
import { catMessages } from "./messages";
import { Shop } from "./Shop";

const push = vi.hoisted(() => vi.fn());
const address = vi.hoisted(() => ({ query: "" }));
vi.mock("next/navigation", () => ({ usePathname: () => "/account", useRouter: () => ({ push }), useSearchParams: () => new URLSearchParams(address.query) }));

beforeEach(() => {
  address.query = "";
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  push.mockReset();
});

type SignedIn = ReturnType<typeof signIn>;
const anar = (api: SignedIn) => (api.call("GET", "/api/me/cats").body as MyCat[]).find((cat) => cat.name === "Anar")!;
/** Answers one address with something else than the sample does. */
function answer(api: SignedIn, path: string, make: () => Response) {
  const usual = api.fetch.getMockImplementation()!;
  api.fetch.mockImplementation((asked, init) => (asked === path ? Promise.resolve(make()) : usual(asked, init)));
}
const both = ["Add time for Anar", "Change Anar"];

describe("buttons for own cats", () => {
  it("says when the prices cannot load", async () => {
    for (const name of both) {
      const api = signIn("neda");
      const shop = api.call("GET", "/api/cats/shop").body;
      let works = false;
      answer(api, "/api/cats/shop", () => (works ? new Response(JSON.stringify(shop)) : new Response(null, { status: 500 })));
      const { user, unmount } = show(<MyCats />, { me: api.me });
      await user.click(await screen.findByRole("button", { name }));
      const dialog = screen.getByRole("dialog", { name });
      expect(await within(dialog).findByRole("alert")).toBeInTheDocument();
      works = true;
      await user.click(within(dialog).getByRole("button", { name: "Try again" }));
      expect(await within(dialog).findByRole("button", { name: name === both[0] ? "Continue to payment" : "Save" })).toBeInTheDocument();
      expect(within(dialog).queryByRole("alert")).not.toBeInTheDocument();
      unmount();
    }
  });

  it("opens the window while the prices load", async () => {
    const api = signIn("neda");
    const usual = api.fetch.getMockImplementation()!;
    api.fetch.mockImplementation((path, init) => (path === "/api/cats/shop" ? new Promise(() => {}) : usual(path, init)));
    const { user } = show(<MyCats />, { me: api.me });
    await user.click(await screen.findByRole("button", { name: both[0] }));
    expect(within(screen.getByRole("dialog", { name: both[0] })).getByText("Loading…")).toBeInTheDocument();
  });

  it("tells a banned person before the window opens", async () => {
    const api = signIn("neda");
    const ban = (ends_at: string | null) => ({ ...api.me, ban: { ...({ reason: "Spam" } as object), ends_at } }) as Me;
    const cases: [Me, RegExp, boolean][] = [
      [ban("2027-03-01T10:00:00Z"), /^Your account is banned until 01\/03\/2027/, true],
      [ban(null), /^Your account is banned\. /, true],
      [api.me, /^You have no connection now/, false],
    ];
    for (const [me, text, online] of cases) {
      // The address of a payment that failed opens nothing for them either.
      address.query = me.ban ? `tab=cats&cat=${anar(api).id}&days=30` : "";
      vi.spyOn(navigator, "onLine", "get").mockReturnValue(online);
      for (const name of both) {
        const { user, unmount } = show(<MyCats />, { me });
        await user.click(await screen.findByRole("button", { name }));
        expect(await screen.findByText(text)).toBeInTheDocument();
        expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
        unmount();
      }
    }
    expect(api.fetch.mock.calls.filter(([, init]) => (init?.method ?? "GET") !== "GET")).toEqual([]);
  });

  it("opens the cat on the map", async () => {
    const api = signIn("neda");
    show(<MyCats />, { me: api.me });
    expect(await screen.findByRole("link", { name: "See Anar on the map" })).toHaveAttribute("href", `/tehran?cat=${anar(api).id}`);
  });

  it("offers no map and no sharing for a hidden cat", async () => {
    const api = signIn("neda");
    answer(api, "/api/me/cats", () => new Response(JSON.stringify([{ ...anar(api), hidden_reason: "Unkind name" }])));
    show(<MyCats />, { me: api.me });
    expect(await screen.findByText(/An admin hid this cat\. Reason: Unkind name/)).toBeInTheDocument();
    for (const name of both) expect(screen.getByRole("button", { name })).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: /on the map/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^Share/ })).not.toBeInTheDocument();
  });

  it("shares an own cat", async () => {
    const menu = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, "share", { value: menu, configurable: true });
    try {
      const api = signIn("neda");
      const url = new URL(`/tehran?cat=${anar(api).id}`, window.location.origin).href;
      for (const [locale, name, text] of [["en", "Share Anar", /^Anar the cat lives in .*Bazaar/], ["fa", "هم‌رسانی Anar", /^گربه‌ای به نام Anar در .*بازار/]] as const) {
        const { user, unmount } = show(<MyCats />, { me: api.me, locale });
        await user.click(await screen.findByRole("button", { name }));
        expect(menu).toHaveBeenLastCalledWith({ title: expect.stringMatching(text), text: expect.stringMatching(text), url });
        unmount();
      }
    } finally {
      Reflect.deleteProperty(navigator, "share");
    }
  });
});

describe("shop without room", () => {
  it("explains a shop without homes", async () => {
    const api = signIn("neda");
    const shop = api.call("GET", "/api/cats/shop").body as CatShop;
    let homes: CatShop["homes"] = [];
    answer(api, "/api/cats/shop", () => new Response(JSON.stringify({ ...shop, homes })));
    const t = catMessages.en;
    const none = show(<Shop />, { me: api.me });
    const closed = await screen.findByText(t.noHomes);
    expect(within(closed.parentElement!).getByRole("link", { name: t.justGive })).toHaveAttribute("href", "/cats/give");
    expect(screen.queryByLabelText(t.name)).not.toBeInTheDocument();
    none.unmount();

    homes = shop.homes.map((home) => ({ ...home, free: 0 }));
    const full = show(<Shop />, { me: api.me });
    const note = await screen.findByText(t.allFull);
    expect(within(note.parentElement!).getByRole("link", { name: t.justGive })).toHaveAttribute("href", "/cats/give");
    expect(screen.getByLabelText(t.name)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: t.pay })).not.toBeInTheDocument();
    await full.user.type(screen.getByLabelText(t.name), "Kal{Enter}");
    expect(push).not.toHaveBeenCalled();
    full.unmount();

    // One place is free again.
    homes = homes.map((home, i) => (i ? home : { ...home, free: 1 }));
    const { user } = show(<Shop />, { me: api.me });
    await user.type(await screen.findByLabelText(t.name), "Kal");
    expect(screen.queryByText(t.allFull)).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: t.pay }));
    await vi.waitFor(() => expect(push).toHaveBeenCalled());
  });
});
