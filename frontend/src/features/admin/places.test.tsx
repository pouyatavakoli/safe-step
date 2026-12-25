import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { City, MapArea } from "@/lib/types";
import { signIn } from "@/test/api";
import { adminWith, show } from "@/test/render";
import { AdminShell } from "./AdminShell";
import { Cities } from "./Cities";
import { Neighborhoods } from "./Neighborhoods";

vi.mock("next/navigation", () => ({ usePathname: () => "/admin", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));
afterEach(() => vi.unstubAllGlobals());

const row = async (name: string) => within((await screen.findByRole("rowheader", { name })).closest("tr")!);

describe("neighbourhoods", () => {
  it("shows 15 at a time and filters", async () => {
    const { me } = signIn("admin");
    const { user } = show(<Neighborhoods />, { me });
    expect(await screen.findAllByRole("rowheader")).toHaveLength(15);
    await user.click(screen.getByRole("button", { name: "Next" }));
    expect(screen.getByText(/^2 of/)).toBeInTheDocument();

    // A new filter starts again from the first page.
    await user.selectOptions(screen.getByLabelText("Status"), "open");
    expect(screen.getByText("40 neighbourhoods")).toBeInTheDocument();
    expect(screen.getByText("1 of 3")).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText("District"), "1");
    for (const header of screen.getAllByRole("rowheader")) expect(header.closest("tr")).toHaveTextContent(/^\D+1Open/);
    await user.selectOptions(screen.getByLabelText("District"), "");
    await user.type(screen.getByLabelText("Search by name"), "bazaar");
    expect(screen.getAllByRole("rowheader")).toHaveLength(1);
    await user.type(screen.getByLabelText("Search by name"), "zzz");
    expect(screen.getByText("No neighbourhood matches these filters.")).toBeInTheDocument();
  });

  it("opens many, and undo leaves the ones that were open before", async () => {
    const { me, call } = signIn("admin");
    const onMap = () => (call("GET", "/api/cities/tehran/map").body as MapArea[]).filter((area) => area.status === "open").length;
    const { user } = show(<Neighborhoods />, { me });
    await user.click(await screen.findByLabelText("Select everything on this page"));
    expect(screen.getByText("15 selected")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Open selected" }));
    await waitFor(() => expect(onMap()).toBeGreaterThan(40));
    await user.click(await screen.findByRole("button", { name: "Undo" }));
    await waitFor(() => expect(onMap()).toBe(40));
  });

  it("locks one place, which closes it on the public map", async () => {
    const { me, call } = signIn("admin");
    const { user } = show(<Neighborhoods />, { me });
    await user.type(await screen.findByLabelText("Search by name"), "tajrish");
    await user.click(screen.getByRole("button", { name: "Lock Tajrish" }));
    expect(await (await row("Tajrish")).findByText("Locked")).toBeInTheDocument();
    expect(call("GET", "/api/cities/tehran/neighborhoods/tajrish").status).toBe(404);
  });

  it("opens and locks from the map", async () => {
    const { me, call } = signIn("admin");
    const { user, container } = show(<Neighborhoods />, { me });
    await screen.findAllByRole("rowheader");
    await user.click(screen.getByRole("button", { name: "Map" }));
    const tile = await waitFor(() => {
      const found = container.querySelector('[data-slug="bazaar"]');
      expect(found).not.toBeNull();
      return found!;
    });
    await user.click(tile);
    await screen.findByText("Bazaar is now locked.");
    expect(call("GET", "/api/cities/tehran/neighborhoods/bazaar").status).toBe(404);
  });
});

describe("cities", () => {
  it("asks before locking a city", async () => {
    const { me, call } = signIn("owner");
    const { user } = show(<Cities />, { me });
    await user.click(await screen.findByRole("button", { name: "Lock Tehran" }));
    expect(call("GET", "/api/cities/tehran/map").status).toBe(200);
    await user.click(within(screen.getByRole("dialog", { name: "Lock Tehran?" })).getByRole("button", { name: "Lock" }));
    await (await row("Tehran")).findByText("Locked");
    expect(call("GET", "/api/cities/tehran/map").status).toBe(404);
    await user.click(screen.getByRole("button", { name: "Open Tehran" }));
    await (await row("Tehran")).findByText("Open", { selector: "span" });
  });

  it("adds a locked city and refuses the same one again", async () => {
    const { me, call } = signIn("owner");
    const { user } = show(<Cities />, { me });
    const add = async (name: string) => {
      await user.click(screen.getAllByRole("button", { name: "Add a city" })[0]!);
      const dialog = within(screen.getByRole("dialog"));
      await user.type(dialog.getByLabelText("Name"), name);
      await user.click(dialog.getByRole("button", { name: "Add a city" }));
    };
    await add("Bandar Abbas");
    await (await row("Bandar Abbas")).findByText("Locked");
    expect(call("GET", "/api/cities").body as City[]).toContainEqual(expect.objectContaining({ slug: "bandar-abbas", status: "locked" }));
    await add("Bandar Abbas");
    expect(await screen.findByRole("alert")).toHaveTextContent("already a city");
  });

  it("asks for an address name when the name gives none", async () => {
    const { me } = signIn("owner");
    const { user } = show(<Cities />, { me });
    await user.click(screen.getByRole("button", { name: "Add a city" }));
    const dialog = within(screen.getByRole("dialog"));
    await user.type(dialog.getByLabelText("Name"), "مشهد");
    await user.click(dialog.getByRole("button", { name: "Add a city" }));
    expect(dialog.getByLabelText("Address name")).toBeInvalid();
  });
});

describe("permissions", () => {
  it("hides pages and links without the permission", () => {
    const me = adminWith("neighborhoods.manage");
    vi.stubGlobal("fetch", vi.fn(async () => Response.json([])));
    show(
      <AdminShell>
        <Cities />
      </AdminShell>,
      { me },
    );
    expect(screen.getByRole("link", { name: "Neighbourhoods" })).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Cities" })).not.toBeInTheDocument();
    expect(screen.getByText("You do not have permission for this page")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Add a city" })).not.toBeInTheDocument();
  });
});
