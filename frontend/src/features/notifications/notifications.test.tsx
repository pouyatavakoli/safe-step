import { screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Aspect, Content, Me, Notification, Page } from "@/lib/types";
import { samplePassword } from "@/sample/data";
import { signIn } from "@/test/api";
import { person, show } from "@/test/render";
import { Bell } from "./Bell";
import { Notifications } from "./Notifications";

const refresh = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ usePathname: () => "/notifications", useRouter: () => ({ push: vi.fn(), refresh }), useSearchParams: () => new URLSearchParams() }));
beforeEach(() => refresh.mockReset());
afterEach(() => vi.unstubAllGlobals());

const newsOf = (call: ReturnType<typeof signIn>["call"], name: string) => {
  call("POST", "/api/auth/login", { email: `${name}@example.test`, password: samplePassword });
  return (call("GET", "/api/notifications?limit=100").body as Page<Notification>).items;
};

describe("notifications", () => {
  it("tells the writer about a reply, but not about their own", () => {
    const { call, me } = signIn("mina");
    const post = (call("GET", `/api/users/${me.id}/contents`).body as Page<Content>).items[0]!;
    const before = newsOf(call, "mina").length;
    call("POST", `/api/contents/${post.id}/replies`, { body: "My own words" });
    expect(newsOf(call, "mina")).toHaveLength(before);
    newsOf(call, "neda");
    call("POST", `/api/contents/${post.id}/replies`, { body: "Thank you!" });
    expect(newsOf(call, "mina")[0]).toMatchObject({ kind: "reply", read: false, text: "Thank you!", content_id: post.id, actor: { display_name: "Neda" } });
  });

  it("tells the writer why an admin removed a post", () => {
    const { call, me } = signIn("mina");
    const post = (call("GET", `/api/users/${me.id}/contents`).body as Page<Content>).items[0]!;
    newsOf(call, "owner");
    call("PATCH", `/api/admin/contents/${post.id}`, { removed: true, reason: "An advert" });
    expect(newsOf(call, "mina")[0]).toMatchObject({ kind: "post_removed", text: "An advert" });
  });

  /** Writes something as Neda, and removes it as the owner. */
  const removed = (call: ReturnType<typeof signIn>["call"], body: Record<string, unknown>, path = "/api/cities/tehran/neighborhoods/bazaar/contents") => {
    newsOf(call, "neda");
    const { id } = call("POST", path, body).body as Content;
    newsOf(call, "owner");
    call("PATCH", `/api/admin/contents/${id}`, { removed: true, reason: "Spam" });
    return id;
  };

  it("names the post that was removed", async () => {
    const { call, me } = signIn("neda");
    const lamp = "The lamp by the bridge has been out for a week, so take the other street after dark, please.";
    const first = (call("GET", "/api/cities/tehran/neighborhoods/bazaar/contents").body as Page<Content>).items[0]!;
    const night = (call("GET", "/api/aspects").body as Aspect[]).find(({ key }) => key === "night")!;
    const review = (body: string, stars?: number) => ({ body, aspects: stars ? [{ aspect_id: night.id, stars }] : [], image_ids: [] });
    removed(call, review("Carry small notes for the bakery"));
    removed(call, review(lamp));
    removed(call, review("a".repeat(90)));
    removed(call, review("", 2));
    removed(call, { body: "Not true at all" }, `/api/contents/${first.id}/replies`);

    const news = newsOf(call, "neda").filter((item) => item.kind === "post_removed").sort((a, b) => a.id - b.id);
    const start = "The lamp by the bridge has been out for a week, so take the other street after…";
    expect(news.map((item) => item.post)).toEqual([
      { kind: "review", text: "Carry small notes for the bakery" },
      { kind: "review", text: start },
      { kind: "review", text: `${"a".repeat(80)}…` },
      { kind: "review", text: "" },
      { kind: "comment", text: "Not true at all" },
    ]);
    expect(newsOf(call, "neda").filter((item) => item.kind !== "post_removed").every((item) => item.post === null)).toBe(true);

    show(<Notifications />, { me });
    const row = await screen.findByRole("link", { name: /Review: Carry small notes for the bakery Reason: Spam/ });
    expect(row).toHaveAttribute("href", "/rules");
    expect(screen.getByText(start)).toHaveAttribute("dir", "auto");
    expect(screen.getByText("Review")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: /Reply: Not true at all/ })).toBeInTheDocument();
  });

  it("still works when the removed post is deleted", async () => {
    const { call, me } = signIn("neda");
    const id = removed(call, { body: "Carry small notes for the bakery", aspects: [], image_ids: [] });
    // Only a post that an admin restored can be deleted by its writer.
    call("PATCH", `/api/admin/contents/${id}`, { removed: false, reason: "A mistake" });
    newsOf(call, "neda");
    expect(call("DELETE", `/api/contents/${id}`).status).toBe(204);
    expect(newsOf(call, "neda")[0]).toMatchObject({ kind: "post_removed", post: null });
    show(<Notifications />, { me });
    const row = await screen.findByRole("link", { name: /An admin removed something you wrote in Bazaar Reason: Spam/ });
    expect(row).not.toHaveTextContent("bakery");
  });

  it("marks everything as read when the page opens", async () => {
    const { call, me } = signIn("mina");
    newsOf(call, "owner");
    const waiting = call("GET", "/api/admin/applications").body as { id: number; user: { id: number } }[];
    call("POST", `/api/admin/applications/${waiting.find((a) => a.user.id === me.id)!.id}/decide`, { approve: true });
    newsOf(call, "mina");
    expect((call("GET", "/api/me").body as Me).unread_count).toBeGreaterThan(0);
    show(<Notifications />, { me });
    const row = await screen.findByRole("link", { name: /Your admin application was accepted/ });
    expect(row).toHaveAttribute("href", "/admin");
    expect(within(row).getByText("New")).toBeInTheDocument();
    await vi.waitFor(() => expect(refresh).toHaveBeenCalled());
    expect((call("GET", "/api/me").body as Me).unread_count).toBe(0);
  });
});

describe("bell", () => {
  it("says how many are new", () => {
    show(<Bell />, { me: person({ unread_count: 3 }) });
    expect(screen.getByRole("link", { name: "Notifications, 3 new" })).toHaveAttribute("href", "/notifications");
  });

  it("is not for guests", () => {
    show(<Bell />);
    expect(screen.queryByRole("link")).not.toBeInTheDocument();
  });
});
