import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { PostList } from "@/features/content/PostList";
import type { AdminUser, Content, Me, Page, Report } from "@/lib/types";
import { samplePassword } from "@/sample/data";
import { signIn } from "@/test/api";
import { adminWith, show } from "@/test/render";
import { Overview } from "./Overview";
import { Reports } from "./Reports";
import { Users } from "./Users";

// The address of the test itself, so that a page opens with the filters in it.
vi.mock("next/navigation", () => ({ usePathname: () => "/admin", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams(window.location.search) }));
afterEach(() => {
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

const publicTitles = (call: ReturnType<typeof signIn>["call"]) =>
  (call("GET", "/api/cities/tehran/neighborhoods/bazaar/contents?limit=100").body as Page<Content>).items.map((item) => item.title);

describe("overview", () => {
  it("shows what needs attention, with links to it", async () => {
    const { me } = signIn("admin");
    show(<Overview />, { me });
    expect(await screen.findByRole("link", { name: /Open reports\s*27/ })).toHaveAttribute("href", "/admin/reports");
    expect(screen.getByRole("link", { name: /Neighbourhoods open\s*40/ })).toBeInTheDocument();
    expect(await screen.findByRole("progressbar", { name: "District 1" })).toBeInTheDocument();
  });

  it("asks only for what the admin may see", () => {
    const fetch = vi.fn();
    vi.stubGlobal("fetch", fetch);
    show(<Overview />, { me: adminWith("users.view") });
    expect(fetch).not.toHaveBeenCalled();
    expect(screen.getByText("See users")).toBeInTheDocument();
  });
});

describe("reports", () => {
  it("dismisses one and removes the review of another", async () => {
    const { me, call } = signIn("admin");
    // Only the three newest, which are about the bazaar.
    for (const { id } of (call("GET", "/api/admin/reports?limit=100").body as Page<Report>).items.slice(3)) call("POST", `/api/admin/reports/${id}/resolve`, { upheld: false });
    const { user } = show(<Reports />, { me });
    const list = within(await screen.findByRole("list", { name: "Open reports" }));
    expect(list.getAllByRole("button")).toHaveLength(3);

    await user.click(list.getByRole("button", { name: /^Spam/ }));
    await user.click(screen.getByRole("button", { name: "Dismiss report" }));
    await waitFor(() => expect(screen.queryByRole("button", { name: /^Spam/ })).not.toBeInTheDocument());
    expect(publicTitles(call)).toContain("Agree the taxi fare first");

    const last = screen.getByRole("button", { name: /^Unkind language/ });
    const title = last.querySelector(".line-clamp-1")!.textContent!;
    expect(publicTitles(call)).toContain(title);
    await user.click(last);
    await user.click(screen.getByRole("button", { name: "Remove review" }));
    await user.click(within(screen.getByRole("dialog", { name: "Remove this review?" })).getByRole("button", { name: "Remove review" }));
    await waitFor(() => expect(screen.queryByRole("button", { name: /^Unkind language/ })).not.toBeInTheDocument());
    expect(publicTitles(call)).not.toContain(title);
  });
});

describe("removing from the page itself", () => {
  it("removes with a reason and restores", async () => {
    const { me, call } = signIn("owner");
    const { user } = show(<PostList place={{ city_slug: "tehran", neighborhood_slug: "bazaar" }} />, { me });
    const card = within((await screen.findByRole("heading", { name: "Agree the taxi fare first" })).closest("article")!);
    await user.click(card.getByRole("button", { name: "Remove" }));
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Remove" }));
    expect(screen.getByLabelText("Reason")).toBeInvalid();
    await user.type(screen.getByLabelText("Reason"), "Out of date");
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Remove" }));
    expect(await card.findByText("An admin removed this.")).toBeInTheDocument();
    expect(publicTitles(call)).not.toContain("Agree the taxi fare first");

    await user.click(card.getByRole("button", { name: "Restore" }));
    await user.type(screen.getByLabelText("Reason"), "It is right after all");
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Restore" }));
    expect(await card.findByRole("heading", { name: "Agree the taxi fare first" })).toBeInTheDocument();
  });

  it("is only for admins with the permission", async () => {
    const { call } = signIn("neda");
    show(<PostList place={{ city_slug: "tehran", neighborhood_slug: "bazaar" }} />, { me: adminWith("users.view") });
    await screen.findByRole("heading", { name: "Agree the taxi fare first" });
    expect(screen.queryByRole("button", { name: "Remove" })).not.toBeInTheDocument();
    expect(call("PATCH", "/api/admin/contents/1", { removed: true, reason: "No" }).status).toBe(403);
  });
});

describe("users", () => {
  it("needs a reason to ban, and can lift the ban", async () => {
    const { me } = signIn("admin");
    const { user } = show(<Users />, { me });
    await user.click(await screen.findByRole("button", { name: "Ban Omid" }));
    const dialog = within(screen.getByRole("dialog", { name: "Ban Omid?" }));
    await user.click(dialog.getByRole("button", { name: "Ban" }));
    expect(dialog.getByLabelText("Reason")).toBeInvalid();
    await user.type(dialog.getByLabelText("Reason"), "Spam");
    await user.click(dialog.getByRole("button", { name: "Ban" }));
    expect(await screen.findByText(/^Omid is banned until \d\d\/\d\d\/\d{4}\.$/)).toBeInTheDocument();
    await user.click(await screen.findByRole("button", { name: "Lift ban of Omid" }));
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Lift ban" }));
    expect(await screen.findByRole("button", { name: "Ban Omid" })).toBeInTheDocument();
  });

  it("does not let an admin ban an admin, themselves or the owner", async () => {
    const { me, call } = signIn("admin");
    show(<Users />, { me });
    await screen.findByRole("button", { name: "Ban Neda" });
    expect(screen.queryByRole("button", { name: "Ban Arash" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Ban Parisa" })).not.toBeInTheDocument();
    expect(call("POST", "/api/admin/users/1/ban", { reason: "No" }).status).toBe(403);
  });

  it("lets the owner ban an admin", async () => {
    const { me } = signIn("owner");
    show(<Users />, { me });
    expect(await screen.findByRole("button", { name: "Ban Arash" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Ban Parisa" })).not.toBeInTheDocument();
  });

  it("searches", async () => {
    const { me } = signIn("admin");
    const { user } = show(<Users />, { me });
    await user.type(await screen.findByLabelText("Search by name"), "mi");
    expect(await screen.findByText("2 users")).toBeInTheDocument();
  });

  type Call = ReturnType<typeof signIn>["call"];
  const found = (call: Call, query: string) => call("GET", `/api/admin/users?${query}`).body as Page<AdminUser>;
  const namesOf = ({ items }: Page<AdminUser>) => items.map(({ display_name }) => display_name);
  const rows = async () => (await screen.findAllByRole("rowheader")).map((cell) => within(cell).getByRole("link").querySelector("bdi")!.textContent);
  const open = (address: string) => window.history.replaceState(null, "", address);

  it("lists only banned people", async () => {
    vi.useFakeTimers({ toFake: ["Date"], now: Date.now() - 5 * 86_400_000 });
    const { call } = signIn("owner");
    // This ban lasts one day, so it is over today.
    expect(call("POST", "/api/admin/users/6/ban", { reason: "Over" }).status).toBe(201);
    vi.useRealTimers();
    call("POST", "/api/admin/users/3/ban", { reason: "Lifted" });
    call("DELETE", "/api/admin/users/3/ban");
    call("POST", "/api/admin/users/4/ban", { reason: "Active" });
    // Kian's ban of seven days began five days ago in this sample.
    expect(found(call, "status=banned")).toMatchObject({ total: 2 });
    expect(namesOf(found(call, "status=banned"))).toEqual(["Mina", "Kian"]);
    expect(namesOf(found(call, "status=banned&query=mi"))).toEqual(["Mina"]);

    open("/admin/users?status=banned");
    show(<Users />, { me: call("GET", "/api/me").body as Me });
    expect(await rows()).toEqual(["Mina", "Kian"]);
    expect(screen.getByLabelText("Status")).toHaveDisplayValue("Banned now");
    expect(screen.getByText("2 users")).toBeInTheDocument();
  });

  it("lists only admins", async () => {
    const { me, call } = signIn("owner");
    expect(found(call, "status=admins")).toMatchObject({ total: 2 });
    const { user } = show(<Users />, { me });
    await user.selectOptions(await screen.findByLabelText("Status"), "Admins");
    await waitFor(async () => expect(await rows()).toEqual(["Parisa", "Arash"]));
  });

  it("refuses a status it does not know, and people without the permission", async () => {
    const { me, call } = signIn("owner");
    for (const status of ["everyone", ""]) expect(call("GET", `/api/admin/users?status=${status}`)).toMatchObject({ status: 400, body: { error: { code: "invalid" } } });
    open("/admin/users?status=everyone");
    show(<Users />, { me });
    expect(await rows()).toHaveLength(7);
    expect(screen.getByLabelText("Status")).toHaveDisplayValue("Everyone");
    call("POST", "/api/auth/login", { email: "neda@example.test", password: samplePassword });
    expect(call("GET", "/api/admin/users?status=banned")).toMatchObject({ status: 403, body: { error: { code: "not_allowed" } } });
  });

  /** Enough people for two pages. */
  const crowd = (call: Call) => {
    for (let i = 0; i < 20; i++) call("POST", "/api/auth/register", { display_name: `Walker ${i}`, email: `walker${i}@example.test`, password: samplePassword });
    call("POST", "/api/auth/login", { email: "owner@example.test", password: samplePassword });
  };

  it("keeps the filter in the address", async () => {
    const { me, call } = signIn("owner");
    crowd(call);
    const { user } = show(<Users />, { me });
    await user.click(await screen.findByRole("button", { name: "Next" }));
    expect(await screen.findByText("2 of 2")).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText("Status"), "Banned now");
    expect(window.location.search).toBe("?status=banned");
    await waitFor(async () => expect(await rows()).toEqual(["Kian"]));

    await user.selectOptions(screen.getByLabelText("Status"), "Everyone");
    expect(window.location.search).toBe("");
    expect(await screen.findByText("1 of 2")).toBeInTheDocument();
  });

  it("goes to the page before when the last one gets empty", async () => {
    const { me, call } = signIn("owner");
    crowd(call);
    const walkers = found(call, "query=walker&limit=100").items;
    for (const { id } of walkers) call("POST", `/api/admin/users/${id}/ban`, { reason: "Spam" });
    open("/admin/users?status=banned");
    const { user } = show(<Users />, { me });
    await user.click(await screen.findByRole("button", { name: "Next" }));
    await user.click(await screen.findByRole("button", { name: "Lift ban of Walker 19" }));
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Lift ban" }));
    expect(await screen.findByText("20 users")).toBeInTheDocument();
    expect(await rows()).toHaveLength(20);
  });

  it("offers everyone when nobody matches", async () => {
    const { me } = signIn("owner");
    open("/admin/users?status=banned&q=mina");
    const { user } = show(<Users />, { me });
    expect(await screen.findByText("Nobody matches.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Show everyone" }));
    await waitFor(async () => expect(await rows()).toHaveLength(7));
    expect(window.location.search).toBe("");
    expect(screen.getByLabelText("Search by name")).toHaveValue("");
  });

  it("opens banned people from the overview", async () => {
    const { me } = signIn("owner");
    show(<Overview />, { me });
    const link = await screen.findByRole("link", { name: /Users banned now\s*1/ });
    expect(link).toHaveAttribute("href", "/admin/users?status=banned");
    open(link.getAttribute("href")!);
    show(<Users />, { me });
    expect(await rows()).toEqual(["Kian"]);
  });

  it("shows why somebody is banned", async () => {
    const { me } = signIn("owner");
    const { user } = show(<Users />, { me });
    const reason = await screen.findByText("Reason: Unkind replies");
    expect(reason).toHaveAttribute("dir", "auto");
    expect(reason.closest("tr")).toHaveTextContent(/Kian.*Banned until/);
    await user.click(screen.getByRole("button", { name: "Lift ban of Kian" }));
    expect(within(screen.getByRole("dialog")).getByText("Reason: Unkind replies")).toHaveAttribute("dir", "auto");
  });
});
