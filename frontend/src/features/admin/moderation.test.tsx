import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { PostList } from "@/features/content/PostList";
import type { Content, Page } from "@/lib/types";
import { signIn } from "@/test/api";
import { adminWith, show } from "@/test/render";
import { Overview } from "./Overview";
import { Reports } from "./Reports";
import { Users } from "./Users";

vi.mock("next/navigation", () => ({ usePathname: () => "/admin", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));
afterEach(() => vi.unstubAllGlobals());

const publicTitles = (call: ReturnType<typeof signIn>["call"]) =>
  (call("GET", "/api/cities/tehran/neighborhoods/bazaar/contents?limit=100").body as Page<Content>).items.map((item) => item.title);

describe("overview", () => {
  it("shows what needs attention, with links to it", async () => {
    const { me } = signIn("admin");
    show(<Overview />, { me });
    expect(await screen.findByRole("link", { name: /Open reports\s*3/ })).toHaveAttribute("href", "/admin/reports");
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
  it("dismisses one and removes the post of another", async () => {
    const { me, call } = signIn("admin");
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
    await user.click(screen.getByRole("button", { name: "Remove post" }));
    await user.click(within(screen.getByRole("dialog", { name: "Remove this post?" })).getByRole("button", { name: "Remove post" }));
    await waitFor(() => expect(screen.queryByRole("button", { name: /^Unkind language/ })).not.toBeInTheDocument());
    expect(publicTitles(call)).not.toContain(title);
  });
});

describe("removing from the page itself", () => {
  it("removes with a reason and restores", async () => {
    const { me, call } = signIn("owner");
    const { user } = show(<PostList place={{ city_slug: "tehran", neighborhood_slug: "bazaar" }} onNote={vi.fn()} />, { me });
    const card = within((await screen.findByRole("heading", { name: "Agree the taxi fare first" })).closest("article")!);
    await user.click(card.getByRole("button", { name: "Remove" }));
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Remove" }));
    expect(screen.getByLabelText("Reason")).toBeInvalid();
    await user.type(screen.getByLabelText("Reason"), "Out of date");
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Remove" }));
    expect(await card.findByText("An admin removed this post.")).toBeInTheDocument();
    expect(publicTitles(call)).not.toContain("Agree the taxi fare first");

    await user.click(card.getByRole("button", { name: "Restore" }));
    await user.type(screen.getByLabelText("Reason"), "It is right after all");
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Restore" }));
    expect(await card.findByRole("heading", { name: "Agree the taxi fare first" })).toBeInTheDocument();
  });

  it("is only for admins with the permission", async () => {
    const { call } = signIn("neda");
    show(<PostList place={{ city_slug: "tehran", neighborhood_slug: "bazaar" }} onNote={vi.fn()} />, { me: adminWith("users.view") });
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
});
