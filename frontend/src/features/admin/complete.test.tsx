import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Profile } from "@/features/account/Profile";
import { CatDialog } from "@/features/cats/CatCard";
import { MyCats } from "@/features/cats/MyCats";
import { Notifications } from "@/features/notifications/Notifications";
import type { AdminDonation, AdminDonationDetail, Cat, CatFriends, Content, Me, MapArea, MyCat, MyDonation, Page, Report } from "@/lib/types";
import { signIn } from "@/test/api";
import { show } from "@/test/render";
import { CatsAdmin } from "./CatsAdmin";
import { DonationAdmin } from "./DonationAdmin";
import { PostsAdmin } from "./PostsAdmin";
import { Reports } from "./Reports";

const address = vi.hoisted(() => ({ query: "" }));
vi.mock("next/navigation", () => ({ usePathname: () => "/admin", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams(address.query) }));
afterEach(() => {
  vi.unstubAllGlobals();
  address.query = "";
  window.history.replaceState(null, "", "/");
});

type Api = ReturnType<typeof signIn>;
const get = <T,>(api: Api, path: string) => api.call("GET", `/api${path}`).body as T;
const switchTo = (api: Api, name: string) => {
  api.call("POST", "/api/auth/login", { email: `${name}@example.test`, password: "walk-safely-1" });
  return get<Me>(api, "/me");
};
const onMap = (api: Api) => get<Cat[]>(api, "/cities/tehran/cats").map((cat) => cat.name);
const donationOf = (api: Api, name: string) => get<Page<AdminDonation>>(api, "/admin/donations?limit=100").items.find((one) => one.cat?.name === name)!;
const reports = (api: Api, query = "") => get<Page<Report>>(api, `/admin/reports?limit=100${query}`).items;
const news = (api: Api) => get<Page<{ kind: string; text: string }>>(api, "/notifications").items;

describe("donations for admins", () => {
  it("lists every donation, and finds them by person, cat, place and status", async () => {
    const api = signIn("owner");
    address.query = "tab=donations";
    const { user } = show(<CatsAdmin />, { me: api.me });
    const table = await screen.findByRole("region", { name: "Donations" }).then(() => screen.getAllByRole("row"));
    expect(table.length).toBeGreaterThan(5);
    expect(screen.getAllByText("A gift").length).toBeGreaterThan(0);
    await user.type(screen.getByRole("searchbox"), "anar bazaar");
    await waitFor(() => expect(screen.getByText("1 donation")).toBeInTheDocument());
    await user.clear(screen.getByRole("searchbox"));
    await user.selectOptions(screen.getByLabelText("Status"), "failed");
    await waitFor(() => expect(screen.getAllByRole("row")).toHaveLength(2));
    expect(screen.getAllByRole("link", { name: /^Donation \d+$/ })[0]).toHaveAttribute("href", expect.stringMatching(/^\/admin\/cats\/donations\/\d+$/));
  });

  it("changes a cat, and its person hears about it", async () => {
    const api = signIn("owner");
    const { id } = donationOf(api, "Anar");
    const { user } = show(<DonationAdmin id={String(id)} />, { me: api.me });
    await user.click(await screen.findByRole("button", { name: "Change Anar" }));
    const dialog = within(await screen.findByRole("dialog", { name: "Change Anar" }));
    const name = await dialog.findByLabelText("Name");
    await user.clear(name);
    await user.type(name, "Anarak");
    const day = dialog.getByLabelText("Last day");
    await user.clear(day);
    await user.type(day, "2001-01-01");
    await user.click(dialog.getByRole("button", { name: "Save" }));
    expect(day).toBeInvalid();
    const next = new Date(Date.now() + 40 * 86_400_000).toISOString().slice(0, 10);
    await user.clear(day);
    await user.type(day, next);
    await user.click(dialog.getByRole("button", { name: "Save" }));
    expect(await screen.findByText("Cat changed. Its name is Anarak")).toBeInTheDocument();
    expect(get<AdminDonationDetail>(api, `/admin/donations/${id}`).cat).toMatchObject({ name: "Anarak", ends_at: new Date(`${next}T23:59:59`).toISOString() });
    switchTo(api, "neda");
    expect(news(api)[0]).toMatchObject({ kind: "cat_changed", text: "Anarak" });
  });

  it("deletes a donation with a reason: the cat leaves, the record stays, the person knows", async () => {
    const api = signIn("owner");
    const { id } = donationOf(api, "Anar");
    const before = get(api, "/admin/income") as { total: number };
    const { user, unmount } = show(<DonationAdmin id={String(id)} />, { me: api.me });
    await user.click(await screen.findByRole("button", { name: "Delete donation" }));
    const dialog = within(screen.getByRole("dialog", { name: `Delete donation ${id}?` }));
    await user.click(dialog.getByRole("button", { name: "Delete donation" }));
    expect(dialog.getByLabelText("Reason")).toBeInvalid();
    expect(onMap(api)).toContain("Anar");
    await user.type(dialog.getByLabelText("Reason"), "Paid twice");
    await user.click(dialog.getByRole("button", { name: "Delete donation" }));
    expect(await screen.findByText("Donation deleted. Reason: Paid twice")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Delete donation" })).not.toBeInTheDocument();
    expect(onMap(api)).not.toContain("Anar");
    expect(get(api, "/admin/income")).toMatchObject({ total: before.total });
    expect(api.call("POST", `/api/admin/donations/${id}/delete`, { reason: "again" }).status).toBe(409);
    unmount();

    const me = switchTo(api, "neda");
    expect(news(api)[0]).toMatchObject({ kind: "donation_deleted", text: "Paid twice" });
    show(<MyCats />, { me });
    expect(await screen.findByText("An admin deleted this. Reason: Paid twice")).toBeInTheDocument();
  });

  it("takes only the added days when a later payment is deleted", () => {
    const api = signIn("neda");
    const [cat] = get<MyCat[]>(api, "/me/cats");
    const { id } = api.call("POST", "/api/donations", { kind: "extend", cat_id: cat!.id, days: 7, anonymous: false }).body as { id: number };
    api.call("POST", `/api/sample/payments/${id}`, { result: "paid" });
    expect(get<MyDonation[] | Page<MyDonation>>(api, "/me/donations")).toMatchObject({ items: expect.arrayContaining([expect.objectContaining({ id, status: "paid", deleted_reason: null })]) });
    switchTo(api, "owner");
    expect(api.call("POST", `/api/admin/donations/${id}/delete`, { reason: "Refunded" }).status).toBe(200);
    switchTo(api, "neda");
    const after = get<MyCat[]>(api, "/me/cats")[0]!;
    expect(Math.abs(new Date(after.ends_at!).getTime() - new Date(cat!.ends_at!).getTime())).toBeLessThan(1000);
  });

  it("keeps other admins and visitors out", () => {
    const api = signIn("owner");
    const { id } = donationOf(api, "Anar");
    for (const name of ["admin", "neda"]) {
      switchTo(api, name);
      expect(api.call("GET", "/api/admin/donations").status).toBe(403);
      expect(api.call("GET", `/api/admin/donations/${id}`).status).toBe(403);
      expect(api.call("POST", `/api/admin/donations/${id}/delete`, { reason: "no" }).status).toBe(403);
    }
  });
});

describe("reporting cats and people", () => {
  it("sends a report about a cat, which an admin upholds: the cat goes, and both sides hear", async () => {
    const api = signIn("sara");
    const cat = get<CatFriends>(api, "/cats/friends").cats.find((one) => one.name === "Anar")!;
    const { user, unmount } = show(<CatDialog cat={cat} onClose={vi.fn()} />, { me: api.me });
    await user.click(screen.getByRole("button", { name: "Report" }));
    await user.click(screen.getByRole("button", { name: "Send report" }));
    expect(await screen.findByText("Thank you. An admin will look at it.")).toBeInTheDocument();
    expect(api.call("POST", `/api/cats/${cat.id}/reports`, { reason: "Spam", details: "" }).status).toBe(409);
    unmount();

    const owner = switchTo(api, "owner");
    const page = show(<Reports />, { me: owner });
    await page.user.selectOptions(await screen.findByLabelText("About"), "cat");
    await page.user.click(await screen.findByRole("button", { name: "Hide cat" }));
    await page.user.click(within(screen.getByRole("dialog", { name: "Hide this cat?" })).getByRole("button", { name: "Hide cat" }));
    await waitFor(() => expect(onMap(api)).not.toContain("Anar"));

    // The admin has second thoughts.
    await page.user.click(screen.getByRole("tab", { name: "Decided" }));
    await page.user.click(await screen.findByRole("button", { name: "Decide again" }));
    await page.user.click(screen.getByRole("button", { name: "Show the cat again" }));
    await waitFor(() => expect(onMap(api)).toContain("Anar"));
    page.unmount();

    const sara = switchTo(api, "sara");
    expect(news(api).slice(0, 2).map((one) => one.kind)).toEqual(["report_dismissed", "report_upheld"]);
    show(<Notifications />, { me: sara });
    expect(await screen.findByText("You were right about “Anar”. An admin dealt with it. Thank you.")).toBeInTheDocument();
  });

  it("does not let people report themselves, their cat or their post", async () => {
    const api = signIn("neda");
    const [cat] = get<MyCat[]>(api, "/me/cats");
    const post = get<Page<Content>>(api, `/users/${api.me.id}/contents`).items[0]!;
    for (const path of [`/users/${api.me.id}`, `/cats/${cat!.id}`, `/contents/${post.id}`]) {
      expect(api.call("POST", `/api${path}/reports`, { reason: "Spam", details: "" }).status).toBe(403);
    }
    show(<Profile id={String(api.me.id)} />, { me: api.me });
    expect(await screen.findByRole("heading", { name: api.me.display_name })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Report" })).not.toBeInTheDocument();
  });

  it("bans a reported person, only for admins who may ban everywhere", () => {
    const api = signIn("sara");
    const mina = switchTo(api, "mina");
    switchTo(api, "sara");
    expect(api.call("POST", `/api/users/${mina.id}/reports`, { reason: "Spam", details: "" }).status).toBe(201);
    switchTo(api, "admin");
    expect(reports(api, "&kind=user")).toHaveLength(0);
    switchTo(api, "owner");
    const [report] = reports(api, "&kind=user");
    expect(report!.user!.id).toBe(mina.id);
    expect(api.call("POST", `/api/admin/reports/${report!.id}/resolve`, { upheld: true }).status).toBeLessThan(300);
    expect(switchTo(api, "mina").ban?.reason).toBe("Spam");
  });
});

describe("reports page", () => {
  it("searches, and says when nothing matches", async () => {
    const api = signIn("owner");
    const { user } = show(<Reports />, { me: api.me });
    await user.type(await screen.findByRole("searchbox"), "advert");
    await waitFor(() => expect(within(screen.getByRole("list", { name: "Open reports" })).getAllByRole("button")).toHaveLength(1));
    await user.type(screen.getByRole("searchbox"), "zzz");
    expect(await screen.findByText(/No report matches/)).toBeInTheDocument();
  });
});

describe("posts for admins", () => {
  it("finds a post, hides it with a reason and shows it again", async () => {
    const api = signIn("owner");
    const { user } = show(<PostsAdmin />, { me: api.me });
    await user.type(await screen.findByRole("searchbox"), "taxi fare bazaar");
    const remove = await waitFor(() => {
      const buttons = screen.getAllByRole("button", { name: "Remove: Agree the taxi fare first" });
      expect(buttons).toHaveLength(1);
      return buttons[0]!;
    });
    await user.click(remove);
    await user.type(screen.getByLabelText("Reason"), "Out of date");
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Remove" }));
    // Admins still read what they removed.
    const restore = await screen.findByRole("button", { name: "Restore: Agree the taxi fare first" });
    await user.selectOptions(screen.getByLabelText("Status"), "removed");
    expect(await screen.findByText("1 post")).toBeInTheDocument();
    expect(restore).toBeDefined();
    await user.click(await screen.findByRole("button", { name: "Restore: Agree the taxi fare first" }));
    await user.type(screen.getByLabelText("Reason"), "Right after all");
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Restore" }));
    expect(await screen.findByText(/No post matches/)).toBeInTheDocument();
  });

  it("shows admins only the cities they look after", () => {
    const api = signIn("admin");
    const seen = get<Page<Content>>(api, "/admin/contents?limit=100").items;
    expect(new Set(seen.map((post) => post.city_slug))).toEqual(new Set(["tehran"]));
    switchTo(api, "neda");
    expect(api.call("GET", "/api/admin/contents").status).toBe(403);
    expect(get<MapArea[]>(api, "/cities/tehran/map").length).toBeGreaterThan(0);
  });
});
