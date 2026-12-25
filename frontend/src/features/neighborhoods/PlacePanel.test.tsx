import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import tehran from "@/features/cities/maps/tehran";
import { connectSampleApi } from "@/test/api";
import { person, show } from "@/test/render";
import { PlacePanel } from "./PlacePanel";

const push = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ usePathname: () => "/", useRouter: () => ({ push, refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));

beforeEach(() => push.mockReset());
afterEach(() => {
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
    expect(scores).toHaveTextContent("–");
    expect(scores).toHaveTextContent("1 rating");
    expect(scores).toHaveTextContent("not enough ratings");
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
    expect(screen.getByRole("region", { name: "Scores out of 5" })).toHaveTextContent("2 ratings");

    await user.click(screen.getByRole("button", { name: "Change my rating" }));
    expect(within(screen.getByRole("group", { name: "Overall" })).getByRole("radio", { name: "3" })).toBeChecked();
    await user.click(screen.getByRole("button", { name: "Delete my rating" }));
    await waitFor(() => expect(screen.getByRole("button", { name: "Rate it" })).toBeInTheDocument());
  });
});
