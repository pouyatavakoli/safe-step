import { screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Content, Me, Notification, Page } from "@/lib/types";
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
