import { screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { signIn } from "@/test/api";
import { show } from "@/test/render";
import type { Content, Page } from "@/lib/types";
import { samplePassword } from "@/sample/data";
import { Security } from "./Security";

const push = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ usePathname: () => "/account/settings", useRouter: () => ({ push, refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));
beforeEach(() => push.mockReset());
afterEach(() => vi.unstubAllGlobals());

function open(name = "neda") {
  const api = signIn(name);
  return { ...api, ...show(<Security me={api.me} />, { me: api.me }) };
}
const form = (name: string) => within(screen.getByRole("form", { name }));

describe("password", () => {
  it("needs the current one, and says when it is wrong", async () => {
    const { user, call } = open();
    const password = form("Password");
    await user.click(password.getByRole("button", { name: "Change password" }));
    expect(password.getByText("Write your current password.")).toBeInTheDocument();
    await user.type(password.getByLabelText("Current password"), "not-this-one");
    await user.type(password.getByLabelText("New password"), "a-new-password");
    await user.click(password.getByRole("button", { name: "Change password" }));
    expect(await password.findByText("This is not your current password.")).toBeInTheDocument();
    await user.clear(password.getByLabelText("Current password"));
    await user.type(password.getByLabelText("Current password"), samplePassword);
    await user.click(password.getByRole("button", { name: "Change password" }));
    expect(await screen.findByText("Password changed")).toBeInTheDocument();
    expect(call("GET", "/api/me").status).toBe(200);
    expect(call("POST", "/api/auth/login", { email: "neda@example.test", password: "a-new-password" }).status).toBe(200);
  });
});

describe("email", () => {
  it("refuses an address that is taken, and asks to verify a new one", async () => {
    const { user, call } = open();
    const email = form("Email");
    await user.type(email.getByLabelText("New email"), "mina@example.test");
    await user.type(email.getByLabelText("Current password"), samplePassword);
    await user.click(email.getByRole("button", { name: "Change email" }));
    expect(await email.findByText("Another account uses this address.")).toBeInTheDocument();
    await user.clear(email.getByLabelText("New email"));
    await user.type(email.getByLabelText("New email"), "neda.new@example.test");
    await user.click(email.getByRole("button", { name: "Change email" }));
    expect(await screen.findByText("Email changed. Open the link we sent you.")).toBeInTheDocument();
    expect(call("GET", "/api/me").body).toMatchObject({ email: "neda.new@example.test", is_verified: false });
  });
});

describe("other devices", () => {
  it("asks first, then ends the other logins", async () => {
    const { user, fetch } = open();
    await user.click(screen.getByRole("button", { name: "Log out everywhere else" }));
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Log out everywhere else" }));
    expect(await screen.findByText("Every other device is logged out")).toBeInTheDocument();
    expect(fetch).toHaveBeenCalledWith("/api/me/sessions/end-others", expect.anything());
  });
});

describe("deleting the account", () => {
  it("keeps posts without a writer", async () => {
    const { user, call, me } = open();
    const { items } = call("GET", `/api/users/${me.id}/contents`).body as Page<Content>;
    await user.click(screen.getByRole("button", { name: "Delete my account" }));
    const box = form("Delete account");
    await user.type(box.getByLabelText("Current password"), samplePassword);
    await user.click(box.getByRole("button", { name: "Delete for ever" }));
    await vi.waitFor(() => expect(push).toHaveBeenCalledWith("/"));
    expect(call("GET", "/api/me").status).toBe(401);
    expect(call("GET", `/api/users/${me.id}`).status).toBe(404);
    const left = (call("GET", `/api/cities/${items[0]!.city_slug}/neighborhoods/${items[0]!.neighborhood_slug}/contents?limit=100`).body as Page<Content>).items.find((x) => x.id === items[0]!.id);
    expect(left).toMatchObject({ author: null, body: items[0]!.body });
  });

  it("is not for the owner", () => {
    open("owner");
    expect(screen.queryByRole("button", { name: "Delete my account" })).not.toBeInTheDocument();
  });
});
