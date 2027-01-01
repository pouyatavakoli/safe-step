import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { connectSampleApi } from "@/test/api";
import { person, show } from "@/test/render";
import type { Content } from "@/lib/types";
import { PostList } from "./PostList";
import { isPhotoUrl } from "./rules";

const push = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ usePathname: () => "/", useRouter: () => ({ push, refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));
beforeEach(() => push.mockReset());
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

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

  it("has no arrows on what you wrote", async () => {
    const { call } = connectSampleApi("neda");
    call("POST", "/api/cities/tehran/neighborhoods/bazaar/contents", { kind: "tip", title: "My own tip", body: "" });
    show(list, { me: person() });
    const mine = within(await post("My own tip"));
    expect(mine.queryByRole("button", { name: /Vote/ })).not.toBeInTheDocument();
    expect(mine.getByText("Score")).toBeInTheDocument();
    expect(within(await post(taxiTip)).getByRole("button", { name: "Vote up" })).toBeInTheDocument();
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

  it("names the limit of a text that is too long, and sends nothing", async () => {
    const { fetch } = connectSampleApi("neda");
    const { user } = show(list, { me: person() });
    await post(taxiTip);
    await user.click(screen.getByRole("button", { name: "Write" }));
    await user.type(screen.getByLabelText("Title"), "Long story");
    const text = screen.getByLabelText("Text (optional)");
    fireEvent.change(text, { target: { value: "a".repeat(10_001) } });
    await user.click(screen.getByRole("button", { name: "Publish" }));
    expect(text).toBeInvalid();
    expect(text).toHaveAccessibleDescription(/10,000 characters/);
    const sent = () => fetch.mock.calls.filter(([, init]) => init?.method === "POST");
    expect(sent()).toHaveLength(0);
    // One emoji is one character, and the spaces around the text do not count.
    fireEvent.change(text, { target: { value: ` ${"🐈".repeat(10_000)} ` } });
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await post("Long story");
    expect(sent()).toHaveLength(1);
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

describe("photos", () => {
  const url = "https://photo.invalid/a.jpg";
  const openPhoto = "Open the photo's address";
  const withPhoto = () => {
    const api = connectSampleApi("neda");
    const photo = api.call("POST", "/api/cities/tehran/neighborhoods/bazaar/contents", { kind: "photo", title: "The old gate", body: "", url, option_ids: [] }).body as Content;
    return { ...api, photo };
  };
  const connection = (on: boolean) => {
    vi.spyOn(window.navigator, "onLine", "get").mockReturnValue(on);
    fireEvent(window, new Event(on ? "online" : "offline"));
  };
  const write = () => {
    fireEvent.click(screen.getByRole("button", { name: "Write" }));
    const dialog = within(screen.getByRole("dialog"));
    fireEvent.click(dialog.getByRole("radio", { name: "Photo" }));
    const type = (value: string) => fireEvent.change(dialog.getByLabelText("Link to the photo"), { target: { value } });
    return { dialog, type };
  };
  const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

  it("says when a photo cannot load", async () => {
    withPhoto();
    const { unmount } = show(list, { me: person() });
    const card = within(await post("The old gate"));
    expect(card.queryByText("This photo cannot be shown.")).not.toBeInTheDocument();
    fireEvent.error(card.getByRole("img", { name: "The old gate" }));
    const explained = () => {
      expect(card.getByText("This photo cannot be shown.")).toBeInTheDocument();
      expect(card.queryByRole("img")).not.toBeInTheDocument();
      const link = card.getByRole("link", { name: openPhoto });
      expect(link).toHaveAttribute("href", url);
      expect(link).toHaveAttribute("target", "_blank");
      expect(link).toHaveAttribute("rel", "noopener noreferrer nofollow ugc");
    };
    explained();
    expect(card.getByRole("button", { name: "Edit" })).toBeInTheDocument();
    expect(card.getByRole("button", { name: "Reply" })).toBeInTheDocument();
    unmount();

    // It failed before React listened, so no event comes any more.
    vi.spyOn(HTMLImageElement.prototype, "complete", "get").mockReturnValue(true);
    vi.spyOn(HTMLImageElement.prototype, "naturalWidth", "get").mockReturnValue(0);
    show(list, { me: person() });
    const late = within(await post("The old gate"));
    expect(late.getByText("This photo cannot be shown.")).toBeInTheDocument();
    expect(late.queryByRole("img")).not.toBeInTheDocument();
  });

  it("waits for a connection to show the photo", async () => {
    withPhoto();
    show(list, { me: person() });
    const card = within(await post("The old gate"));
    connection(false);
    fireEvent.error(card.getByRole("img"));
    expect(card.getByText(/^You have no connection now/)).toBeInTheDocument();
    expect(card.queryByText("This photo cannot be shown.")).not.toBeInTheDocument();
    connection(true);
    expect(card.getByRole("img", { name: "The old gate" })).toHaveAttribute("src", url);
    expect(card.queryByText(/^You have no connection now/)).not.toBeInTheDocument();
  });

  it("previews the photo while writing", async () => {
    connectSampleApi("neda");
    show(list, { me: person() });
    await post(taxiTip);
    vi.useFakeTimers();
    const { dialog, type } = write();
    type("https://photo.test/a.jp");
    await pass(499);
    type("https://photo.test/a.jpg");
    await pass(499);
    expect(dialog.queryByRole("img")).not.toBeInTheDocument();
    await pass(1);
    expect(dialog.getByRole("img")).toHaveAttribute("src", "https://photo.test/a.jpg");
    expect(dialog.getByRole("img")).toHaveAttribute("referrerpolicy", "no-referrer");

    for (const wrong of ["photo.jpg", "javascript:alert(1)"]) {
      type(wrong);
      await pass(1000);
      expect(dialog.queryByRole("img")).not.toBeInTheDocument();
    }
  });

  it("lets people publish a photo that did not load", async () => {
    const { fetch } = connectSampleApi("neda");
    show(list, { me: person() });
    await post(taxiTip);
    const { dialog, type } = write();
    type(url);
    fireEvent.error(await dialog.findByRole("img"));
    expect(dialog.getByLabelText("Link to the photo")).toHaveAccessibleDescription(/We cannot load a photo from this address/);
    fireEvent.click(dialog.getByRole("button", { name: "Publish" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    const sent = fetch.mock.calls.find(([, init]) => init?.method === "POST")!;
    expect(JSON.parse(sent[1]!.body as string)).toMatchObject({ kind: "photo", url });
    expect(await screen.findByRole("img", { name: "Photo shared by a visitor" })).toHaveAttribute("src", url);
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
