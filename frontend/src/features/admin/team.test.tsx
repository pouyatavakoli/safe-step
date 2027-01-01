import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Dashboard } from "@/features/account/Dashboard";
import { isAdmin } from "@/lib/access";
import type { Activity, Application, Aspect, Me, Permission, PermissionKey, Setting } from "@/lib/types";
import { connectSampleApi, signIn } from "@/test/api";
import { show } from "@/test/render";
import { AdminShell } from "./AdminShell";
import { AspectsAdmin } from "./AspectsAdmin";
import { Overview } from "./Overview";
import { ScoreSettings } from "./ScoreSettings";
import { Team } from "./Team";

vi.mock("next/navigation", () => ({ usePathname: () => "/admin", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));
afterEach(() => vi.unstubAllGlobals());

const card = async (name: string) => within((await screen.findByRole("heading", { name })).closest("li")!);

type Call = ReturnType<typeof signIn>["call"];
const grantsOfArash = (call: Call) => (call("GET", "/api/admin/team").body as { id: number; permissions: Permission[] }[]).find(({ id }) => id === 2)!.permissions;

describe("applications", () => {
  it("makes an accepted person an admin with no permissions", async () => {
    const { me } = signIn("owner");
    const { user } = show(<Team />, { me });
    await user.click(await screen.findByRole("button", { name: "Accept Mina" }));
    expect((await card("Mina")).getByText("No permissions yet.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Reject Omid" }));
    await user.click(within(screen.getByRole("dialog", { name: "Reject Omid?" })).getByRole("button", { name: "Reject" }));
    expect(await screen.findByText("Nobody is waiting for an answer.")).toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "Omid" })).not.toBeInTheDocument();
  });

  it("are only for the owner", async () => {
    const { me, call } = signIn("owner");
    call("POST", "/api/admin/team/2/grants", { key: "admins.manage", city_id: null });
    call("POST", "/api/auth/login", { email: "admin@example.test", password: "walk-safely-1" });
    const admin = call("GET", "/api/me").body as Me;
    expect(me.role).toBe("owner");
    show(<Team />, { me: admin });
    await screen.findByText("You cannot change your own permissions.");
    expect(screen.queryByRole("heading", { name: "Applications" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^(Give|Take back)/ })).not.toBeInTheDocument();
    expect(call("GET", "/api/admin/applications").status).toBe(403);
  });
});

describe("permissions", () => {
  it("are given and taken back, and change what the admin sees", async () => {
    const { me, call } = signIn("owner");
    const { user } = show(<Team />, { me });
    await user.click(await screen.findByRole("button", { name: "Give a permission to Arash" }));
    const dialog = within(screen.getByRole("dialog"));
    await user.selectOptions(dialog.getByLabelText("Permission"), "cities.manage");
    expect(dialog.queryByLabelText("Where")).not.toBeInTheDocument();
    await user.click(dialog.getByRole("button", { name: "Give a permission" }));
    const arash = await card("Arash");
    await arash.findByText("Add, open and lock cities");
    await user.click(arash.getByRole("button", { name: "Take back “Review reports” from Arash" }));
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Take back" }));
    await waitFor(() => expect(arash.queryByText("Review reports")).not.toBeInTheDocument());

    call("POST", "/api/auth/login", { email: "admin@example.test", password: "walk-safely-1" });
    show(<AdminShell>{null}</AdminShell>, { me: call("GET", "/api/me").body as Me });
    expect(screen.getByRole("link", { name: "Cities" })).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Reports" })).not.toBeInTheDocument();
  });

  it("can cover one city, but only once", async () => {
    const { me } = signIn("owner");
    const { user } = show(<Team />, { me });
    await user.click(await screen.findByRole("button", { name: "Give a permission to Arash" }));
    await user.selectOptions(await screen.findByLabelText("Where"), "Tehran");
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Give a permission" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("already has this permission");
    await user.selectOptions(screen.getByLabelText("Where"), "Shiraz");
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Give a permission" }));
    expect(await (await card("Arash")).findByText("Shiraz")).toBeInTheDocument();
  });

  it("of the owner never change", async () => {
    const { me } = signIn("owner");
    show(<Team />, { me });
    expect((await card("Parisa")).queryByRole("button")).not.toBeInTheDocument();
  });
});

describe("removing an admin", () => {
  const logIn = (call: Call, name: string) => {
    call("POST", "/api/auth/login", { email: `${name}@example.test`, password: "walk-safely-1" });
    return call("GET", "/api/me").body as Me;
  };
  /** Mina is an admin with these permissions, and she is at the screen. */
  const asMina = (...grants: { key: PermissionKey; city_id: number | null }[]) => {
    const { call } = signIn("owner");
    const [application] = call("GET", "/api/admin/applications").body as Application[];
    expect(application!.user.display_name).toBe("Mina");
    call("POST", `/api/admin/applications/${application!.id}/decide`, { approve: true });
    for (const grant of grants) expect(call("POST", "/api/admin/team/4/grants", grant).status).toBe(201);
    return { call, me: logIn(call, "mina") };
  };
  const everywhere = (...keys: PermissionKey[]) => keys.map((key) => ({ key, city_id: null }));
  const allOfArash = everywhere("admins.manage", "neighborhoods.manage", "content.moderate", "reports.review", "stats.view", "users.view", "users.ban");
  const note = "Only somebody with all of these permissions can remove this admin.";

  it("removes an admin after asking", async () => {
    const { me, call } = signIn("owner");
    const { user } = show(<Team />, { me });
    await user.click(await screen.findByRole("button", { name: "Remove Arash as admin" }));
    const dialog = within(screen.getByRole("dialog", { name: "Remove Arash as admin?" }));
    expect(dialog.getByText(/^They lose every permission at once/)).toBeInTheDocument();
    await user.click(dialog.getByRole("button", { name: "Remove as admin" }));
    expect(await screen.findByText("Arash is no longer an admin.")).toBeInTheDocument();
    await waitFor(() => expect(screen.queryByRole("heading", { name: "Arash" })).not.toBeInTheDocument());
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect((call("GET", "/api/admin/activity").body as Activity[])[0]).toMatchObject({ actor: "Parisa", action: "removed_admin", target: "Arash" });

    const arash = logIn(call, "admin");
    expect(arash).toMatchObject({ role: "user", permissions: [] });
    // The layout of /admin lets only admins in, and so does the API behind it.
    expect(isAdmin(arash)).toBe(false);
    expect(call("GET", "/api/admin/stats").status).toBe(403);
  });

  it("says it in the latest actions", async () => {
    const { me, call } = signIn("owner");
    expect(call("DELETE", "/api/admin/team/2").status).toBe(204);
    show(<Overview />, { me });
    expect(await screen.findByText("Parisa removed Arash as admin")).toBeInTheDocument();
  });

  it("does not offer to remove the owner or yourself", async () => {
    const { me, call } = asMina(...allOfArash);
    show(<Team />, { me });
    expect((await card("Arash")).getByRole("button", { name: "Remove Arash as admin" })).toBeInTheDocument();
    for (const name of ["Parisa", "Mina"]) {
      expect((await card(name)).queryByRole("button", { name: /^Remove/ })).not.toBeInTheDocument();
      expect((await card(name)).queryByText(note)).not.toBeInTheDocument();
    }
    for (const id of [1, me.id]) expect(call("DELETE", `/api/admin/team/${id}`).status).toBe(403);
  });

  it("needs every permission of the admin", async () => {
    // Stats for Shiraz do not cover stats for Tehran.
    const { me, call } = asMina(...allOfArash.filter(({ key }) => key !== "stats.view"), { key: "stats.view", city_id: 3 });
    show(<Team />, { me });
    const arash = await card("Arash");
    expect(arash.getByText(note)).toBeInTheDocument();
    expect(arash.queryByRole("button", { name: /^Remove/ })).not.toBeInTheDocument();
    expect(call("DELETE", "/api/admin/team/2").status).toBe(403);
  });

  it("covers one city with every city, but not the other way round", () => {
    const { call } = asMina(...allOfArash.filter(({ key }) => key !== "stats.view"), { key: "stats.view", city_id: 1 });
    logIn(call, "owner");
    call("POST", "/api/admin/team/2/grants", { key: "stats.view", city_id: null });
    const wide = grantsOfArash(call).find(({ key, city_id }) => key === "stats.view" && city_id === null)!;
    logIn(call, "mina");
    expect(call("DELETE", "/api/admin/team/2").status).toBe(403);
    logIn(call, "owner");
    call("DELETE", `/api/admin/grants/${wide.id}`);
    logIn(call, "mina");
    expect(call("DELETE", "/api/admin/team/2").status).toBe(204);
  });

  it("also counts the permissions of a banned admin", async () => {
    const { call } = asMina(...everywhere("admins.manage"));
    logIn(call, "owner");
    call("POST", "/api/admin/users/2/ban", { reason: "Test" });
    show(<Team />, { me: logIn(call, "mina") });
    expect((await card("Arash")).getByText(note)).toBeInTheDocument();
    expect(call("DELETE", "/api/admin/team/2").status).toBe(403);
  });

  it("answers people who may not do it, and wrong ids", () => {
    const { call } = signIn("owner");
    expect(call("DELETE", "/api/admin/team/999").status).toBe(404);
    expect(call("DELETE", "/api/admin/team/3").status).toBe(403);
    logIn(call, "admin");
    expect(call("DELETE", "/api/admin/team/2").status).toBe(403);
    call("POST", "/api/auth/logout");
    expect(call("DELETE", "/api/admin/team/2").status).toBe(401);
  });

  it("refuses a second removal", async () => {
    const { me, call } = signIn("owner");
    const { user } = show(<Team />, { me });
    await user.click(await screen.findByRole("button", { name: "Remove Arash as admin" }));
    // Somebody else was faster.
    expect(call("DELETE", "/api/admin/team/2").status).toBe(204);
    expect(call("DELETE", "/api/admin/team/2").status).toBe(403);
    const dialog = within(screen.getByRole("dialog"));
    await user.click(dialog.getByRole("button", { name: "Remove as admin" }));
    expect(await dialog.findByRole("alert")).toHaveTextContent("You are not allowed to do this.");
    await waitFor(() => expect(screen.queryByRole("heading", { name: "Arash" })).not.toBeInTheDocument());
    expect(dialog.getByRole("alert")).toBeInTheDocument();
  });
});

describe("taking back a permission", () => {
  it("asks before it takes back a permission", async () => {
    const { me, call } = signIn("owner");
    const { user } = show(<Team />, { me });
    const cross = "Take back “Review reports” from Arash";
    await user.click(await screen.findByRole("button", { name: cross }));
    const dialog = within(screen.getByRole("dialog", { name: `${cross}?` }));
    expect(await dialog.findByText("Tehran")).toBeInTheDocument();
    await user.click(dialog.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    const reports = () => grantsOfArash(call).find(({ key }) => key === "reports.review");
    expect(reports()).toBeDefined();

    // When it fails, the window stays open with the error.
    await user.click(screen.getByRole("button", { name: cross }));
    call("DELETE", `/api/admin/grants/${reports()!.id}`);
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Take back" }));
    expect(await within(screen.getByRole("dialog")).findByRole("alert")).toHaveTextContent("This no longer exists");
  });

  it("names every city", async () => {
    const { me } = signIn("owner");
    const { user } = show(<Team />, { me });
    await user.click(await screen.findByRole("button", { name: "Take back “Ban users” from Arash" }));
    expect(within(screen.getByRole("dialog")).getByText("Every city")).toBeInTheDocument();
  });
});

describe("aspects", () => {
  const all = (call: Call) => call("GET", "/api/admin/aspects").body as Aspect[];
  const inUse = (name: string) => screen.findByRole("switch", { name: `${name} is in use` });

  it("adds and renames", async () => {
    const { me, call } = signIn("owner");
    const { user } = show(<AspectsAdmin />, { me });
    const save = async (text: string) => {
      await user.clear(screen.getByLabelText("Name"));
      if (text) await user.type(screen.getByLabelText("Name"), text);
      await user.click(screen.getByRole("button", { name: "Save" }));
    };
    await user.click(await screen.findByRole("button", { name: "Add an aspect" }));
    await save("");
    expect(screen.getByLabelText("Name")).toBeInvalid();
    await save("Night safety");
    expect(await screen.findByRole("alert")).toHaveTextContent("already an aspect with this name");
    await save("Clean streets");
    await user.click(await screen.findByRole("button", { name: "Rename Clean streets" }));
    await save("Clean pavements");
    expect(await inUse("Clean pavements")).toBeChecked();
    expect(all(call).at(-1)).toMatchObject({ key: expect.stringMatching(/^aspect_\d+$/), label: "Clean pavements", is_active: true });
  });

  it("switches one off for new reviews, and on again", async () => {
    const { me, call } = signIn("owner");
    const offered = () => (call("GET", "/api/aspects").body as Aspect[]).map(({ key }) => key);
    const { user } = show(<AspectsAdmin />, { me });
    expect(await screen.findByText(/Reviews that already have it keep it/)).toBeInTheDocument();
    await user.click(await inUse("Phone safety"));
    await waitFor(async () => expect(await inUse("Phone safety")).not.toBeChecked());
    expect(offered()).not.toContain("phone");
    await user.click(await inUse("Phone safety"));
    await waitFor(async () => expect(await inUse("Phone safety")).toBeChecked());
    expect(offered()).toContain("phone");
  });

  it("says when switching did not work", async () => {
    const { me, fetch } = signIn("owner");
    const { user } = show(<AspectsAdmin />, { me });
    const toggle = await inUse("Phone safety");
    fetch.mockRejectedValueOnce(new TypeError("down"));
    await user.click(toggle);
    expect(await screen.findByText(/cannot reach/)).toBeInTheDocument();
    expect(await inUse("Phone safety")).toBeChecked();
  });

  it("does not keep the translation of a renamed one", async () => {
    const { me, call } = signIn("owner");
    const night = all(call).find(({ key }) => key === "night")!;
    call("PATCH", `/api/admin/aspects/${night.id}`, { label: "After dark" });
    show(<AspectsAdmin />, { me, locale: "fa" });
    expect(await screen.findByText("After dark")).toBeInTheDocument();
    expect(screen.queryByText("Daytime safety")).not.toBeInTheDocument();
  });

  it("are only for admins with the permission", () => {
    const { call } = signIn("admin");
    const fetch = vi.fn();
    vi.stubGlobal("fetch", fetch);
    show(<AspectsAdmin />, { me: call("GET", "/api/me").body as Me });
    expect(screen.getByText("You do not have permission for this page")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Add an aspect" })).not.toBeInTheDocument();
    expect(fetch).not.toHaveBeenCalled();
    expect(call("GET", "/api/admin/aspects").status).toBe(403);
  });
});

describe("score settings", () => {
  it("refuses values that are not allowed and saves the rest", async () => {
    const { me, call } = signIn("owner");
    const { user } = show(<ScoreSettings />, { me });
    const field = await screen.findByLabelText("Reviews needed before a score counts");
    const type = async (text: string) => {
      await user.clear(field);
      if (text) await user.type(field, text);
    };
    for (const wrong of ["0", "2.5", ""]) {
      await type(wrong);
      expect(field).toBeInvalid();
      await user.click(screen.getByRole("button", { name: "Save" }));
    }
    const stored = () => (call("GET", "/api/admin/settings").body as Setting[]).find(({ key }) => key === "min_ratings")!.value;
    expect(stored()).toBe(3);
    await type("5");
    await user.click(screen.getByRole("button", { name: "Save" }));
    expect(await screen.findByText("The settings are saved.")).toBeInTheDocument();
    expect(stored()).toBe(5);
    expect(screen.getByRole("button", { name: "Save" })).toBeDisabled();
  });

  it.each([
    ["Bans before one has no end", ["0", "1.5"]],
    ["Karma needed to apply as an admin", ["0", "1.5"]],
    ["Days until a review counts half", ["0", "1.5"]],
    ["Length of a first ban, in days", ["0", "1.5"]],
    ["Highest trust", ["0.24"]],
  ])("follows the limits of the server for %s", async (label, refused) => {
    const { me } = signIn("owner");
    const { user } = show(<ScoreSettings />, { me });
    const field = await screen.findByLabelText(label);
    for (const wrong of refused) {
      await user.clear(field);
      await user.type(field, wrong);
      expect(field).toBeInvalid();
    }
    await user.clear(field);
    await user.type(field, "1");
    expect(field).toBeValid();
  });

  it("changes the karma that users need to apply", async () => {
    const { call } = connectSampleApi("owner");
    call("PUT", "/api/admin/settings/min_karma_to_apply", { value: 60 });
    call("POST", "/api/auth/login", { email: "neda@example.test", password: "walk-safely-1" });
    const me = call("GET", "/api/me").body as Me;
    show(<Dashboard me={me} />, { me });
    expect(await screen.findByRole("button", { name: "Send application" })).toBeInTheDocument();
  });
});
