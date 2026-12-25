import { screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { wholeNumber } from "@/lib/i18n/digits";
import type { CatShop, Donation } from "@/lib/types";
import { connectSampleApi, signIn } from "@/test/api";
import { show } from "@/test/render";
import { Give } from "./Give";
import { catMessages, nameIdeas } from "./messages";
import { Result } from "./Result";
import { catNamePattern, priceOf } from "./rules";
import { Shop } from "./Shop";
import { TestPayment } from "./TestPayment";

const address = vi.hoisted(() => ({ query: "" }));
const push = vi.hoisted(() => vi.fn());
const replace = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({
  usePathname: () => "/cats",
  useRouter: () => ({ push, replace }),
  useSearchParams: () => new URLSearchParams(address.query),
}));

beforeEach(() => {
  address.query = "";
  vi.spyOn(window.history, "replaceState").mockImplementation(() => {});
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  push.mockReset();
  replace.mockReset();
});

const lion = { kind: "cat", breed: "lion", name: "Rakhsh", city_slug: "tehran", neighborhood_slug: "tajrish", activity: "sleep", days: 30 };
type Api = ReturnType<typeof connectSampleApi>;
const start = (api: Api, body: Record<string, unknown> = lion) => api.call("POST", "/api/donations", body);
const finish = (api: Api, id: number, result: string) => api.call("POST", `/api/sample/payments/${id}`, { result });
const shopOf = (api: Api) => api.call("GET", "/api/cats/shop").body as CatShop;
const freeIn = (api: Api, slug: string) => shopOf(api).homes.find((home) => home.neighborhood_slug === slug)!.free;

describe("rules", () => {
  it("accepts names in any script, and no links or symbols", () => {
    for (const name of ["Atossa", "آتوسا", "نیم‌شب", "Mr. Whiskers 2", ...nameIdeas.en, ...nameIdeas.fa]) expect(name).toMatch(catNamePattern);
    for (const name of ["http://x.test", "<b>", "@you", ""]) expect(name).not.toMatch(catNamePattern);
  });

  it("reads numbers in every script", () => {
    expect(wholeNumber("۱۲۰٬۰۰۰")).toBe(120_000);
    expect(wholeNumber("٢٥")).toBe(25);
    expect(wholeNumber(" 50,000 ")).toBe(50_000);
    expect(wholeNumber("12.5")).toBeNull();
    expect(wholeNumber("-3")).toBeNull();
  });
});

describe("donations API", () => {
  it("follows the price of the cat and the length of the stay", () => {
    const api = signIn("neda");
    const shop = shopOf(api);
    for (const days of [7, 30, 90]) {
      const { id } = start(api, { ...lion, days }).body as { id: number };
      expect((api.call("GET", `/api/donations/${id}`).body as Donation).amount).toBe(priceOf(shop, "lion", days));
      finish(api, id, "cancelled");
    }
    expect(priceOf(shop, "lion", 90)).toBeLessThan(priceOf(shop, "lion", 7) * (90 / 7));
  });

  it("refuses the cat that does not fit, and frees the place of a payment that fails", () => {
    const api = signIn("neda");
    expect(freeIn(api, "tajrish")).toBe(2);
    const { id } = start(api).body as { id: number };
    start(api);
    expect(freeIn(api, "tajrish")).toBe(0);
    expect(start(api).status).toBe(409);
    finish(api, id, "failed");
    expect(start(api).status).toBe(201);
  });

  it("gives a cat only after the payment, and only once", () => {
    const api = signIn("neda");
    const { id } = start(api).body as { id: number };
    const read = () => api.call("GET", `/api/donations/${id}`).body as Donation;
    expect(read().cat!.ends_at).toBeNull();
    finish(api, id, "paid");
    expect(new Date(read().cat!.ends_at!).getTime() - Date.now()).toBeCloseTo(30 * 86_400_000, -5);
    expect(finish(api, id, "paid").status).toBe(409);
  });

  it("checks what it gets", () => {
    const api = signIn("neda");
    for (const wrong of [{ name: "" }, { name: "x".repeat(21) }, { name: "see www/x" }, { breed: "dog" }, { days: 8 }, { activity: "fly" }]) expect(start(api, { ...lion, ...wrong }).status).toBe(400);
    expect(start(api, { ...lion, city_slug: "tehran", neighborhood_slug: "punak" }).status).toBe(404);
    for (const amount of [19_999, 20_000.5, "50000"]) expect(start(api, { kind: "gift", amount }).status).toBe(400);
    expect(start(api, { kind: "gift", amount: 20_000 }).status).toBe(201);
  });

  it("is for people with an account that is not banned, and shows a donation only to its giver", () => {
    expect(start(connectSampleApi()).status).toBe(401);
    expect(start(connectSampleApi("kian")).status).toBe(403);
    const api = signIn("neda");
    const { id } = start(api).body as { id: number };
    api.call("POST", "/api/auth/login", { email: "mina@example.test", password: "walk-safely-1" });
    expect(api.call("GET", `/api/donations/${id}`).status).toBe(404);
    expect(finish(api, id, "paid").status).toBe(404);
  });

  it("hides the name of a giver who asks for it", () => {
    const api = signIn("neda");
    const { id } = start(api, { ...lion, anonymous: true }).body as { id: number };
    expect((api.call("GET", `/api/donations/${id}`).body as Donation).cat!.owner).toBeNull();
  });
});

describe("shop", () => {
  it("shows each cat with its story and works out the price", async () => {
    const { me } = signIn("neda");
    const { user } = show(<Shop />, { me });
    await user.click(await screen.findByRole("radio", { name: /^Scribe/ }));
    expect(screen.getByText(catMessages.en.breeds.scribe.story)).toBeInTheDocument();
    await user.click(screen.getByRole("radio", { name: /^90 days/ }));
    expect(screen.getAllByText("350,000 toman").length).toBeGreaterThan(1);
  });

  it("asks for a name, then goes to the payment", async () => {
    const { me } = signIn("neda");
    const { user } = show(<Shop />, { me });
    const pay = await screen.findByRole("button", { name: "Continue to payment" });
    await user.click(pay);
    expect(screen.getByLabelText("Its name")).toBeInvalid();
    expect(screen.getByLabelText("Its name")).toHaveFocus();
    expect(push).not.toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: "Suggest one" }));
    expect(screen.getByLabelText("Its name")).toHaveValue("Atossa");
    await user.click(pay);
    await vi.waitFor(() => expect(push).toHaveBeenCalledWith(expect.stringMatching(/^\/cats\/pay\/\d+$/)));
  });

  it("asks a guest to log in and keeps the choices in the address", async () => {
    connectSampleApi();
    address.query = "cat=ibex&name=Kal&city=tehran&place=bazaar&does=play&days=7&unnamed=1";
    const { user } = show(<Shop />);
    expect(await screen.findByRole("img", { name: "Kal in Bazaar" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: /^Ibex/ })).toBeChecked();
    expect(screen.getByRole("switch", { name: "Do not show my name" })).toBeChecked();
    await user.click(screen.getByRole("button", { name: "Continue to payment" }));
    expect(window.history.replaceState).toHaveBeenCalledWith(null, "", `/cats?${address.query}`);
    expect(push).not.toHaveBeenCalled();
    expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute("href", expect.stringMatching(/^\/login\?next=/));
  });

  it("says when the neighbourhood has filled up in the meantime", async () => {
    const api = signIn("neda");
    address.query = "name=Kal&place=tajrish";
    const { user } = show(<Shop />, { me: api.me });
    const pay = await screen.findByRole("button", { name: "Continue to payment" });
    start(api);
    start(api);
    await user.click(pay);
    expect(await screen.findByRole("alert")).toHaveTextContent("has just filled up");
    expect(await screen.findByRole("option", { name: "Tajrish (full)" })).toBeDisabled();
  });
});

describe("gift", () => {
  it("takes another amount, in Persian digits too", async () => {
    const api = signIn("neda");
    const { user } = show(<Give />, { me: api.me, locale: "fa" });
    const other = await screen.findByLabelText("مبلغ دیگر به تومان");
    await user.type(other, "۵۰۰");
    await user.click(screen.getByRole("button", { name: "ادامه و پرداخت" }));
    expect(other).toBeInvalid();
    await user.clear(other);
    await user.type(other, "۷۵۰۰۰");
    await user.click(screen.getByRole("button", { name: "ادامه و پرداخت" }));
    await vi.waitFor(() => expect(push).toHaveBeenCalled());
    const id = push.mock.calls[0]![0].split("/").pop();
    expect((api.call("GET", `/api/donations/${id}`).body as Donation).amount).toBe(75_000);
  });
});

describe("payment", () => {
  it.each([
    ["Pay", "paid"],
    ["Cancel", "cancelled"],
    ["Let the payment fail", "failed"],
  ])("%s ends as %s", async (button, status) => {
    const api = signIn("neda");
    const { id } = start(api).body as { id: number };
    const { user } = show(<TestPayment id={String(id)} />, { me: api.me });
    await user.click(await screen.findByRole("button", { name: button }));
    await vi.waitFor(() => expect(replace).toHaveBeenCalledWith(`/cats/result/${id}`));
    expect((api.call("GET", `/api/donations/${id}`).body as Donation).status).toBe(status);
  });

  it("tells every ending apart", async () => {
    const api = signIn("neda");
    const { id } = start(api).body as { id: number };
    const { user } = show(<Result id={String(id)} />, { me: api.me });
    expect(await screen.findByRole("heading", { name: "We are waiting for the payment" })).toBeInTheDocument();
    finish(api, id, "paid");
    await user.click(screen.getByRole("button", { name: "Check again" }));
    expect(await screen.findByRole("heading", { name: "Rakhsh has moved in" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "See it on the map" })).toHaveAttribute("href", "/tehran?place=tajrish");
  });

  it("offers the same cat again after a cancelled payment", async () => {
    const api = signIn("neda");
    const { id } = start(api).body as { id: number };
    finish(api, id, "cancelled");
    show(<Result id={String(id)} />, { me: api.me });
    expect(await screen.findByRole("link", { name: "Try again" })).toHaveAttribute("href", "/cats?cat=lion&name=Rakhsh&city=tehran&place=tajrish&does=sleep&days=30");
  });
});
