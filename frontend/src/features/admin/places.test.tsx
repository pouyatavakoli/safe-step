import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { City, MapArea } from "@/lib/types";
import { signIn } from "@/test/api";
import { adminWith, show } from "@/test/render";
import { AdminShell } from "./AdminShell";
import { Cities } from "./Cities";
import { Neighborhoods } from "./Neighborhoods";

const page = vi.hoisted(() => ({ push: vi.fn(), address: "" }));
vi.mock("next/navigation", () => ({ usePathname: () => "/admin", useRouter: () => ({ push: page.push, refresh: vi.fn() }), useSearchParams: () => new URLSearchParams(page.address) }));
afterEach(() => {
  vi.unstubAllGlobals();
  page.push.mockClear();
  page.address = "";
});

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

  it("locks every matching place in one step, and undoes exactly that", async () => {
    const { me, call } = signIn("admin");
    const open = () => (call("GET", "/api/cities/tehran/map").body as MapArea[]).filter((area) => area.status === "open").length;
    const { user } = show(<Neighborhoods />, { me });
    await screen.findAllByRole("rowheader");
    await user.selectOptions(screen.getByLabelText("Status"), "open");
    await user.click(screen.getByLabelText("Select everything on this page"));
    await user.click(screen.getByRole("button", { name: "Select all 40 that match" }));
    expect(screen.getByText("40 selected")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Lock selected" }));
    await waitFor(() => expect(open()).toBe(0));
    await user.click(await screen.findByRole("button", { name: "Undo" }));
    await waitFor(() => expect(open()).toBe(40));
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

describe("a new city", () => {
  const areas = (call: ReturnType<typeof signIn>["call"]) => (call("GET", "/api/admin/cities/bandar-abbas/neighborhoods").body as MapArea[]).map(({ name, slug, status }) => [name, slug, status]);
  /** Opens the page of a city that was just added. */
  function withCity() {
    const api = signIn("owner");
    api.call("POST", "/api/admin/cities", { name: "Bandar Abbas", slug: "bandar-abbas" });
    page.address = "city=bandar-abbas";
    return { ...api, ...show(<Neighborhoods />, { me: api.me }) };
  }

  it("leads to its neighbourhoods", async () => {
    const { me } = signIn("owner");
    const { user } = show(<Cities />, { me });
    await user.click(await screen.findByRole("button", { name: "Add a city" }));
    const dialog = within(screen.getByRole("dialog"));
    await user.type(dialog.getByLabelText("Name"), "Bandar Abbas");
    await user.click(dialog.getByRole("button", { name: "Add a city" }));
    await waitFor(() => expect(page.push).toHaveBeenCalledWith("/admin/neighborhoods?city=bandar-abbas"));
    const city = await row("Bandar Abbas");
    expect(city.getByText("No neighbourhoods yet")).toBeInTheDocument();
    expect(city.getByRole("button", { name: "Open Bandar Abbas" })).toBeDisabled();
    expect(city.getByRole("link", { name: "Neighbourhoods of Bandar Abbas" })).toHaveAttribute("href", "/admin/neighborhoods?city=bandar-abbas");
  });

  it("gets neighbourhoods and then opens", async () => {
    const { user, call } = withCity();
    expect(await screen.findByText("No neighbourhoods yet")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Add neighbourhoods" }));
    const dialog = within(screen.getByRole("dialog"));
    await user.type(dialog.getByLabelText("Names, one on each line"), "Old Town\n\nCafé Row\nبندر | harbour");
    await user.click(dialog.getByRole("button", { name: "Add 3 neighbourhoods" }));
    await screen.findByText("3 neighbourhoods are added.");
    expect(await screen.findAllByRole("rowheader")).toHaveLength(3);
    expect(screen.getByText(/This city is locked/)).toBeInTheDocument();
    expect(areas(call)).toEqual([["Old Town", "old-town", "locked"], ["Café Row", "cafe-row", "locked"], ["بندر", "harbour", "locked"]]);
    expect(call("PATCH", `/api/admin/cities/${(call("GET", "/api/cities").body as City[]).find((city) => city.slug === "bandar-abbas")!.id}`, { status: "open" }).status).toBe(204);
    expect(call("GET", "/api/cities/bandar-abbas/map").status).toBe(200);
  });

  it("names the lines that are wrong and sends nothing", async () => {
    const { user, call } = withCity();
    await user.click(await screen.findByRole("button", { name: "Add neighbourhoods" }));
    const dialog = within(screen.getByRole("dialog"));
    const send = () => user.click(dialog.getByRole("button", { name: /^Add/ }));
    await send();
    expect(dialog.getByText("Write at least one name.")).toBeInTheDocument();
    await user.type(dialog.getByLabelText("Names, one on each line"), `Old Town\nبندر\nOld town\nPort | The Port\n${"x".repeat(101)}`);
    await send();
    const problems = dialog.getAllByRole("listitem").map((item) => item.textContent);
    expect(problems).toHaveLength(4);
    expect(problems[0]).toMatch(/^Line 2 \(بندر\): add an address name/);
    expect(problems[1]).toMatch(/^Line 3 \(Old town\): .* twice/);
    expect(problems[2]).toMatch(/^Line 4 \(Port\): add an address name/);
    expect(problems[3]).toMatch(/^Line 5 .* 1 to 100 characters/);
    expect(areas(call)).toEqual([]);
  });

  it("renames and deletes a neighbourhood, but not one that is used", async () => {
    const { user, call } = withCity();
    await screen.findByText("No neighbourhoods yet");
    call("POST", "/api/admin/cities/bandar-abbas/neighborhoods", { neighborhoods: [{ name: "Harbour", slug: "harbour" }, { name: "Beach", slug: "beach" }], status: "open" });
    call("PATCH", `/api/admin/cities/${(call("GET", "/api/cities").body as City[]).find((city) => city.slug === "bandar-abbas")!.id}`, { status: "open" });
    call("PUT", "/api/cities/bandar-abbas/neighborhoods/beach/rating", { overall: 4, day_safety: 4, night_safety: 4, theft_risk: 2, solo_comfort: 4, familiarity: 3 });
    // Any change reads the list again.
    await user.click(screen.getByRole("button", { name: "Add neighbourhoods" }));
    await user.type(screen.getByLabelText("Names, one on each line"), "Port");
    await user.click(screen.getByRole("button", { name: "Add 1 neighbourhood" }));

    await user.click(await screen.findByRole("button", { name: "Rename Harbour" }));
    const field = within(screen.getByRole("dialog")).getByLabelText("Name");
    await user.clear(field);
    await user.type(field, "Port");
    await user.click(screen.getByRole("button", { name: "Save" }));
    expect(await screen.findByText("This city already has a neighbourhood with this name.")).toBeInTheDocument();
    await user.type(field, " Side");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await row("Port Side");

    await user.click(screen.getByRole("button", { name: "Delete Port Side" }));
    await user.click(within(screen.getByRole("dialog", { name: "Delete Port Side?" })).getByRole("button", { name: "Delete" }));
    await waitFor(() => expect(areas(call).map(([, slug]) => slug)).toEqual(["beach", "port"]));
    await user.click(await screen.findByRole("button", { name: "Delete Beach" }));
    await user.click(within(screen.getByRole("dialog", { name: "Delete Beach?" })).getByRole("button", { name: "Delete" }));
    expect(await screen.findByText(/Lock it instead/)).toBeInTheDocument();
    expect(areas(call)).toHaveLength(2);
  });

  it("is renamed and deleted", async () => {
    const { me, call } = signIn("owner");
    call("POST", "/api/admin/cities", { name: "Bandar Abbas", slug: "bandar-abbas" });
    const { user } = show(<Cities />, { me });
    await user.click(await screen.findByRole("button", { name: "Rename Bandar Abbas" }));
    const field = within(screen.getByRole("dialog")).getByLabelText("Name");
    await user.clear(field);
    await user.type(field, "Abbas Port");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await user.click(await screen.findByRole("button", { name: "Delete Abbas Port" }));
    await user.click(within(screen.getByRole("dialog", { name: "Delete Abbas Port?" })).getByRole("button", { name: "Delete" }));
    await waitFor(() => expect((call("GET", "/api/cities").body as City[]).map((city) => city.slug)).not.toContain("bandar-abbas"));
    // A city with neighbourhoods is never deleted, and names that the site has itself do not change.
    expect(screen.queryByRole("button", { name: "Delete Tehran" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Rename Tehran" })).not.toBeInTheDocument();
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
