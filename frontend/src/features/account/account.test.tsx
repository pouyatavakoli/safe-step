import type { City, Me } from "@/lib/types";
import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { connectSampleApi, signIn } from "@/test/api";
import { person, show } from "@/test/render";
import { Dashboard } from "./Dashboard";
import { Profile } from "./Profile";
import { SettingsForm } from "./SettingsForm";

const refresh = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ usePathname: () => "/account", useRouter: () => ({ push: vi.fn(), refresh }), useSearchParams: () => new URLSearchParams() }));
beforeEach(() => refresh.mockReset());
afterEach(() => vi.unstubAllGlobals());

describe("dashboard", () => {
  it("shows activity and the way to 100 karma", async () => {
    const { me } = signIn("neda");
    const { user } = show(<Dashboard me={me} />, { me });
    expect((await screen.findAllByRole("article")).length).toBeGreaterThan(0);
    expect(screen.getByRole("progressbar", { name: "Karma" })).toHaveAttribute("aria-valuenow", "64");
    expect(screen.queryByRole("button", { name: "Send application" })).not.toBeInTheDocument();
    await user.click(screen.getByRole("tab", { name: "Ratings" }));
    expect(screen.getByText("You have not rated a neighbourhood yet.")).toBeInTheDocument();
  });

  it("offers no change for a locked neighbourhood", async () => {
    const { me, call } = signIn("owner");
    for (const slug of ["bazaar", "tajrish"])
      call("PUT", `/api/cities/tehran/neighborhoods/${slug}/rating`, { overall: 4, day_safety: 4, night_safety: 3, theft_risk: 2, solo_comfort: 4, familiarity: 3 });
    const bazaar = (call("GET", "/api/admin/cities/tehran/neighborhoods").body as { id: number; slug: string }[]).find((area) => area.slug === "bazaar")!;
    call("PATCH", "/api/admin/cities/tehran/neighborhoods", { ids: [bazaar.id], status: "locked" });
    show(<Dashboard me={me} first="ratings" />, { me });
    const row = within((await screen.findByText(/^Bazaar/)).closest("li")!);
    expect(row.getByText("Not open now")).toBeInTheDocument();
    expect(row.getByText("4")).toBeInTheDocument();
    expect(row.queryByRole("link")).not.toBeInTheDocument();
    expect(within(screen.getByText(/^Tajrish/).closest("li")!).getByRole("link", { name: "Change" })).toBeInTheDocument();
    expect(call("DELETE", "/api/cities/tehran/neighborhoods/bazaar/rating").status).toBe(404);

    // A locked city closes all of its neighbourhoods.
    const tehran = (call("GET", "/api/cities").body as City[]).find((city) => city.slug === "tehran")!;
    call("PATCH", `/api/admin/cities/${tehran.id}`, { status: "locked" });
    expect((call("GET", "/api/me/ratings").body as { open: boolean }[]).map((rated) => rated.open)).toEqual([false, false]);
  });

  it("lets somebody with enough karma apply", async () => {
    const { me } = signIn("mina");
    // Her sample application is still waiting, so the API would refuse another one.
    const fetch = vi.fn(async (_path: string, init?: RequestInit) => Response.json(init?.method === "POST" ? {} : { items: [], total: 0 }));
    vi.stubGlobal("fetch", fetch);
    const { user } = show(<Dashboard me={{ ...me, application: null }} />, { me });
    await user.click(screen.getByRole("button", { name: "Send application" }));
    const field = screen.getByLabelText("Why would you like to help?");
    expect(field).toBeInvalid();
    await user.type(field, "I walk here every evening.");
    await user.click(screen.getByRole("button", { name: "Send application" }));
    expect(await screen.findByText(/Your application is sent/)).toBeInTheDocument();
    expect(fetch).toHaveBeenCalledWith("/api/me/application", expect.objectContaining({ body: '{"message":"I walk here every evening."}' }));
  });

  it("says when an application is waiting", () => {
    const { me } = signIn("mina");
    show(<Dashboard me={me} />, { me });
    expect(screen.getByText("The owner is reading your application.")).toBeInTheDocument();
  });

  it("tells a banned user until when", () => {
    const { me } = signIn("kian");
    show(<Dashboard me={me} />, { me });
    expect(screen.getByRole("alert")).toHaveTextContent(/banned until \d\d\/\d\d\/\d{4}/);
    expect(screen.queryByText("Become an admin")).not.toBeInTheDocument();
  });

  it("tells a banned person the reason", () => {
    const { me } = signIn("kian");
    const dated = show(<Dashboard me={me} />, { me });
    expect(screen.getByRole("alert")).toHaveTextContent(/banned until \d\d\/\d\d\/\d{4}.*Reason: Unkind replies/);
    expect(screen.getByText("Unkind replies")).toHaveAttribute("dir", "auto");
    expect(within(screen.getByRole("alert")).getByRole("link", { name: "Community rules" })).toHaveAttribute("href", "/rules");
    dated.unmount();

    const forever = { ...me, ban: { ...me.ban!, ends_at: null } };
    show(<Dashboard me={forever} />, { me: forever });
    expect(screen.getByRole("alert")).toHaveTextContent(/Your account is banned\. .*Reason: Unkind replies/);
  });
});

describe("public profile", () => {
  it("hides the email and trust", async () => {
    connectSampleApi();
    show(<Profile id="4" />);
    expect(await screen.findByRole("heading", { name: "Mina" })).toBeInTheDocument();
    await screen.findAllByRole("article");
    expect(document.body).not.toHaveTextContent("mina@example.test");
    expect(document.body).not.toHaveTextContent("Trust");
  });

  it("does not show a ban on the public profile", async () => {
    const { call } = connectSampleApi();
    show(<Profile id="5" />);
    expect(await screen.findByRole("heading", { name: "Kian" })).toBeInTheDocument();
    await waitFor(() => expect(screen.queryByText("Loading…")).not.toBeInTheDocument());
    expect(document.body).not.toHaveTextContent(/banned|Unkind replies/i);
    expect(JSON.stringify(call("GET", "/api/users/5").body)).not.toMatch(/ban|Unkind/i);
  });

  it("explains an unknown address", async () => {
    connectSampleApi();
    show(<Profile id="999" />);
    expect(await screen.findByText("There is no one here with this address.")).toBeInTheDocument();
  });
});

describe("settings", () => {
  it("saves changes that everyone can see", async () => {
    const { me, call } = signIn("neda");
    const { user } = show(<SettingsForm me={me} />, { me });
    await user.clear(screen.getByLabelText("Display name"));
    expect(screen.getByLabelText("Display name")).toBeInvalid();
    await user.type(screen.getByLabelText("Display name"), "Neda K");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(refresh).toHaveBeenCalled());
    expect(call("GET", "/api/users/3").body).toMatchObject({ display_name: "Neda K" });
  });

  it("saves how somebody knows a city with one press, and takes it back with another", async () => {
    const { me, call } = signIn("neda");
    const { user } = show(<SettingsForm me={me} />, { me });
    const hamedan = within(await screen.findByRole("group", { name: "Hamedan" }));
    const id = (call("GET", "/api/cities").body as City[]).find((city) => city.slug === "hamedan")!.id;
    const saved = () => (call("GET", "/api/me").body as Me).cities;
    await user.click(hamedan.getByRole("button", { name: "I live here" }));
    expect(await screen.findByText("Hamedan: I live here. Saved.")).toBeInTheDocument();
    expect(saved()).toContainEqual({ city_id: id, relationship: "resident" });
    expect(document.cookie).toContain("city=hamedan");
    await user.click(hamedan.getByRole("button", { name: "I live here" }));
    expect(await screen.findByText("Your answer about Hamedan is gone.")).toBeInTheDocument();
    expect(saved()).not.toContainEqual(expect.objectContaining({ city_id: id }));
  });

  it("goes back to the old answer when saving fails", async () => {
    const { me, fetch } = signIn("neda");
    const { user } = show(<SettingsForm me={me} />, { me });
    const button = within(await screen.findByRole("group", { name: "Shiraz" })).getByRole("button", { name: "I visit often" });
    fetch.mockRejectedValueOnce(new TypeError("down"));
    await user.click(button);
    expect(await screen.findByText(/cannot reach/)).toBeInTheDocument();
    expect(button).toHaveAttribute("aria-pressed", "false");
  });

  it("refuses a bio that is too long", async () => {
    const { me, fetch } = signIn("neda");
    const { user } = show(<SettingsForm me={{ ...me, bio: "a".repeat(501) }} />, { me: person() });
    await user.click(screen.getByRole("button", { name: "Save" }));
    expect(screen.getByLabelText("About you")).toBeInvalid();
    expect(fetch).not.toHaveBeenCalledWith("/api/me", expect.anything());
  });
});
