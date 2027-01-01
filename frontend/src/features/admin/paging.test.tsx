import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { Content, Page, Report } from "@/lib/types";
import { signIn } from "@/test/api";
import { show } from "@/test/render";
import { PostsAdmin } from "./PostsAdmin";
import { Reports } from "./Reports";

vi.mock("next/navigation", () => ({ usePathname: () => "/admin", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams(window.location.search) }));
afterEach(() => {
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

type Api = ReturnType<typeof signIn>;
const open = (address: string) => window.history.replaceState(null, "", address);
const get = <T,>(api: Api, path: string) => api.call("GET", `/api${path}`).body as Page<T>;
const reports = (api: Api, query = "") => get<Report>(api, `/admin/reports?limit=100${query}`);
const bazaar = (api: Api) => get<Content>(api, "/cities/tehran/neighborhoods/bazaar/contents?limit=100").items;
/** Leaves only the newest `count` open reports. */
const leave = (api: Api, count: number) => {
  for (const { id } of reports(api).items.slice(count)) api.call("POST", `/api/admin/reports/${id}/resolve`, { upheld: false });
};
const list = async (name = "Open reports") => within(await screen.findByRole("list", { name }));

describe("reported reviews", () => {
  it("turns pages, and starts again at the first one after a search", async () => {
    const api = signIn("owner");
    const { total } = reports(api);
    expect(total).toBeGreaterThan(20);
    const { user } = show(<Reports />, { me: api.me });
    expect((await list()).getAllByRole("button")).toHaveLength(20);
    expect(screen.getByText(`${total} reports`)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Next" }));
    await waitFor(async () => expect((await list()).getAllByRole("button")).toHaveLength(total - 20));
    expect(window.location.search).toBe("?page=2");

    await user.type(screen.getByRole("searchbox"), "advert");
    expect(await screen.findByText("1 report")).toBeInTheDocument();
    expect(window.location.search).toBe("?q=advert");
    expect((await list()).getAllByRole("button")).toHaveLength(1);
    expect(screen.queryByText(/^\d of \d$/)).not.toBeInTheDocument();
  });

  it("pages the decided ones too, and each tab starts at its first page", async () => {
    const api = signIn("owner");
    for (const { id } of reports(api).items.slice(0, 22)) api.call("POST", `/api/admin/reports/${id}/resolve`, { upheld: false });
    open("/admin/reports?status=decided&page=2");
    const { user } = show(<Reports />, { me: api.me });
    expect((await list("Decided")).getAllByRole("button")).toHaveLength(2);
    await user.click(screen.getByRole("tab", { name: "Open" }));
    await list();
    expect(window.location.search).toBe("");
  });

  it("goes to the page before when the last one gets empty", async () => {
    const api = signIn("owner");
    leave(api, 21);
    open("/admin/reports?page=2");
    const { user } = show(<Reports />, { me: api.me });
    expect((await list()).getAllByRole("button")).toHaveLength(1);
    await user.click(screen.getByRole("button", { name: "Dismiss report" }));
    await waitFor(async () => expect((await list()).getAllByRole("button")).toHaveLength(20));
    expect(screen.getByText("20 reports")).toBeInTheDocument();
    expect(document.activeElement?.tagName).toBe("H2");
  });

  it("opens the next report after a decision, with the focus on it", async () => {
    const api = signIn("owner");
    leave(api, 3);
    const names = reports(api).items.map(({ reason }) => reason);
    const { user } = show(<Reports />, { me: api.me });
    await user.click((await list()).getAllByRole("button")[1]!);
    await user.click(screen.getByRole("button", { name: "Dismiss report" }));
    await waitFor(async () => expect((await list()).getAllByRole("button")).toHaveLength(2));
    expect((await list()).getAllByRole("button")[1]).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByRole("heading", { name: names[2] })).toHaveFocus();

    await user.click(screen.getByRole("button", { name: "Dismiss report" }));
    await waitFor(async () => expect((await list()).getAllByRole("button")).toHaveLength(1));
    await user.click(screen.getByRole("button", { name: "Dismiss report" }));
    expect((await screen.findByText(/Every report is handled/)).closest("[tabindex]")).toHaveFocus();
  });

  it("says how many reports are about the same review, and closes them together", async () => {
    const api = signIn("owner");
    const twice = reports(api).items.filter(({ open_reports }) => open_reports > 1);
    expect(twice.length).toBeGreaterThan(1);
    const { total } = reports(api);
    const id = twice[0]!.content!.id;
    const same = reports(api).items.filter(({ content }) => content?.id === id).length;
    show(<Reports />, { me: api.me });
    await list();
    expect(screen.getAllByText(`${same} open reports`).length).toBeGreaterThan(0);
    api.call("POST", `/api/admin/reports/${twice[0]!.id}/resolve`, { upheld: true });
    expect(reports(api).total).toBe(total - same);
  });

  it("shows the whole review", async () => {
    const api = signIn("neda");
    const review = bazaar(api).find(({ images }) => images.length > 1)!;
    expect(api.call("POST", `/api/contents/${review.id}/reports`, { reason: "Other", details: "Who is in the picture?" }).status).toBe(201);
    api.call("POST", "/api/auth/login", { email: "owner@example.test", password: "walk-safely-1" });
    open("/admin/reports?q=who+is+in");
    show(<Reports />, { me: api.call("GET", "/api/me").body as Api["me"] });
    const details = within(await screen.findByRole("region", { name: "Something else" }));
    expect(details.getByText(review.body)).toBeInTheDocument();
    expect(details.getByText("Daytime safety")).toBeInTheDocument();
    expect(details.getAllByRole("img").length).toBeGreaterThanOrEqual(review.images.length);
    expect(details.getByText("Votes").nextElementSibling).toHaveTextContent(String(review.score));
    expect(details.getByRole("link", { name: review.author!.display_name })).toHaveAttribute("href", `/users/${review.author!.id}`);
    expect(details.getByRole("link", { name: "Neda" })).toBeInTheDocument();
    expect(details.getByText("Who is in the picture?")).toBeInTheDocument();
    expect(details.getByRole("link", { name: /^Bazaar/ })).toBeInTheDocument();
  });

  it("bans the writer with a reason, but offers it only for a named one", async () => {
    const api = signIn("omid");
    const [named, unnamed] = [bazaar(api).find(({ author }) => author?.display_name === "Neda")!, bazaar(api).find(({ anonymous }) => anonymous)!];
    for (const { id } of [named, unnamed]) expect(api.call("POST", `/api/contents/${id}/reports`, { reason: "Other", details: `About ${id}` }).status).toBe(201);
    api.call("POST", "/api/auth/login", { email: "owner@example.test", password: "walk-safely-1" });
    const me = api.call("GET", "/api/me").body as Api["me"];
    open(`/admin/reports?q=About+${unnamed.id}`);
    const first = show(<Reports />, { me });
    expect(await screen.findByText(/^Unnamed/)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Ban writer" })).not.toBeInTheDocument();
    first.unmount();

    open(`/admin/reports?q=About+${named.id}`);
    const { user } = show(<Reports />, { me });
    await user.click(await screen.findByRole("button", { name: "Ban writer" }));
    const dialog = within(screen.getByRole("dialog", { name: "Ban Neda?" }));
    await user.type(dialog.getByLabelText("Reason"), "Adverts");
    await user.click(dialog.getByRole("button", { name: "Ban" }));
    expect(await screen.findByText(/^Neda is banned until/)).toBeInTheDocument();
  });
});

describe("the list of reviews", () => {
  const rows = async () => (await screen.findAllByRole("rowheader")).length;

  it("filters by aspect and kind, and keeps the filters and the page in the address", async () => {
    const api = signIn("owner");
    const found = (query: string) => get<Content>(api, `/admin/contents?limit=1&${query}`).total;
    const phone = found("aspect=phone");
    expect(phone).toBeGreaterThan(20);
    open("/admin/posts?page=2");
    const { user } = show(<PostsAdmin />, { me: api.me });
    await screen.findByText(/^2 of /);
    await user.selectOptions(await screen.findByLabelText("Rates"), await screen.findByRole("option", { name: "Phone safety" }));
    expect(await screen.findByText(`${phone} results`)).toBeInTheDocument();
    expect(window.location.search).toBe("?aspect=phone");
    expect(screen.getByText(/^1 of /)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Next" }));
    await waitFor(() => expect(window.location.search).toBe("?aspect=phone&page=2"));

    // Replies rate nothing.
    await user.selectOptions(screen.getByLabelText("About"), "Reply");
    expect(await screen.findByText(/Nothing matches/)).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText("Rates"), "Any aspect");
    expect(await screen.findByText(`${found("kind=comment")} results`)).toBeInTheDocument();
    expect(window.location.search).toBe("?kind=comment");
  });

  it("opens with the filters of the address, and shows no buttons for a single page", async () => {
    const api = signIn("owner");
    open("/admin/posts?q=hold+your+bag&city=tehran&aspect=phone");
    show(<PostsAdmin />, { me: api.me });
    expect(await screen.findByText("1 result")).toBeInTheDocument();
    expect(await rows()).toBe(1);
    expect(screen.getByRole("rowheader")).toHaveTextContent(/Hold your bag.*Phone safety/s);
    expect(screen.queryByRole("button", { name: "Next" })).not.toBeInTheDocument();
  });

  it("shows the pictures of a review", async () => {
    const api = signIn("owner");
    open("/admin/posts?q=lane+behind+the+gate");
    show(<PostsAdmin />, { me: api.me });
    expect(within(await screen.findByRole("rowheader")).getAllByRole("img").length).toBeGreaterThan(1);
  });
});
