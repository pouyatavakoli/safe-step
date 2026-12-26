import { act, fireEvent, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createFormat } from "@/lib/i18n";
import type { Donation, Page } from "@/lib/types";
import { signIn } from "@/test/api";
import { show } from "@/test/render";
import { MyDonations } from "./MyDonations";
import { catMessages } from "./messages";
import { Result } from "./Result";

const push = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ usePathname: () => "/cats", useRouter: () => ({ push }), useSearchParams: () => new URLSearchParams() }));

const minute = 60_000;
const t = catMessages.en;
const lion = { kind: "cat", breed: "lion", name: "Rakhsh", city_slug: "tehran", neighborhood_slug: "tajrish", activity: "sleep", days: 30 };
type SignedIn = ReturnType<typeof signIn>;

let hidden = false;
beforeEach(() => {
  hidden = false;
  vi.spyOn(document, "hidden", "get").mockImplementation(() => hidden);
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  push.mockReset();
});

const start = (api: SignedIn, body: Record<string, unknown> = lion) => (api.call("POST", "/api/donations", body).body as { id: number; pay_url: string });
const finish = (api: SignedIn, id: number, result = "paid") => api.call("POST", `/api/sample/payments/${id}`, { result });
const read = (api: SignedIn, id: number) => api.call("GET", `/api/donations/${id}`).body as Donation;
const later = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));
const press = (name: string) => act(async () => void fireEvent.click(screen.getByRole("button", { name })));
/** Hides or shows the browser tab. */
const turn = (away: boolean) =>
  act(async () => {
    hidden = away;
    document.dispatchEvent(new Event("visibilitychange"));
    await vi.advanceTimersByTimeAsync(0);
  });
async function open(api: SignedIn, id: number, locale: "en" | "fa" = "en") {
  const page = show(<Result id={String(id)} />, { me: api.me, locale });
  await later(0);
  api.fetch.mockClear();
  return page;
}
/** Answers every request with this donation. */
const answer = (api: SignedIn, donation: Donation) => api.fetch.mockImplementation(async () => new Response(JSON.stringify(donation)));

describe("a waiting payment", () => {
  it("offers to continue a payment that is waiting", async () => {
    const api = signIn("neda");
    const { id, pay_url } = start(api);
    expect(read(api, id).pay_url).toBe(pay_url);
    const page = await open(api, id);
    expect(screen.getAllByRole("button")[0]).toHaveAccessibleName(t.pay);
    await press(t.pay);
    expect(push).toHaveBeenCalledExactlyOnceWith(pay_url);
    page.unmount();

    const assign = vi.fn();
    vi.stubGlobal("location", { origin: "http://localhost:3000", assign });
    const donation = read(api, id);
    for (const ui of [<Result key="page" id={String(id)} />, <MyDonations key="list" />]) {
      push.mockReset();
      assign.mockReset();
      for (const wrong of ["http://pay.example", "javascript:alert(1)", "//evil.example", "/\\evil.example", "/\t/evil.example", "pay.example"]) {
        const changed = { ...donation, pay_url: wrong };
        api.fetch.mockImplementation(async (path) => new Response(JSON.stringify(path.startsWith("/api/me/") ? { items: [changed], total: 1 } : changed)));
        const { unmount } = show(ui, { me: api.me });
        await later(0);
        await press(t.pay);
        expect(screen.getByText("Something went wrong on our side. Try again soon.")).toBeInTheDocument();
        unmount();
      }
      expect(push).not.toHaveBeenCalled();
      expect(assign).not.toHaveBeenCalled();
    }

    answer(api, { ...donation, pay_url: "https://pay.example/7" });
    show(<Result id={String(id)} />, { me: api.me });
    await later(0);
    await press(t.pay);
    expect(assign).toHaveBeenCalledExactlyOnceWith("https://pay.example/7");
  });

  it("keeps the place of a cat for 15 minutes", async () => {
    const api = signIn("neda");
    const { id } = start(api);
    const until = createFormat("en").time(new Date(read(api, id).created_at).getTime() + 15 * minute);
    await open(api, id);
    expect(screen.getByText(`${t.pendingText} Its place is kept until ${until}.`)).toBeInTheDocument();
    await later(14 * minute);
    expect(read(api, id).pay_url).not.toBeNull();
    expect(screen.getByRole("button", { name: t.pay })).toBeInTheDocument();
    await later(minute + 100);
    expect(read(api, id).pay_url).toBeNull();
    expect(screen.getByText(t.noNews)).toBeInTheDocument();
    expect(screen.queryByText(/Its place is kept/)).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: t.pay })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: t.check })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: t.tryAgain })).toHaveAttribute("href", expect.stringContaining("name=Rakhsh"));
  });

  it("hides the payment as soon as the server has none", async () => {
    const api = signIn("neda");
    const { id } = start(api);
    answer(api, { ...read(api, id), pay_url: null });
    show(<Result id={String(id)} />, { me: api.me });
    await later(0);
    expect(screen.getByText(t.noNews)).toBeInTheDocument();
  });

  it("promises no place for a gift or more time", async () => {
    const api = signIn("neda");
    const [cat] = api.call("GET", "/api/me/cats").body as { id: number }[];
    for (const body of [{ kind: "gift", amount: 50_000 }, { kind: "extend", cat_id: cat!.id, days: 7 }]) {
      const { unmount } = await open(api, start(api, body).id);
      expect(screen.getByText(t.pendingText)).toBeInTheDocument();
      expect(screen.getByRole("button", { name: t.pay })).toBeInTheDocument();
      unmount();
    }
  });
});

describe("checking a payment", () => {
  it("notices by itself when the payment arrives", async () => {
    const api = signIn("neda");
    const { id } = start(api);
    await open(api, id);
    const region = screen.getByRole("heading", { name: t.pending }).closest("[role=status]");
    await later(5000);
    expect(api.fetch).toHaveBeenCalledTimes(1);
    finish(api, id);
    await later(5000);
    const title = screen.getByRole("heading", { name: "Rakhsh has moved in" });
    // The same region, so that a screen reader reads the change.
    expect(title.closest("[role=status]")).toBe(region);
    expect(api.fetch).toHaveBeenCalledTimes(2);
    await later(minute);
    expect(api.fetch).toHaveBeenCalledTimes(2);
  });

  it("does not ask while the tab is hidden", async () => {
    const api = signIn("neda");
    const { id } = start(api);
    await open(api, id);
    await turn(true);
    await later(minute);
    expect(api.fetch).not.toHaveBeenCalled();
    finish(api, id);
    await turn(false);
    expect(api.fetch).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("heading", { name: "Rakhsh has moved in" })).toBeInTheDocument();
  });

  it("stops after 15 minutes, and when the page closes", async () => {
    const api = signIn("neda");
    const { id } = start(api);
    const { unmount } = await open(api, id);
    await later(15 * minute + 100);
    const asked = api.fetch.mock.calls.length;
    expect(asked).toBeGreaterThan(170);
    await later(10 * minute);
    await turn(true);
    await turn(false);
    expect(api.fetch).toHaveBeenCalledTimes(asked);
    unmount();

    const page = await open(api, start(api, { kind: "gift", amount: 50_000 }).id);
    page.unmount();
    await later(minute);
    expect(api.fetch).not.toHaveBeenCalled();
  });

  it("keeps the page and the focus when a check fails, and asks again", async () => {
    const api = signIn("neda");
    const { id } = start(api);
    await open(api, id);
    const button = screen.getByRole("button", { name: t.check });
    button.focus();
    api.fetch.mockRejectedValueOnce(new TypeError("offline"));
    await later(5000);
    expect(api.fetch).toHaveBeenCalledTimes(1);
    expect(button).toHaveFocus();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(screen.queryByText("Loading…")).not.toBeInTheDocument();
    await later(5000);
    expect(api.fetch).toHaveBeenCalledTimes(2);
    // A press says what went wrong, and the page still stays.
    api.fetch.mockRejectedValueOnce(new TypeError("offline"));
    await press(t.check);
    expect(button).toHaveFocus();
    expect(screen.getByRole("heading", { name: t.pending })).toBeInTheDocument();
    expect(screen.getByText(/connection/i)).toBeInTheDocument();
  });

  it("waits for a slow answer before it asks again", async () => {
    const api = signIn("neda");
    const { id } = start(api);
    await open(api, id);
    const donation = read(api, id);
    let arrive = () => {};
    api.fetch.mockImplementation(() => new Promise((done) => (arrive = () => done(new Response(JSON.stringify(donation))))));
    await later(20_000);
    await press(t.check);
    await turn(true);
    await turn(false);
    expect(api.fetch).toHaveBeenCalledTimes(1);
    arrive();
    await later(5000);
    expect(api.fetch).toHaveBeenCalledTimes(2);
  });
});

describe("own donations", () => {
  it("links every donation to its page", async () => {
    const api = signIn("neda");
    const { id } = start(api);
    const gift = start(api, { kind: "gift", amount: 60_000 });
    finish(api, gift.id);
    const { items } = api.call("GET", "/api/me/donations?limit=20&offset=0").body as Page<Donation>;
    const { unmount } = show(<MyDonations />, { me: api.me });
    await later(0);
    expect(screen.getAllByRole("link").map((link) => link.getAttribute("href"))).toEqual(items.map((one) => `/cats/result/${one.id}`));
    expect(screen.getByRole("link", { name: `${createFormat("en").number(read(api, id).amount)} toman, A cat, Rakhsh` })).toHaveAttribute("href", `/cats/result/${id}`);
    expect(screen.getByRole("link", { name: "60,000 toman, A gift" })).toHaveAttribute("href", `/cats/result/${gift.id}`);
    // Only the one that waits can still be paid, and not for ever.
    await press(t.pay);
    expect(push).toHaveBeenCalledExactlyOnceWith(`/cats/pay/${id}`);
    await later(15 * minute + 100);
    expect(screen.queryByRole("button", { name: t.pay })).not.toBeInTheDocument();
    unmount();
    show(<MyDonations />, { me: api.me, locale: "fa" });
    await later(0);
    expect(screen.getByRole("link", { name: "۶۰٬۰۰۰ تومان، هدیه" })).toBeInTheDocument();
  });

  it("says when the donations cannot load", async () => {
    const api = signIn("neda");
    api.fetch.mockResolvedValueOnce(new Response(null, { status: 500 }));
    show(<MyDonations />, { me: api.me });
    expect(screen.getByText("Loading…")).toBeInTheDocument();
    await later(0);
    expect(screen.getByRole("alert")).toBeInTheDocument();
    await press("Try again");
    await later(0);
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(screen.getAllByRole("link").length).toBeGreaterThan(0);
  });

  it("shows nothing to people who never gave", async () => {
    const api = signIn("sara");
    show(<MyDonations />, { me: api.me });
    await later(0);
    expect(api.fetch).toHaveBeenCalled();
    expect(screen.queryByRole("heading")).not.toBeInTheDocument();
  });
});
