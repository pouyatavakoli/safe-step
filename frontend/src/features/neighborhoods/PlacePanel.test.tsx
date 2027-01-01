import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import tehran from "@/features/cities/maps/tehran";
import type { Content, NeighborhoodDetail } from "@/lib/types";
import { connectSampleApi, signIn } from "@/test/api";
import { person, show } from "@/test/render";
import { PlacePanel } from "./PlacePanel";

const push = vi.hoisted(() => vi.fn());
const address = vi.hoisted(() => ({ query: "" }));
vi.mock("next/navigation", () => ({ usePathname: () => "/", useRouter: () => ({ push, refresh: vi.fn() }), useSearchParams: () => new URLSearchParams(address.query) }));

beforeEach(() => push.mockReset());
afterEach(() => {
  address.query = "";
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});
const visit = (link: string) => {
  window.history.replaceState(null, "", link);
  address.query = window.location.search;
};

const panel = (slug: string, onChanged = vi.fn()) => <PlacePanel city={tehran} place={tehran.find(slug)!} locked={false} onClose={vi.fn()} onChanged={onChanged} />;
const scores = async () => within(await screen.findByRole("region", { name: "Scores out of 5" }));
const notEnough = (board: ReturnType<typeof within>) => board.getByText("Not rated enough yet").closest("details")!;

it("tells the story of an ancient place, also while its tile is locked", () => {
  connectSampleApi();
  show(<PlacePanel city={tehran} place={tehran.find("safayieh")!} locked onClose={vi.fn()} onChanged={vi.fn()} />);
  expect(screen.getByRole("region")).toHaveTextContent(/Cheshmeh Ali.*more than 7,000 years/);
});

describe("scores", () => {
  it("come first, with what enough reviews rate", async () => {
    connectSampleApi();
    show(panel("bazaar"));
    const board = await scores();
    expect(screen.getByRole("tab", { name: "Reviews" })).toHaveAttribute("aria-selected", "true");
    expect(board.getByText("11 reviews")).toBeInTheDocument();
    const shown = board.getAllByRole("button").filter((button) => !button.closest("details"));
    expect(shown.map((button) => button.textContent)).toEqual([
      expect.stringMatching(/^Daytime safety5 reviews.*4\.9$/),
      expect.stringMatching(/^Night safety5 reviews.*4\.5$/),
      expect.stringMatching(/^Phone safety3 reviews.*2\.8$/),
      expect.stringMatching(/^Safe from theft3 reviews.*3\.9$/),
    ]);
  });

  it("hide the others in a closed section, and never offer what nobody rated", async () => {
    connectSampleApi();
    show(panel("bazaar"));
    const closed = notEnough(await scores());
    expect(closed.open).toBe(false);
    closed.open = true;
    expect(await within(closed).findByText("Free from harassment")).toBeInTheDocument();
    expect(within(closed).getByText("Free from harassment").closest("li")).toHaveTextContent("No reviews yet");
    expect(within(closed).getAllByRole("button").map((button) => button.textContent)).toEqual([
      expect.stringMatching(/^Comfortable alone2 reviews/),
      expect.stringMatching(/^Street lighting2 reviews/),
      expect.stringMatching(/^Traffic safety2 reviews/),
    ]);
  });

  it("show a grey overall score with a reason when there are few reviews", async () => {
    connectSampleApi();
    show(panel("jahad"));
    const board = await scores();
    expect(board.getByText("1 review", { selector: "p *" })).toBeInTheDocument();
    expect(board.getByText(/Too few reviews to rely on this score yet/)).toBeInTheDocument();
  });

  it("say when nobody gave stars, and still list what can be rated", async () => {
    const { call } = signIn("owner");
    const punak = (call("GET", "/api/cities/tehran/map").body as { id: number; slug: string }[]).find((area) => area.slug === "punak")!;
    call("PATCH", "/api/admin/cities/tehran/neighborhoods", { ids: [punak.id], status: "open" });
    show(panel("punak"));
    const board = await scores();
    expect(board.getByText(/No review has given stars here yet/)).toBeInTheDocument();
    await waitFor(() => expect(within(notEnough(board)).getAllByText("No reviews yet")).toHaveLength(8));
  });

  it("mark the one that the map shows", async () => {
    connectSampleApi();
    show(<PlacePanel city={tehran} place={tehran.find("bazaar")!} locked={false} time="night" onClose={vi.fn()} onChanged={vi.fn()} />);
    expect((await screen.findByText(/On the map now$/)).closest("button")).toHaveTextContent("Night safety");
  });
});

describe("filtering by an aspect", () => {
  const phone = () => screen.getByRole("button", { name: /^Phone safety/ });

  it("shows only the reviews that rate it, until it is pressed again", async () => {
    connectSampleApi();
    visit("/tehran?place=bazaar");
    const { user } = show(panel("bazaar"));
    await scores();
    await waitFor(() => expect(screen.getAllByRole("article").length).toBeGreaterThan(3));
    await user.click(phone());
    expect(phone()).toHaveAttribute("aria-pressed", "true");
    expect(window.location.search).toBe("?place=bazaar&aspect=phone");
    await waitFor(() => expect(screen.getAllByRole("article")).toHaveLength(3));
    expect(screen.getByText("Lovely but watch your phone.")).toBeInTheDocument();
    for (const card of screen.getAllByRole("article")) expect(within(card).getByText("Phone safety")).toBeInTheDocument();

    await user.click(phone());
    expect(phone()).toHaveAttribute("aria-pressed", "false");
    await waitFor(() => expect(screen.getAllByRole("article").length).toBeGreaterThan(3));
    expect(window.location.search).toBe("?place=bazaar");
  });

  it("also works for one with few reviews, and from a link, and ends with the chip", async () => {
    connectSampleApi();
    visit("/tehran?place=bazaar&aspect=solo");
    const { user } = show(panel("bazaar"));
    expect(notEnough(await scores()).open).toBe(true);
    expect(screen.getByRole("button", { name: /^Comfortable alone/ })).toHaveAttribute("aria-pressed", "true");
    await waitFor(() => expect(screen.getAllByRole("article")).toHaveLength(2));
    await user.click(screen.getByRole("button", { name: "Show all reviews, not only Comfortable alone" }));
    await waitFor(() => expect(screen.getAllByRole("article").length).toBeGreaterThan(2));
  });

  it("reads more pages with the same filter", async () => {
    const { fetch } = connectSampleApi();
    visit("/tehran?place=vanak&aspect=night");
    const api = fetch.getMockImplementation()!;
    // Parts of two, so that a few reviews are enough for more than one.
    fetch.mockImplementation((path, init) => api(path.replace("limit=20", "limit=2"), init));
    const { user } = show(panel("vanak"));
    await user.click(await screen.findByRole("button", { name: "Show more" }));
    await waitFor(() => expect(screen.getAllByRole("article")).toHaveLength(4));
    for (const card of screen.getAllByRole("article")) expect(within(card).getByText("Night safety")).toBeInTheDocument();
  });
});

describe("writing from the panel", () => {
  const stars = (aspect: string, n: number) => fireEvent.click(within(screen.getByRole("radiogroup", { name: aspect })).getByRole("radio", { name: `${n} out of 5` }));

  it("refreshes the scores and the map, and lets people write again", async () => {
    const { me, call } = signIn("neda");
    const changed = vi.fn();
    const { user } = show(panel("jahad", changed), { me });
    await scores();
    for (const count of [2, 3]) {
      await user.click(screen.getByRole("button", { name: "Write a review" }));
      await screen.findByRole("radiogroup", { name: "Night safety" });
      stars("Night safety", 2);
      await user.click(screen.getByRole("button", { name: "Publish" }));
      await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
      const board = await scores();
      expect(await board.findAllByText(`${count} reviews`)).not.toHaveLength(0);
      expect(changed).toHaveBeenCalledTimes(count - 1);
    }
    expect(screen.queryByText(/Too few reviews to rely/)).not.toBeInTheDocument();
    expect((call("GET", "/api/cities/tehran/neighborhoods/jahad").body as NeighborhoodDetail).score).toMatchObject({ enough: true, review_count: 3 });
  });

  it("refreshes the scores after a vote, and keeps the list", async () => {
    const { me } = signIn("omid");
    const changed = vi.fn();
    const { user } = show(panel("bazaar", changed), { me });
    const card = (await screen.findByRole("heading", { name: "Agree the taxi fare first" })).closest("article")!;
    await user.click(within(card).getByRole("button", { name: "Vote up" }));
    await waitFor(() => expect(changed).toHaveBeenCalledOnce());
    expect(card).toBeInTheDocument();
  });

  it("keeps the panel when the new scores do not arrive", async () => {
    const { me, fetch } = signIn("omid");
    const { user } = show(panel("bazaar"), { me });
    const card = (await screen.findByRole("heading", { name: "Agree the taxi fare first" })).closest("article")!;
    const api = fetch.getMockImplementation()!;
    fetch.mockImplementation(async (path, init) => {
      if (path.endsWith("/bazaar")) throw new TypeError("down");
      return api(path, init);
    });
    await user.click(within(card).getByRole("button", { name: "Vote up" }));
    await waitFor(() => expect(fetch).toHaveBeenLastCalledWith(expect.stringMatching(/\/bazaar$/), expect.anything()));
    expect(card).toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("removes a filter that would hide the new review", async () => {
    const { me } = signIn("neda");
    visit("/tehran?place=bazaar&aspect=phone");
    const { user } = show(panel("bazaar"), { me });
    await scores();
    await user.click(screen.getByRole("button", { name: "Write a review" }));
    await user.type(screen.getByLabelText("Text"), "Try the saffron tea");
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await waitFor(() => expect(screen.getAllByRole("article")[0]).toHaveTextContent("Try the saffron tea"));
    expect(window.location.search).toBe("?place=bazaar&sort=new");
  });

  it("asks guests to log in, and brings them back", async () => {
    connectSampleApi();
    visit("/tehran?place=tajrish");
    const { user } = show(panel("tajrish"));
    await user.click(await screen.findByRole("button", { name: "Write a review" }));
    expect(push).not.toHaveBeenCalled();
    expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute("href", "/login?next=%2F%3Fplace%3Dtajrish");
  });

  it("tells banned users why they cannot write", async () => {
    connectSampleApi("kian");
    const me = person({ ban: { id: 1, reason: "", starts_at: "2026-12-20T00:00:00Z", ends_at: "2026-12-31T09:00:00Z" } });
    const { user } = show(panel("tajrish"), { me });
    await user.click(await screen.findByRole("button", { name: "Write a review" }));
    expect(screen.getByText(/banned until 31\/12\/2026/)).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });
});

describe("a link that asks for a review", () => {
  it("opens the window once, and leaves the address when it closes", async () => {
    const { me } = signIn("neda");
    visit("/tehran?place=bazaar&rate=1");
    const { user } = show(panel("bazaar"), { me });
    const dialog = within(await screen.findByRole("dialog", { name: "Review Bazaar" }));
    await user.click(dialog.getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(window.location.search).toBe("?place=bazaar");
  });

  it("asks a guest to log in", async () => {
    connectSampleApi();
    visit("/?place=bazaar&rate=1");
    show(panel("bazaar"));
    expect(await screen.findByRole("dialog", { name: "This needs an account" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute("href", "/login?next=%2F%3Fplace%3Dbazaar%26rate%3D1");
    expect(screen.queryByRole("dialog", { name: "Review Bazaar" })).not.toBeInTheDocument();
  });

  it("opens nothing for a locked neighbourhood", () => {
    const { me } = signIn("neda");
    visit("/tehran?place=punak&rate=1");
    show(<PlacePanel city={tehran} place={tehran.find("punak")!} locked onClose={vi.fn()} onChanged={vi.fn()} />, { me });
    expect(screen.getByText("Not open yet")).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });
});

it("keeps the list while somebody looks at the cats and places", async () => {
  const { call } = connectSampleApi();
  const { user } = show(panel("bazaar"));
  await screen.findByText("Lovely but watch your phone.");
  const before = screen.getAllByRole("article").length;
  await user.click(screen.getByRole("tab", { name: "Cats and places" }));
  expect(screen.queryByRole("article")).not.toBeInTheDocument();
  await user.click(screen.getByRole("tab", { name: "Reviews" }));
  expect(screen.getAllByRole("article")).toHaveLength(before);
  expect((call("GET", "/api/cities/tehran/neighborhoods/bazaar/contents").body as { items: Content[] }).items).toHaveLength(before);
});
