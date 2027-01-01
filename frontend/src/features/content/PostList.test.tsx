import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { PictureError } from "@/features/reviews/shrink";
import { connectSampleApi, signIn } from "@/test/api";
import { person, show } from "@/test/render";
import type { Content, Page } from "@/lib/types";
import { PostList } from "./PostList";

const push = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ usePathname: () => "/", useRouter: () => ({ push, refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));
// jsdom has no canvas. What a picture becomes has its own test.
const shrink = vi.hoisted(() => vi.fn());
vi.mock("@/features/reviews/shrink", async (real) => ({ ...(await real<object>()), shrinkPicture: shrink }));
const jpeg = new Uint8Array([0xff, 0xd8, 0xff, 0xe0]);
beforeEach(() => {
  push.mockReset();
  shrink.mockReset().mockImplementation(async () => new Blob([jpeg], { type: "image/jpeg" }));
  let n = 0;
  vi.stubGlobal("URL", Object.assign(URL, { createObjectURL: vi.fn(() => `blob:${++n}`), revokeObjectURL: vi.fn() }));
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const taxiTip = "Agree the taxi fare first";
const post = async (title: string) => (await screen.findByRole("heading", { name: title })).closest("article")!;
const list = <PostList place={{ city_slug: "tehran", neighborhood_slug: "bazaar" }} />;

describe("reading", () => {
  it("sorts and searches", async () => {
    connectSampleApi();
    const { user } = show(list);
    await post(taxiTip);
    await user.selectOptions(screen.getByLabelText("Sort by"), "top");
    await waitFor(() => expect(within(screen.getAllByRole("article")[0]!).getByRole("heading")).toHaveTextContent("Lovely after sunset"));
    await user.type(screen.getByLabelText("Search in reviews"), "taxi");
    await waitFor(() => expect(screen.getAllByRole("article")).toHaveLength(1));
    await post(taxiTip);
  });

  it("shows the stars of a review with words, not only with a colour", async () => {
    connectSampleApi();
    show(list);
    const card = (await screen.findByText("Lovely but watch your phone.")).closest("article")!;
    expect(within(card).getAllByRole("listitem").map((item) => item.textContent)).toEqual(["Night safety 55 out of 5", "Phone safety 33 out of 5"]);
    expect(within(card).queryByRole("heading")).not.toBeInTheDocument();
  });

  it("hides the writer of an unnamed review from others, and says so to the writer", async () => {
    const neda = signIn("neda");
    const mine = show(list, { me: neda.me });
    const note = await screen.findByText("Others do not see your name here.");
    expect(within(note.closest("article")!).getByRole("link", { name: "Neda(you)" })).toBeInTheDocument();
    mine.unmount();
    const omid = signIn("omid");
    show(list, { me: omid.me });
    const card = (await screen.findByText("Unnamed")).closest("article")!;
    expect(within(card).queryByText("Former member")).not.toBeInTheDocument();
    expect(screen.queryByText("Others do not see your name here.")).not.toBeInTheDocument();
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
    call("POST", "/api/cities/tehran/neighborhoods/bazaar/contents", { body: "My own tip" });
    show(list, { me: person() });
    const mine = within((await screen.findByText("My own tip")).closest("article")!);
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

const dialog = () => within(screen.getByRole("dialog"));
const rate = (aspect: string, n: number) => fireEvent.click(within(dialog().getByRole("radiogroup", { name: aspect })).getByRole("radio", { name: `${n} out of 5` }));
const cardOf = async (text: string) => within((await screen.findByText(text)).closest("article")!);
const posted = (fetch: ReturnType<typeof connectSampleApi>["fetch"]) => fetch.mock.calls.filter(([path, init]) => init?.method === "POST" && path.endsWith("/contents")).map(([, init]) => JSON.parse(init!.body as string));

describe("writing", () => {
  const start = async (name = "neda") => {
    const api = signIn(name);
    const page = show(list, { me: api.me });
    await post(taxiTip);
    await page.user.click(screen.getByRole("button", { name: "Write a review" }));
    await dialog().findByRole("radiogroup", { name: "Night safety" });
    return { ...api, ...page };
  };

  it("publishes, edits and deletes your own review", async () => {
    const { user, fetch } = await start();
    expect(screen.getByRole("dialog")).toHaveAccessibleName("Review Bazaar");
    expect(dialog().getAllByRole("radiogroup")).toHaveLength(8);
    expect(dialog().getAllByRole("radio").some((radio) => (radio as HTMLInputElement).checked)).toBe(false);
    await user.click(dialog().getByRole("button", { name: "Publish" }));
    expect(dialog().getByRole("alert")).toHaveTextContent("This review is empty.");
    expect(posted(fetch)).toEqual([]);

    rate("Night safety", 5);
    rate("Traffic safety", 2);
    await user.click(dialog().getByRole("button", { name: "Clear Traffic safety" }));
    expect(within(dialog().getByRole("radiogroup", { name: "Traffic safety" })).getAllByRole("radio")[0]).toHaveFocus();
    await user.type(dialog().getByLabelText("Text"), "Try the saffron");
    await user.click(dialog().getByRole("button", { name: "Publish" }));
    let card = await cardOf("Try the saffron");
    expect(posted(fetch)).toEqual([{ body: "Try the saffron", aspects: [{ aspect_id: 2, stars: 5 }], image_ids: [] }]);
    expect(card.getByText("Night safety")).toBeInTheDocument();

    await user.click(card.getByRole("button", { name: "Edit" }));
    await dialog().findByRole("radiogroup", { name: "Night safety" });
    expect(within(dialog().getByRole("radiogroup", { name: "Night safety" })).getByRole("radio", { name: "5 out of 5" })).toBeChecked();
    await user.click(dialog().getByRole("button", { name: "Clear Night safety" }));
    rate("Phone safety", 3);
    await user.type(dialog().getByLabelText("Text"), " tea");
    await user.click(dialog().getByRole("button", { name: "Save" }));
    card = await cardOf("Try the saffron tea");
    expect(card.getByText("edited")).toBeInTheDocument();
    expect(card.getByText("Phone safety")).toBeInTheDocument();
    expect(card.queryByText("Night safety")).not.toBeInTheDocument();

    await user.click(card.getByRole("button", { name: "Delete" }));
    await user.click(within(screen.getByRole("dialog", { name: "Delete this?" })).getByRole("button", { name: "Delete" }));
    await waitFor(() => expect(screen.queryByText("Try the saffron tea")).not.toBeInTheDocument());
  });

  it("needs only stars, and allows another review at once", async () => {
    const { user, fetch } = await start();
    rate("Night safety", 4);
    await user.click(dialog().getByRole("button", { name: "Publish" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: "Write a review" }));
    await dialog().findByRole("radiogroup", { name: "Night safety" });
    rate("Night safety", 1);
    await user.click(dialog().getByRole("button", { name: "Publish" }));
    await waitFor(() => expect(posted(fetch)).toHaveLength(2));
  });

  it("names the limit of a text that is too long, and sends nothing", async () => {
    const { user, fetch } = await start();
    const text = dialog().getByLabelText("Text");
    fireEvent.change(text, { target: { value: "a".repeat(10_001) } });
    await user.click(screen.getByRole("button", { name: "Publish" }));
    expect(text).toBeInvalid();
    expect(text).toHaveAccessibleDescription(/10,000 characters/);
    expect(posted(fetch)).toHaveLength(0);
    // One emoji is one character, and the spaces around the text do not count.
    fireEvent.change(text, { target: { value: ` ${"🐈".repeat(10_000)} ` } });
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await waitFor(() => expect(posted(fetch)).toHaveLength(1));
  });

  it("keeps the title of an old review", async () => {
    const { user } = show(list, { me: signIn("neda").me });
    await user.click(within(await post("Lovely after sunset, bring a coat")).getByRole("button", { name: "Edit" }));
    await dialog().findByRole("radiogroup", { name: "Night safety" });
    expect(dialog().getByText("Lovely after sunset, bring a coat")).toBeInTheDocument();
    fireEvent.change(dialog().getByLabelText("Text"), { target: { value: "" } });
    await user.click(dialog().getByRole("button", { name: "Save" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    await post("Lovely after sunset, bring a coat");
  });

  it("keeps an aspect that was switched off until its writer clears it", async () => {
    const api = signIn("owner");
    api.call("PATCH", "/api/admin/aspects/2", { is_active: false });
    api.call("POST", "/api/auth/login", { email: "omid@example.test", password: "walk-safely-1" });
    const { user } = show(list, { me: person({ id: 6 }) });
    await user.click((await cardOf("Lovely but watch your phone.")).getByRole("button", { name: "Edit" }));
    await dialog().findByRole("radiogroup", { name: "Phone safety" });
    expect(dialog().getAllByRole("radiogroup").at(-1)).toHaveAccessibleName("Night safety");
    await user.click(dialog().getByRole("button", { name: "Save" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect((await cardOf("Lovely but watch your phone.")).getByText("Night safety")).toBeInTheDocument();
  });

  describe("with pictures", () => {
    const file = (name: string) => new File(["x"], name, { type: "image/png" });
    const choose = (...names: string[]) => fireEvent.change(dialog().getByLabelText("Add pictures"), { target: { files: names.map(file) } });
    const ready = (text: string) => waitFor(() => expect(dialog().getByText(text)).toBeInTheDocument());

    it("sends them at once, and publishes them in order", async () => {
      const { user, fetch } = await start();
      choose("a.png", "b.png");
      expect(dialog().getByRole("button", { name: "Sending pictures…" })).toBeDisabled();
      await ready("Pictures ready: 2 of 2");
      const sent = fetch.mock.calls.filter(([path]) => path === "/api/images");
      expect(sent).toHaveLength(2);
      expect(sent[0]![1]!.headers).toEqual({ "Content-Type": "image/jpeg" });
      expect(dialog().getByRole("img", { name: "Picture 1 of 2" })).toHaveAttribute("src", expect.stringMatching(/^blob:/));
      await user.click(dialog().getByRole("button", { name: "Remove picture 1" }));
      await ready("Pictures ready: 1 of 1");
      await user.click(dialog().getByRole("button", { name: "Publish" }));
      await waitFor(() => expect(posted(fetch)).toHaveLength(1));
      expect(posted(fetch)[0].image_ids).toHaveLength(1);
      expect(URL.revokeObjectURL).toHaveBeenCalledTimes(2);
    });

    it("says which one failed, and keeps the rest", async () => {
      const { user, fetch } = await start();
      const api = fetch.getMockImplementation()!;
      let down = true;
      fetch.mockImplementation(async (path, init) => {
        if (path === "/api/images" && down) throw new TypeError("down");
        return api(path, init);
      });
      shrink.mockRejectedValueOnce(new PictureError("notPicture")).mockRejectedValueOnce(new PictureError("tooBig"));
      choose("notes.txt", "huge.png", "c.png");
      await dialog().findByText("We cannot read this file as a picture. Try a JPEG or PNG.");
      await dialog().findByText("This picture is too big. Try a smaller one.");
      await dialog().findByText("No connection, so this picture was not sent.");
      await user.type(dialog().getByLabelText("Text"), "Look");
      await user.click(dialog().getByRole("button", { name: "Publish" }));
      expect(dialog().getByText("A picture was not sent. Try it again, or remove it.")).toBeInTheDocument();
      expect(posted(fetch)).toHaveLength(0);

      down = false;
      await user.click(dialog().getByRole("button", { name: "Send picture 3 again" }));
      await ready("Pictures ready: 1 of 3");
      for (let i = 0; i < 2; i++) await user.click(dialog().getByRole("button", { name: "Remove picture 1" }));
      await user.click(dialog().getByRole("button", { name: "Publish" }));
      await waitFor(() => expect(posted(fetch)).toHaveLength(1));
      expect(posted(fetch)[0]).toMatchObject({ body: "Look", image_ids: [expect.any(Number)] });
    });

    it("takes five at most, and says that it left some out", async () => {
      await start();
      choose("1", "2", "3", "4", "5", "6");
      expect(dialog().getByText("A review holds 5 pictures. We left out the rest.")).toBeInTheDocument();
      await ready("Pictures ready: 5 of 5");
      expect(shrink).toHaveBeenCalledTimes(5);
    });

    it("can remove one from a review that is published", async () => {
      const { me, call } = signIn("mina");
      const { user } = show(list, { me });
      const text = "The lane behind the gate, and the tea at the end of it.";
      await user.click((await cardOf(text)).getByRole("button", { name: "Edit" }));
      await dialog().findByRole("radiogroup", { name: "Night safety" });
      await user.click(dialog().getByRole("button", { name: "Remove picture 1" }));
      await user.click(dialog().getByRole("button", { name: "Save" }));
      await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
      const { items } = call("GET", "/api/cities/tehran/neighborhoods/bazaar/contents").body as Page<Content>;
      expect(items.find((item) => item.body === text)!.images).toHaveLength(2);
    });
  });
});

describe("pictures in a review", () => {
  const text = "The lane behind the gate, and the tea at the end of it.";
  const connection = (on: boolean) => {
    vi.spyOn(window.navigator, "onLine", "get").mockReturnValue(on);
    fireEvent(window, new Event(on ? "online" : "offline"));
  };

  it("open in full and step to the next", async () => {
    connectSampleApi();
    const { user } = show(list);
    await user.click((await cardOf(text)).getByRole("button", { name: "Open picture 1 of 3" }));
    const first = dialog().getByRole("img", { name: "Picture 1 of 3" });
    expect(first).toHaveAttribute("src", expect.stringMatching(/^\/api\/images\/\d+$/));
    await user.click(dialog().getByRole("button", { name: "Next: Picture 2 of 3" }));
    expect(dialog().getByRole("img", { name: "Picture 2 of 3" })).not.toHaveAttribute("src", first.getAttribute("src"));
    await user.click(dialog().getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("say when they cannot load, and come back with the connection", async () => {
    connectSampleApi();
    show(list);
    const card = await cardOf(text);
    fireEvent.error(card.getAllByRole("img")[0]!);
    expect(card.getByText("This picture cannot be shown.")).toBeInTheDocument();
    expect(card.getAllByRole("img")).toHaveLength(2);
    connection(false);
    expect(card.getByText(/^You have no connection now/)).toBeInTheDocument();
    connection(true);
    expect(card.getAllByRole("img")).toHaveLength(3);
  });

  it("say so too when they failed before the page was ready", async () => {
    connectSampleApi();
    vi.spyOn(HTMLImageElement.prototype, "complete", "get").mockReturnValue(true);
    vi.spyOn(HTMLImageElement.prototype, "naturalWidth", "get").mockReturnValue(0);
    show(list);
    expect((await cardOf(text)).getAllByText("This picture cannot be shown.")).toHaveLength(3);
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
