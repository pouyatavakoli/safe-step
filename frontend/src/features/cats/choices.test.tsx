import { screen, within } from "@testing-library/react";
import { StrictMode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { Donation, MyCat } from "@/lib/types";
import { connectSampleApi, signIn } from "@/test/api";
import { show } from "@/test/render";
import { Give } from "./Give";
import { catMessages } from "./messages";
import { MyCats } from "./MyCats";
import { Result } from "./Result";
import { giveLink } from "./rules";

const push = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({
  usePathname: () => window.location.pathname,
  useRouter: () => ({ push }),
  useSearchParams: () => new URLSearchParams(window.location.search),
}));

afterEach(() => {
  vi.unstubAllGlobals();
  push.mockReset();
  goTo("/");
});

const goTo = (path: string) => window.history.replaceState(null, "", path);
const address = () => window.location.pathname + window.location.search;
const other = "Another amount, in toman";
const lion = { kind: "cat", breed: "lion", name: "Rakhsh", city_slug: "tehran", neighborhood_slug: "tajrish", activity: "sleep", days: 30 };
type SignedIn = ReturnType<typeof signIn>;
/** Starts a donation and ends its payment. */
function ended(api: SignedIn, body: Record<string, unknown>, result: "cancelled" | "failed") {
  const { id } = api.call("POST", "/api/donations", body).body as { id: number };
  api.call("POST", `/api/sample/payments/${id}`, { result });
  return id;
}
const cats = (api: SignedIn) => api.call("GET", "/api/me/cats").body as MyCat[];

describe("gift form", () => {
  it("keeps the amount and the hidden name of a guest", async () => {
    connectSampleApi();
    goTo("/cats/give");
    const { user } = show(<Give />);
    await user.type(await screen.findByLabelText(other), "350,000");
    await user.click(screen.getByRole("switch", { name: "Do not show my name" }));
    await user.click(screen.getByRole("button", { name: "Continue to payment" }));
    expect(address()).toBe("/cats/give?amount=350000&unnamed=1");
    for (const name of ["Log in", "Sign up"]) {
      const link = screen.getByRole("link", { name });
      expect(new URL(link.getAttribute("href")!, "http://localhost").searchParams.get("next")).toBe("/cats/give?amount=350000&unnamed=1");
    }
  });

  it("writes the address before the payment starts", async () => {
    const api = signIn("neda");
    goTo("/cats/give");
    const { user } = show(<Give />, { me: api.me });
    await user.click(await screen.findByRole("radio", { name: "200,000" }));
    await user.click(screen.getByRole("button", { name: "Continue to payment" }));
    await vi.waitFor(() => expect(push).toHaveBeenCalled());
    expect(address()).toBe("/cats/give?amount=200000");
  });

  it("fills the gift form from the address", async () => {
    connectSampleApi();
    const cases = [
      { query: "amount=200000&unnamed=1", button: "200,000", text: "", unnamed: true },
      { query: "amount=350000", button: null, text: "350000", unnamed: false },
      { query: "amount=19999", button: "100,000", text: "", unnamed: false },
      { query: "amount=999999999999", button: "100,000", text: "", unnamed: false },
      { query: "amount=20000.5", button: "100,000", text: "", unnamed: false },
      { query: "amount=abc&unnamed=1", button: "100,000", text: "", unnamed: true },
      { query: "", button: "100,000", text: "", unnamed: false },
    ];
    for (const { query, button, text, unnamed } of cases) {
      goTo(`/cats/give?${query}`);
      const { unmount } = show(<Give />);
      expect(await screen.findByLabelText(other), query).toHaveValue(text);
      expect(screen.queryAllByRole("radio", { checked: true }).map((one) => (one as HTMLInputElement).labels![0]!.textContent)).toEqual(button ? [button] : []);
      expect((screen.getByRole("switch") as HTMLInputElement).matches(":checked, [aria-checked=true]"), query).toBe(unnamed);
      unmount();
    }
  });

  it.each(["cancelled", "failed"] as const)("tries a gift again with the same choices after %s", async (result) => {
    const api = signIn("neda");
    for (const anonymous of [true, false]) {
      const id = ended(api, { kind: "gift", amount: 350_000, anonymous }, result);
      const { unmount } = show(<Result id={String(id)} />, { me: api.me });
      expect(await screen.findByRole("link", { name: "Try again" })).toHaveAttribute("href", giveLink(350_000, anonymous));
      unmount();
    }
  });
});

describe("more time", () => {
  it("opens Add time with the same days", async () => {
    const api = signIn("neda");
    const [cat] = cats(api);
    const id = ended(api, { kind: "extend", cat_id: cat!.id, days: 90 }, "cancelled");
    const result = show(<Result id={String(id)} />, { me: api.me });
    const link = await screen.findByRole("link", { name: "Try again" });
    expect(link).toHaveAttribute("href", `/account?tab=cats&cat=${cat!.id}&days=90`);
    goTo(link.getAttribute("href")!);
    result.unmount();

    const page = (
      <StrictMode>
        <MyCats />
      </StrictMode>
    );
    const first = show(page, { me: api.me });
    const dialog = await screen.findByRole("dialog", { name: `Add time for ${cat!.name}` });
    expect(within(dialog).getByRole("radio", { name: /^90 days/ })).toBeChecked();
    await first.user.click(within(dialog).getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(address()).toBe("/account?tab=cats");
    first.unmount();

    // Days that nobody can buy: the first stay.
    goTo(`/account?tab=cats&cat=${cat!.id}&days=8`);
    const second = show(page, { me: api.me });
    expect(within(await screen.findByRole("dialog")).getByRole("radio", { name: /^7 days/ })).toBeChecked();
    second.unmount();

    // The cat of somebody else.
    const all = api.call("GET", "/api/cities/tehran/cats").body as { id: number }[];
    const mine = cats(api).map((one) => one.id);
    goTo(`/account?tab=cats&cat=${all.find((one) => !mine.includes(one.id))!.id}&days=90`);
    show(page, { me: api.me });
    expect(await screen.findByRole("button", { name: `Add time for ${cat!.name}` })).toBeInTheDocument();
    await vi.waitFor(() => expect(api.fetch).toHaveBeenCalledWith("/api/cats/shop", expect.anything()));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("opens no window for a cat that has left", async () => {
    const api = signIn("neda");
    const [cat] = cats(api);
    api.fetch.mockImplementation(async (path) => {
      const { body } = api.call("GET", path);
      return new Response(JSON.stringify(path === "/api/me/cats" ? [{ ...cat, ends_at: "2026-01-01T00:00:00Z" }] : body));
    });
    goTo(`/account?tab=cats&cat=${cat!.id}&days=90`);
    show(<MyCats />, { me: api.me });
    expect(await screen.findByRole("link", { name: `Invite ${cat!.name} back` })).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });
});

it("names what failed", async () => {
  const api = signIn("neda");
  const donations: [Donation["kind"], Record<string, unknown>][] = [
    ["cat", lion],
    ["extend", { kind: "extend", cat_id: cats(api)[0]!.id, days: 7 }],
    ["gift", { kind: "gift", amount: 50_000 }],
  ];
  const seen = new Set<string>();
  for (const [kind, body] of donations) {
    const id = String(ended(api, body, "failed"));
    for (const locale of ["en", "fa"] as const) {
      const text = catMessages[locale].failedText[kind];
      const { unmount } = show(<Result id={id} />, { me: api.me, locale });
      expect(await screen.findByText(text)).toBeInTheDocument();
      seen.add(text);
      unmount();
    }
  }
  expect(seen.size).toBe(6);
});
