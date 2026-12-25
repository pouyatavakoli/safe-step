import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Dashboard } from "@/features/account/Dashboard";
import type { Me, SafetyDimension, Setting } from "@/lib/types";
import { connectSampleApi, signIn } from "@/test/api";
import { show } from "@/test/render";
import { AdminShell } from "./AdminShell";
import { SafetyChoices } from "./SafetyChoices";
import { ScoreSettings } from "./ScoreSettings";
import { Team } from "./Team";

vi.mock("next/navigation", () => ({ usePathname: () => "/admin", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));
afterEach(() => vi.unstubAllGlobals());

const card = async (name: string) => within((await screen.findByRole("heading", { name })).closest("li")!);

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

describe("safety choices", () => {
  it("adds, renames and switches off", async () => {
    const { me, call } = signIn("owner");
    const lighting = () => (call("GET", "/api/safety/dimensions").body as SafetyDimension[])[0]!;
    const { user } = show(<SafetyChoices />, { me });
    const save = async (text: string) => {
      await user.clear(screen.getByLabelText("Name"));
      await user.type(screen.getByLabelText("Name"), text);
      await user.click(screen.getByRole("button", { name: "Save" }));
    };
    await user.click(await screen.findByRole("button", { name: "Add a choice to Lighting" }));
    await save("Dark");
    expect(await screen.findByRole("alert")).toHaveTextContent("already has that choice");
    await save("Flickering");
    await user.click(await screen.findByRole("button", { name: "Rename Flickering" }));
    await save("Broken lamps");
    await user.click(await screen.findByRole("switch", { name: "Broken lamps is in use" }));
    await waitFor(() => expect(lighting().options.at(-1)).toMatchObject({ label: "Broken lamps", is_active: false }));
  });

  it("keeps at least one choice in use", async () => {
    const { me } = signIn("owner");
    const { user } = show(<SafetyChoices />, { me });
    const toggle = (name: string) => screen.findByRole("switch", { name: `${name} is in use` });
    await user.click(await toggle("Well lit"));
    await waitFor(async () => expect(await toggle("Well lit")).not.toBeChecked());
    await user.click(await toggle("Poorly lit"));
    await waitFor(async () => expect(await toggle("Dark")).toBeDisabled());
  });

  it("does not keep the translation of a renamed choice", async () => {
    const { me, call } = signIn("owner");
    call("PATCH", "/api/admin/safety/options/3", { label: "No light at all" });
    show(<SafetyChoices />, { me, locale: "fa" });
    expect(await screen.findByText("No light at all")).toBeInTheDocument();
    expect(screen.getByText("روشن")).toBeInTheDocument();
  });
});

describe("score settings", () => {
  it("refuses values that are not allowed and saves the rest", async () => {
    const { me, call } = signIn("owner");
    const { user } = show(<ScoreSettings />, { me });
    const field = await screen.findByLabelText("Ratings needed for a score");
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

  it("changes the karma that users need to apply", async () => {
    const { call } = connectSampleApi("owner");
    call("PUT", "/api/admin/settings/min_karma_to_apply", { value: 60 });
    call("POST", "/api/auth/login", { email: "neda@example.test", password: "walk-safely-1" });
    const me = call("GET", "/api/me").body as Me;
    show(<Dashboard me={me} />, { me });
    expect(await screen.findByRole("button", { name: "Send application" })).toBeInTheDocument();
  });
});
