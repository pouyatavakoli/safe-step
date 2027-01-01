import { createEvent, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Dashboard } from "@/features/account/Dashboard";
import tehran from "@/features/cities/maps/tehran";
import type { NeighborhoodDetail } from "@/lib/types";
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

it("tells the story of an ancient place, also while its tile is locked", () => {
  connectSampleApi();
  show(<PlacePanel city={tehran} place={tehran.find("safayieh")!} locked onClose={vi.fn()} onChanged={vi.fn()} />);
  expect(screen.getByRole("region")).toHaveTextContent(/Cheshmeh Ali.*more than 7,000 years/);
});

const panel = (slug: string, onChanged = vi.fn()) => <PlacePanel city={tehran} place={tehran.find(slug)!} locked={false} onClose={vi.fn()} onChanged={onChanged} />;

describe("neighbourhood panel", () => {
  it("shows the scores and what people noticed", async () => {
    connectSampleApi();
    show(panel("bazaar"));
    const scores = await screen.findByRole("region", { name: "Scores out of 5" });
    expect(scores).toHaveTextContent(/Overall.*ratings.*Daytime safety.*Night safety.*Safe from theft.*Comfortable alone/);
    expect(await screen.findByText(/Poorly lit, Quiet, Night/)).toBeInTheDocument();
    expect(screen.getAllByText("Confirmed").length).toBeGreaterThan(0);
  });

  it("marks the score that the map shows", async () => {
    connectSampleApi();
    show(<PlacePanel city={tehran} place={tehran.find("bazaar")!} locked={false} time="night" onClose={vi.fn()} onChanged={vi.fn()} />);
    const mark = await screen.findByText("On the map now");
    expect(mark.closest("dt")).toHaveTextContent("Night safety");
  });

  it("does not make up scores when there are too few ratings", async () => {
    connectSampleApi();
    show(panel("jahad"));
    const scores = await screen.findByRole("region", { name: "Scores out of 5" });
    expect(scores).toHaveTextContent("There are not enough ratings to show scores yet. Yours would help.");
    expect(scores).not.toHaveTextContent(/\d|–/);
    expect(screen.getByRole("button", { name: "Rate it" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Share" })).toBeInTheDocument();
  });

  it("asks guests to log in, and brings them back", async () => {
    connectSampleApi();
    window.history.replaceState(null, "", "/tehran?place=tajrish");
    const { user } = show(panel("tajrish"));
    await user.click(await screen.findByRole("button", { name: "Rate it" }));
    expect(push).not.toHaveBeenCalled();
    expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute("href", "/login?next=%2F%3Fplace%3Dtajrish");
  });

  it("tells banned users why they cannot rate", async () => {
    connectSampleApi("kian");
    const me = person({ ban: { id: 1, reason: "", starts_at: "2026-12-20T00:00:00Z", ends_at: "2026-12-31T09:00:00Z" } });
    const { user } = show(panel("tajrish"), { me });
    await user.click(await screen.findByRole("button", { name: "Rate it" }));
    expect(screen.getByText(/banned until 31\/12\/2026/)).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("needs every answer, then saves, changes and deletes a rating", async () => {
    connectSampleApi("neda");
    const changed = vi.fn();
    const { user } = show(panel("jahad", changed), { me: person() });
    await user.click(await screen.findByRole("button", { name: "Rate it" }));
    const dialog = screen.getByRole("dialog", { name: "Rate Jahad" });
    await user.click(within(dialog).getByRole("button", { name: "Save my rating" }));
    expect(within(dialog).getByRole("alert")).toHaveTextContent("Answer every question first.");

    for (const group of within(dialog).getAllByRole("group")) await user.click(within(group).getAllByRole("radio")[2]!);
    await user.click(within(dialog).getByRole("button", { name: "Save my rating" }));
    expect(await screen.findByText("Thank you. Your rating is saved.")).toBeInTheDocument();
    expect(changed).toHaveBeenCalledOnce();
    expect(screen.getByRole("region", { name: "Scores out of 5" })).toHaveTextContent("not enough ratings");

    await user.click(screen.getByRole("button", { name: "Change my rating" }));
    expect(within(screen.getByRole("group", { name: "Overall" })).getByRole("radio", { name: "3" })).toBeChecked();
    await user.click(screen.getByRole("button", { name: "Delete my rating" }));
    await user.click(within(screen.getByRole("dialog", { name: "Delete your rating of Jahad?" })).getByRole("button", { name: "Delete my rating" }));
    await waitFor(() => expect(screen.getByRole("button", { name: "Rate it" })).toBeInTheDocument());
  });
});

describe("changing a rating", () => {
  const answers = { overall: 2, day_safety: 4, night_safety: 1, theft_risk: 5, solo_comfort: 3, familiarity: 2 };
  const rating = "/api/cities/tehran/neighborhoods/bazaar/rating";
  const visit = (link: string) => {
    window.history.replaceState(null, "", link);
    address.query = window.location.search;
  };
  const stored = (call: ReturnType<typeof signIn>["call"]) => (call("GET", "/api/cities/tehran/neighborhoods/bazaar").body as NeighborhoodDetail).my_rating;

  it("opens the rating window from the dashboard", async () => {
    const { me, call } = signIn("neda");
    call("PUT", rating, answers);
    const dashboard = show(<Dashboard me={me} first="ratings" />, { me });
    const link = (await screen.findByRole("link", { name: "Change" })).getAttribute("href")!;
    expect(link).toBe("/tehran?place=bazaar&rate=1");
    dashboard.unmount();

    visit(link);
    const { user } = show(panel("bazaar"), { me });
    const dialog = within(await screen.findByRole("dialog", { name: "Rate Bazaar" }));
    const picked = dialog.getAllByRole("group").map((group) => within(group).getAllByRole("radio").findIndex((radio) => (radio as HTMLInputElement).checked) + 1);
    expect(picked).toEqual(Object.values(answers));

    await user.click(dialog.getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(window.location.pathname + window.location.search).toBe("/tehran?place=bazaar");
    expect(screen.getByRole("region", { name: "Bazaar" })).toBeInTheDocument();
  });

  it("opens the rating window for a place without a score", async () => {
    const { me } = signIn("neda");
    visit("/tehran?place=jahad&rate=1");
    show(panel("jahad"), { me });
    expect(await screen.findByRole("dialog", { name: "Rate Jahad" })).toBeInTheDocument();
  });

  it("removes the request from the address after sending", async () => {
    const { me, call } = signIn("neda");
    call("PUT", rating, answers);
    visit("/tehran?place=bazaar&rate=1");
    const { user } = show(panel("bazaar"), { me });
    await user.click(await screen.findByRole("button", { name: "Save my rating" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(window.location.search).toBe("?place=bazaar");
  });

  it("asks a guest who opens the link to log in", async () => {
    connectSampleApi();
    visit("/?place=bazaar&rate=1");
    show(panel("bazaar"));
    expect(await screen.findByRole("dialog", { name: "This needs an account" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute("href", "/login?next=%2F%3Fplace%3Dbazaar%26rate%3D1");
    expect(screen.queryByRole("dialog", { name: "Rate Bazaar" })).not.toBeInTheDocument();
  });

  it("opens nothing for a locked neighbourhood", () => {
    const { me } = signIn("neda");
    visit("/tehran?place=punak&rate=1");
    show(<PlacePanel city={tehran} place={tehran.find("punak")!} locked onClose={vi.fn()} onChanged={vi.fn()} />, { me });
    expect(screen.getByText("Not open yet")).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("asks before it deletes a rating", async () => {
    const { me, call, fetch } = signIn("neda");
    call("PUT", rating, answers);
    const { user } = show(panel("bazaar"), { me });
    await user.click(await screen.findByRole("button", { name: "Change my rating" }));
    const ask = async () => {
      await user.click(within(screen.getByRole("dialog", { name: "Rate Bazaar" })).getByRole("button", { name: "Delete my rating" }));
      return within(screen.getByRole("dialog", { name: "Delete your rating of Bazaar?" }));
    };

    await user.click((await ask()).getByRole("button", { name: "Cancel" }));
    expect(screen.getByRole("dialog")).toHaveAccessibleName("Rate Bazaar");
    expect(stored(call)).toEqual(answers);

    // Escape closes the question only.
    await ask();
    const top = screen.getByRole("dialog", { name: "Delete your rating of Bazaar?" });
    fireEvent(top, createEvent("cancel", top, { cancelable: true }));
    expect(screen.getByRole("dialog")).toHaveAccessibleName("Rate Bazaar");

    const question = await ask();
    expect(question.getByText("It no longer counts for the score. You can rate again at any time.")).toBeInTheDocument();
    fetch.mockRejectedValueOnce(new TypeError("down"));
    await user.click(question.getByRole("button", { name: "Delete my rating" }));
    expect(await question.findByRole("alert")).toHaveTextContent("We cannot reach SafeStep");
    expect(stored(call)).toEqual(answers);

    await user.click(question.getByRole("button", { name: "Delete my rating" }));
    expect(await screen.findByText("Your rating is deleted.")).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(stored(call)).toBeNull();
  });
});
