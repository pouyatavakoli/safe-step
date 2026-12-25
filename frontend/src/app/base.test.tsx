import { screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { CityList } from "@/features/cities/CityList";
import { connectSampleApi } from "@/test/api";
import { show } from "@/test/render";
import AboutPage from "./(site)/(info)/about/page";
import HelpPage from "./(site)/(info)/help/page";
import ErrorPage from "./error";
import NotFound from "./not-found";

vi.mock("next/headers", () => ({
  cookies: async () => ({ get: () => undefined }),
  headers: async () => new Headers({ "accept-language": "en" }),
}));
vi.mock("next/navigation", () => ({ usePathname: () => "/", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));
vi.mock("@/features/map/BoardPicture", () => ({ BoardPicture: () => null }));
afterEach(() => vi.unstubAllGlobals());

describe("help", () => {
  it("lets a phone call the emergency numbers", async () => {
    show(await HelpPage());
    expect(screen.getByRole("link", { name: "Ambulance 115" })).toHaveAttribute("href", "tel:115");
  });
});

describe("cities", () => {
  it("links to the open cities only", async () => {
    connectSampleApi();
    show(<CityList />);
    expect(await screen.findByRole("link", { name: /Tehran.*40 neighbourhoods open/ })).toHaveAttribute("href", "/tehran");
    expect(screen.getByRole("heading", { name: "Isfahan" }).closest("li")).toHaveTextContent("Not open yet");
    expect(screen.getAllByRole("link").map((link) => link.getAttribute("href"))).toEqual(["/tehran", "/hamedan", "/shiraz"]);
  });

  it("uses Persian names", async () => {
    connectSampleApi();
    show(<CityList />, { locale: "fa" });
    expect(await screen.findByRole("heading", { name: "اصفهان" })).toBeInTheDocument();
  });
});

describe("base pages", () => {
  it("explains scores and rules", async () => {
    show(await AboutPage());
    expect(screen.getByRole("heading", { name: "How scores work" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Community rules" })).toBeInTheDocument();
  });

  it("credits the team, with links to the code and its people", async () => {
    show(await AboutPage());
    expect(screen.getByRole("img", { name: "love" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "the SafeStep team" })).toHaveAttribute("href", expect.stringMatching(/\/graphs\/contributors$/));
    expect(screen.getByRole("link", { name: "See the code" })).toHaveAttribute("href", expect.stringMatching(/^https:\/\/github\.com\//));
  });

  it("leads back from a missing page", async () => {
    show(await NotFound());
    expect(screen.getByRole("link", { name: "Go to the map" })).toHaveAttribute("href", "/");
  });

  it("offers another try after an error", async () => {
    const reset = vi.fn();
    const { user } = show(<ErrorPage reset={reset} />);
    await user.click(screen.getByRole("button", { name: "Try again" }));
    expect(reset).toHaveBeenCalledOnce();
  });
});
