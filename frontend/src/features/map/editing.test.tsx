import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { loadCity } from "@/features/cities/cities";
import type { MapArea } from "@/lib/types";
import { connectSampleApi, signIn } from "@/test/api";
import { show } from "@/test/render";
import { MapView } from "./MapView";

const address = vi.hoisted(() => ({ query: "" }));
vi.mock("next/navigation", () => ({ usePathname: () => "/tehran", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams(address.query) }));
afterEach(() => {
  vi.unstubAllGlobals();
  address.query = "";
});

const toggle = "Open and lock neighbourhoods";
const statusOf = (api: Pick<ReturnType<typeof signIn>, "call">, slug: string) => (api.call("GET", "/api/cities/tehran/map").body as MapArea[]).find((area) => area.slug === slug)!.status;

describe("opening neighbourhoods on the map", () => {
  it("opens a locked tile in two presses, and undoes it", async () => {
    const api = signIn("admin");
    const { user } = show(<MapView city="tehran" />, { me: api.me });
    await user.click(await screen.findByRole("button", { name: toggle }));
    const card = within(await screen.findByRole("region", { name: toggle }));
    expect(card.getByText("Choose a neighbourhood to open or lock it.")).toBeInTheDocument();

    // By its slug, because a search by role reads all 350 tiles.
    const punak = document.querySelector('[data-slug="punak"]')!;
    expect(punak).toHaveAccessibleName("Punak, locked");
    await user.click(punak);
    expect(card.getByText("Punak")).toBeInTheDocument();
    await user.click(card.getByRole("button", { name: "Open Punak" }));
    expect(await card.findByRole("button", { name: "Lock Punak" })).toBeInTheDocument();
    expect(statusOf(api, "punak")).toBe("open");

    await user.click(screen.getByRole("button", { name: "Undo" }));
    await waitFor(() => expect(statusOf(api, "punak")).toBe("locked"));
    expect(await card.findByRole("button", { name: "Open Punak" })).toBeInTheDocument();

    await user.click(card.getByRole("button", { name: "Done" }));
    expect(screen.queryByRole("region", { name: toggle })).not.toBeInTheDocument();
    expect(document.querySelector('[data-slug="punak"]')).not.toHaveAttribute("role");
  });

  it("has the same button in the panel", async () => {
    const api = signIn("admin");
    address.query = "place=tajrish";
    const { user } = show(<MapView city="tehran" />, { me: api.me });
    await user.click(await screen.findByRole("button", { name: "Lock Tajrish" }));
    expect(await screen.findByRole("button", { name: "Open Tajrish" })).toBeInTheDocument();
    expect(statusOf(api, "tajrish")).toBe("locked");
  });

  it("is not there for visitors, or in a city that somebody else looks after", async () => {
    const { me } = signIn("admin");
    await loadCity("shiraz");
    const other = show(<MapView city="shiraz" />, { me });
    expect(await screen.findByRole("button", { name: "Zoom in" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: toggle })).not.toBeInTheDocument();
    other.unmount();

    const api = connectSampleApi("neda");
    address.query = "place=tajrish";
    show(<MapView city="tehran" />);
    expect(await screen.findByRole("button", { name: "Zoom in" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: toggle })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Lock Tajrish" })).not.toBeInTheDocument();
    expect(api.call("PATCH", "/api/admin/cities/tehran/neighborhoods", { ids: [1], status: "open" }).status).toBe(403);
  });
});
