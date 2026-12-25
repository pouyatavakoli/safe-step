import { screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { connectSampleApi } from "@/test/api";
import { person, show } from "@/test/render";
import { PostList } from "./PostList";
import { isPhotoUrl } from "./rules";

const push = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ usePathname: () => "/", useRouter: () => ({ push, refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));
beforeEach(() => push.mockReset());
afterEach(() => vi.unstubAllGlobals());

const taxiTip = "Agree the taxi fare first";
const post = async (title: string) => (await screen.findByRole("heading", { name: title })).closest("article")!;
const list = <PostList place={{ city_slug: "tehran", neighborhood_slug: "bazaar" }} onNote={vi.fn()} />;

describe("reading", () => {
  it("filters and sorts", async () => {
    connectSampleApi();
    const { user } = show(list);
    await post(taxiTip);
    await user.selectOptions(screen.getByLabelText("Show"), "tip");
    await waitFor(() => expect(screen.queryByRole("heading", { name: /Lovely after sunset/ })).not.toBeInTheDocument());
    await post(taxiTip);

    await user.selectOptions(screen.getByLabelText("Show"), "");
    await user.selectOptions(screen.getByLabelText("Sort by"), "top");
    await waitFor(() => expect(within(screen.getAllByRole("article")[0]!).getByRole("heading")).toHaveTextContent("Lovely after sunset"));
  });
});

describe("votes", () => {
  it("votes, changes and clears", async () => {
    connectSampleApi("neda");
    const { user } = show(list, { me: person() });
    const card = within(await post(taxiTip));
    const [up, down] = [card.getByRole("button", { name: "Vote up" }), card.getByRole("button", { name: "Vote down" })];
    await user.click(up);
    await waitFor(() => expect(card.getByText("87")).toBeInTheDocument());
    expect(up).toHaveAttribute("aria-pressed", "true");
    await user.click(down);
    await waitFor(() => expect(card.getByText("85")).toBeInTheDocument());
    await user.click(down);
    await waitFor(() => expect(card.getByText("86")).toBeInTheDocument());
    expect(down).toHaveAttribute("aria-pressed", "false");
  });

  it("goes back when the vote fails", async () => {
    const { fetch } = connectSampleApi("neda");
    const { user } = show(list, { me: person() });
    const card = within(await post(taxiTip));
    // Only the vote fails. Other requests may still be on their way.
    const answer = fetch.getMockImplementation()!;
    fetch.mockImplementation(async (path, init) => {
      if (path.endsWith("/vote")) throw new TypeError("down");
      return answer(path, init);
    });
    await user.click(card.getByRole("button", { name: "Vote up" }));
    expect(await screen.findByText(/cannot reach SafeStep/)).toBeInTheDocument();
    expect(card.getByText("86")).toBeInTheDocument();
  });

  it("asks guests before it sends them to login", async () => {
    connectSampleApi();
    const { user } = show(list);
    await user.click(within(await post(taxiTip)).getByRole("button", { name: "Vote up" }));
    const question = within(screen.getByRole("dialog", { name: "This needs an account" }));
    expect(question.getByRole("link", { name: "Log in" })).toHaveAttribute("href", expect.stringMatching(/^\/login\?next=/));
    expect(question.getByRole("link", { name: "Sign up" })).toHaveAttribute("href", expect.stringMatching(/^\/register\?next=/));
    await user.click(question.getByRole("button", { name: "Not now" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(push).not.toHaveBeenCalled();
  });
});

describe("writing", () => {
  it("publishes, edits and deletes your own post", async () => {
    connectSampleApi("neda");
    const { user } = show(list, { me: person() });
    await post(taxiTip);
    expect(within(await post(taxiTip)).queryByRole("button", { name: "Edit" })).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Write" }));
    const dialog = within(screen.getByRole("dialog", { name: "Write about Bazaar" }));
    await user.click(dialog.getByRole("button", { name: "Publish" }));
    expect(dialog.getByLabelText("Title")).toBeInvalid();
    await user.type(dialog.getByLabelText("Title"), "Try the saffron");
    await user.click(dialog.getByRole("button", { name: "Publish" }));

    let card = within(await post("Try the saffron"));
    await user.click(card.getByRole("button", { name: "Edit" }));
    await user.type(screen.getByLabelText("Title"), " tea");
    await user.click(screen.getByRole("button", { name: "Save" }));
    card = within(await post("Try the saffron tea"));
    expect(card.getByText("edited")).toBeInTheDocument();

    await user.click(card.getByRole("button", { name: "Delete" }));
    await user.click(within(screen.getByRole("dialog", { name: "Delete this?" })).getByRole("button", { name: "Delete" }));
    await waitFor(() => expect(screen.queryByRole("heading", { name: "Try the saffron tea" })).not.toBeInTheDocument());
  });

  it("needs every required choice in a safety note", async () => {
    connectSampleApi("neda");
    const onNote = vi.fn();
    const { user } = show(<PostList place={{ city_slug: "tehran", neighborhood_slug: "bazaar" }} onNote={onNote} />, { me: person() });
    await user.click(screen.getByRole("button", { name: "Write" }));
    await user.click(screen.getByRole("radio", { name: "Safety note" }));
    await user.click(await screen.findByRole("radio", { name: "Dark" }));
    await user.click(screen.getByRole("button", { name: "Publish" }));
    expect(screen.getByRole("alert")).toHaveTextContent("every required question");
    await user.click(screen.getByRole("radio", { name: "Empty" }));
    await user.click(screen.getByRole("button", { name: "Publish" }));
    expect(await screen.findByRole("heading", { name: "Dark, Empty" })).toBeInTheDocument();
    expect(onNote).toHaveBeenCalledOnce();
  });

  it("accepts only web links for photos", () => {
    expect(isPhotoUrl("https://example.test/a.jpg")).toBe(true);
    expect(isPhotoUrl("javascript:alert(1)")).toBe(false);
    expect(isPhotoUrl("data:image/png;base64,AA")).toBe(false);
    expect(isPhotoUrl("photo.jpg")).toBe(false);
  });
});

describe("replies and reports", () => {
  it("adds a reply to the thread", async () => {
    connectSampleApi("neda");
    const { user } = show(list, { me: person() });
    const card = within(await post(taxiTip));
    await user.click(card.getByRole("button", { name: "2 replies" }));
    const [field] = (await card.findAllByLabelText("Your reply")).slice(-1);
    await user.type(field!, "So true");
    await user.click(card.getAllByRole("button", { name: "Send reply" }).at(-1)!);
    expect(await card.findByText("So true")).toBeInTheDocument();
    expect(card.getByRole("button", { name: "3 replies" })).toBeInTheDocument();

    await user.click(card.getByRole("button", { name: "Delete" }));
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Delete" }));
    expect(await card.findByRole("button", { name: "2 replies" })).toBeInTheDocument();
    expect(card.queryByText("So true")).not.toBeInTheDocument();
  });

  it("says when you have already reported a post", async () => {
    connectSampleApi("omid");
    const { user } = show(list, { me: person({ id: 6 }) });
    const report = async () => {
      await user.click(within(await post(taxiTip)).getAllByRole("button", { name: "Report" })[0]!);
      await user.click(screen.getByRole("button", { name: "Send report" }));
    };
    await report();
    expect(await screen.findByText("Thank you. An admin will look at it.")).toBeInTheDocument();
    await report();
    expect(await screen.findByRole("alert")).toHaveTextContent("already reported");
  });
});
