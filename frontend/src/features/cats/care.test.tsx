import { screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { CatsAdmin } from "@/features/admin/CatsAdmin";
import tehran from "@/features/cities/maps/tehran";
import { contains } from "@/features/map/geometry";
import { MapView } from "@/features/map/MapView";
import { placeLandmarks } from "@/features/map/placing";
import { catSpots } from "@/features/map/scenery";
import { Notifications } from "@/features/notifications/Notifications";
import type { Cat, CatFriends, Me, MyCat, Notification, Page } from "@/lib/types";
import { connectSampleApi, signIn } from "@/test/api";
import { show } from "@/test/render";
import { Friends } from "./Friends";
import { MyCats } from "./MyCats";
import { daysUntil } from "./rules";

const { find: findPlace, landmarksIn, places } = tehran;

const push = vi.hoisted(() => vi.fn());
const address = vi.hoisted(() => ({ query: "" }));
vi.mock("next/navigation", () => ({ usePathname: () => "/", useRouter: () => ({ push, refresh: vi.fn() }), useSearchParams: () => new URLSearchParams(address.query) }));

afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
  push.mockReset();
  address.query = "";
});

type Api = ReturnType<typeof connectSampleApi>;
const onMap = (api: Api) => api.call("GET", "/api/cities/tehran/cats").body as Cat[];
const mine = (api: Api) => api.call("GET", "/api/me/cats").body as MyCat[];
const logIn = (api: Api, name: string) => api.call("POST", "/api/auth/login", { email: `${name}@example.test`, password: "walk-safely-1" });
const edit = (cat: MyCat, changes: object = {}) => ({ name: cat.name, city_slug: cat.city_slug, neighborhood_slug: cat.neighborhood_slug, activity: cat.activity, anonymous: cat.anonymous, ...changes });

describe("cats API", () => {
  it("lets a cat leave after its last day", () => {
    const api = signIn("neda");
    expect(onMap(api).map((cat) => cat.name)).toContain("Anar");
    vi.useFakeTimers({ now: Date.now() + 13 * 86_400_000 });
    expect(onMap(api).map((cat) => cat.name)).not.toContain("Anar");
    expect(mine(api)[0]!.name).toBe("Anar");
    expect(api.call("PATCH", `/api/cats/${mine(api)[0]!.id}`, edit(mine(api)[0]!)).status).toBe(404);
  });

  it("adds paid days after the last day", () => {
    const api = signIn("neda");
    const [cat] = mine(api);
    const { id } = api.call("POST", "/api/donations", { kind: "extend", cat_id: cat!.id, days: 30 }).body as { id: number };
    expect(mine(api)[0]!.ends_at).toBe(cat!.ends_at);
    api.call("POST", `/api/sample/payments/${id}`, { result: "paid" });
    expect(new Date(mine(api)[0]!.ends_at!).getTime() - new Date(cat!.ends_at!).getTime()).toBe(30 * 86_400_000);
  });

  it("lets only its person change a cat", () => {
    const api = signIn("neda");
    const cat = mine(api)[0]!;
    expect(api.call("PATCH", `/api/cats/${cat.id}`, edit(cat, { name: "Gol", neighborhood_slug: "tajrish" })).status).toBe(200);
    expect(onMap(api).find((one) => one.id === cat.id)).toMatchObject({ name: "Gol", neighborhood_slug: "tajrish" });
    logIn(api, "mina");
    expect(api.call("PATCH", `/api/cats/${cat.id}`, edit(cat)).status).toBe(404);
    expect(api.call("POST", "/api/donations", { kind: "extend", cat_id: cat.id, days: 7 }).status).toBe(404);
  });

  it("never names a person who wants to stay unnamed", () => {
    const api = connectSampleApi();
    expect(onMap(api).find((cat) => cat.name === "دبیر")!.owner).toBeNull();
    const { people } = api.call("GET", "/api/cats/friends").body as CatFriends;
    expect(people.map((one) => one.display_name)).not.toContain("Parisa");
    expect(people.map((one) => one.display_name)).toContain("Mina");
  });

  it("removes the cats of a deleted account", () => {
    const api = signIn("neda");
    api.call("POST", "/api/me/delete", { password: "walk-safely-1" });
    expect(onMap(api).map((cat) => cat.name)).not.toContain("Anar");
  });

  it("warns once, three days before a cat leaves", () => {
    const api = signIn("neda");
    const news = () => (api.call("GET", "/api/notifications").body as Page<Notification>).items.filter((item) => item.kind === "cat_leaving");
    api.call("GET", "/api/me");
    expect(news()).toHaveLength(0);
    vi.useFakeTimers({ now: Date.now() + 10 * 86_400_000 });
    api.call("GET", "/api/me");
    api.call("GET", "/api/me");
    expect(news()).toMatchObject([{ text: "Anar", place: { city_slug: "tehran", neighborhood_slug: "bazaar" } }]);
  });

  it("needs a permission to look after all cats", () => {
    const api = signIn("admin");
    for (const [method, path] of [["GET", "cats"], ["GET", "income"], ["PATCH", "cats/1"], ["PUT", "cats/prices/lion"]] as const) expect(api.call(method, `/api/admin/${path}`, {}).status).toBe(403);
  });
});

describe("where cats live", () => {
  it("finds a spot for three cats on every tile", () => {
    const { landmarks } = placeLandmarks(tehran, places);
    for (const place of places) {
      const spots = catSpots(place, landmarksIn(place.slug).map(({ en }) => landmarks.get(en)!.spot), 3);
      expect(new Set(spots.map((spot) => String(spot.at))).size).toBe(3);
      // A cat reaches 14 units to each side and 37 up. The score has a radius of 13.
      for (const { at, scale } of spots) {
        const [dx, dy] = [Math.abs(at[0] - place.centre[0]), (at[1] - place.centre[1]) * 0.9];
        expect(dx - 14 * scale > 9 || dy - 30 * scale > 9 || dy < -4).toBe(true);
      }
    }
  });

  it("stays inside a roomy tile and keeps its place when another cat arrives", () => {
    const place = findPlace("saadat-abad")!;
    const two = catSpots(place, [], 2);
    expect(catSpots(place, [], 3).slice(0, 2)).toEqual(two);
    for (const { at } of two) expect(contains(place.rings[0]!, at)).toBe(true);
  });

  it("counts the day that has started", () => {
    const now = Date.UTC(2026, 0, 1);
    expect(daysUntil(new Date(now + 1).toISOString(), now)).toBe(1);
    expect(daysUntil(new Date(now + 2 * 86_400_000).toISOString(), now)).toBe(2);
    expect(daysUntil(new Date(now).toISOString(), now)).toBe(0);
  });
});

describe("cats on the map", () => {
  it("shows a cat on its tile, and who it belongs to", async () => {
    connectSampleApi();
    address.query = "place=bazaar";
    const { user } = show(<MapView city="tehran" />);
    await user.click(await screen.findByRole("button", { name: "Anar, a cat" }));
    const card = screen.getByRole("dialog", { name: "Anar" });
    expect(within(card).getByRole("link", { name: "Neda" })).toHaveAttribute("href", "/users/3");
    expect(within(card).getByRole("link", { name: "Give a cat a home" })).toHaveAttribute("href", "/cats?city=tehran&place=bazaar");
    await user.click(within(card).getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    await user.click(await screen.findByRole("tab", { name: "Cats and places" }));
    expect(await screen.findByRole("button", { name: "Meet Anar" })).toBeInTheDocument();
  });
});

describe("own cats", () => {
  it("renames and moves a cat", async () => {
    const api = signIn("neda");
    const { user } = show(<MyCats />, { me: api.me });
    await user.click(await screen.findByRole("button", { name: "Change Anar" }));
    const dialog = await screen.findByRole("dialog", { name: "Change Anar" });
    await user.clear(within(dialog).getByLabelText("Its name"));
    await user.type(within(dialog).getByLabelText("Its name"), "Gol");
    await user.selectOptions(within(dialog).getByLabelText("Its neighbourhood"), "tehran/tajrish");
    await user.click(within(dialog).getByRole("button", { name: "Save" }));
    expect(await screen.findByRole("button", { name: "Change Gol" })).toBeInTheDocument();
    expect(mine(api)[0]).toMatchObject({ name: "Gol", neighborhood_slug: "tajrish" });
  });

  it("adds time through the payment page", async () => {
    const api = signIn("neda");
    const { user } = show(<MyCats />, { me: api.me });
    await user.click(await screen.findByRole("button", { name: "Add time for Anar" }));
    await user.click(await screen.findByRole("button", { name: "Continue to payment" }));
    await vi.waitFor(() => expect(push).toHaveBeenCalledWith(expect.stringMatching(/^\/cats\/pay\//)));
  });

  it("invites a person without cats to the shop", async () => {
    const api = signIn("sara");
    show(<MyCats />, { me: api.me });
    expect(await screen.findByRole("link", { name: "Give a cat a home" })).toHaveAttribute("href", "/cats");
  });
});

describe("friends page", () => {
  it("lists cats and people", async () => {
    connectSampleApi();
    show(<Friends />);
    expect(await screen.findByText("Kourosh")).toBeInTheDocument();
    expect(screen.getByText(/prefers to stay unnamed/)).toBeInTheDocument();
    expect(screen.getAllByRole("link", { name: /Omid/ }).length).toBeGreaterThan(0);
  });
});

describe("cats for admins", () => {
  it("hides a cat with a reason that its person can read, and shows it again", async () => {
    const api = signIn("owner");
    const { user, unmount } = show(<CatsAdmin />, { me: api.me });
    await user.click(await screen.findByRole("button", { name: "Hide Anar" }));
    const dialog = screen.getByRole("dialog", { name: "Hide Anar" });
    await user.click(within(dialog).getByRole("button", { name: "Hide" }));
    expect(within(dialog).getByLabelText("Reason")).toBeInvalid();
    await user.type(within(dialog).getByLabelText("Reason"), "Unkind name");
    await user.click(within(dialog).getByRole("button", { name: "Hide" }));
    expect(await screen.findByRole("button", { name: "Show Anar" })).toBeInTheDocument();
    expect(onMap(api).map((cat) => cat.name)).not.toContain("Anar");
    unmount();

    logIn(api, "neda");
    const me = api.call("GET", "/api/me").body as Me;
    expect(mine(api)[0]!.hidden_reason).toBe("Unkind name");
    show(<Notifications />, { me });
    expect(await screen.findByText("An admin hid your cat in Bazaar")).toBeInTheDocument();
    expect(screen.getByText("Reason: Unkind name")).toBeInTheDocument();

    logIn(api, "owner");
    const anar = (api.call("GET", "/api/admin/cats?limit=100").body as Page<MyCat>).items.find((cat) => cat.name === "Anar")!;
    expect(api.call("PATCH", `/api/admin/cats/${anar.id}`, { hidden: false }).status).toBe(200);
    expect(onMap(api).map((cat) => cat.name)).toContain("Anar");
  });

  it("changes a price", async () => {
    const api = signIn("owner");
    const { user } = show(<CatsAdmin />, { me: api.me });
    await user.click(screen.getByRole("tab", { name: "Prices" }));
    const lion = await screen.findByLabelText("Lion of Susa");
    await user.clear(lion);
    await user.type(lion, "95000");
    await user.click(screen.getByRole("button", { name: "Save" }));
    expect(await screen.findByText("The prices are saved.")).toBeInTheDocument();
    expect(api.call("GET", "/api/cats/shop").body).toMatchObject({ cats: expect.arrayContaining([{ breed: "lion", weekly_price: 95_000 }]) });
  });

  it("keeps other admins out", () => {
    const { me } = signIn("admin");
    show(<CatsAdmin />, { me });
    expect(screen.queryByText("Toman in total")).not.toBeInTheDocument();
  });
});

describe("finding a cat", () => {
  it("searches by cat, person, place and city, and filters by kind", async () => {
    const api = connectSampleApi();
    const all = (api.call("GET", "/api/cats/friends").body as CatFriends).cats;
    const { user } = show(<Friends />);
    expect(await screen.findByText(`${all.length} cats`)).toBeInTheDocument();
    const field = screen.getByRole("searchbox");
    for (const text of ["anar", "neda bazaar", "anar بازار", "anar tehran"]) {
      await user.clear(field);
      await user.type(field, text);
      expect(screen.getAllByText((_, el) => el?.tagName === "STRONG" && el.textContent === "Anar")).toHaveLength(1);
    }
    await user.clear(field);
    await user.type(field, "zzz");
    expect(screen.getByText(/No cat matches/)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Show all cats" }));
    expect(screen.getByText(`${all.length} cats`)).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText("Kind of cat"), all[0]!.breed);
    const kind = all.filter((cat) => cat.breed === all[0]!.breed).length;
    expect(screen.getByText(kind === 1 ? "1 cat" : `${kind} cats`)).toBeInTheDocument();
  });

  it("starts with the filters in the address", async () => {
    connectSampleApi();
    address.query = "q=anar&city=tehran";
    show(<Friends />);
    expect(await screen.findByText("1 cat")).toBeInTheDocument();
  });

  it("searches for admins too", () => {
    const api = signIn("owner");
    const found = (query: string) => (api.call("GET", `/api/admin/cats?query=${encodeURIComponent(query)}`).body as Page<MyCat>).items.map((cat) => cat.name);
    expect(found("anar")).toEqual(["Anar"]);
    expect(found("بازار")).toContain("Anar");
    expect(found("zzz")).toEqual([]);
  });
});
