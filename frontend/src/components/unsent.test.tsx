import { cleanup, createEvent, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { useState } from "react";
import { hydrateRoot } from "react-dom/client";
import { renderToString } from "react-dom/server";
import { act } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Users } from "@/features/admin/Users";
import { MyCats } from "@/features/cats/MyCats";
import { WriteDialog } from "@/features/content/WriteDialog";
import type { Content, Page } from "@/lib/types";
import { signIn } from "@/test/api";
import { show } from "@/test/render";
import { Dialog } from "./Dialog";
import { TextArea } from "./Field";

vi.mock("next/navigation", () => ({ usePathname: () => "/", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));
afterEach(() => vi.unstubAllGlobals());

function Form({ onClose }: { onClose: () => void }) {
  const [text, setText] = useState("");
  return (
    <Dialog title="Write" unsent={text !== ""} onClose={onClose}>
      <TextArea label="Text" value={text} onChange={(event) => setText(event.target.value)} />
    </Dialog>
  );
}
/** Whether the browser would ask before it closes the page. */
const pageAsks = () => !fireEvent(window, new Event("beforeunload", { cancelable: true }));

describe("text that is not sent yet", () => {
  it("does not stand in the way when there is none", async () => {
    const close = vi.fn();
    const { user } = show(<Form onClose={close} />);
    expect(pageAsks()).toBe(false);
    await user.click(screen.getByRole("button", { name: "Close" }));
    expect(close).toHaveBeenCalledOnce();
  });

  it("is only thrown away after a question", async () => {
    const close = vi.fn();
    const { user } = show(<Form onClose={close} />);
    await user.type(screen.getByLabelText("Text"), "Lovely park");
    expect(pageAsks()).toBe(true);
    await user.click(screen.getByRole("button", { name: "Close" }));
    expect(close).not.toHaveBeenCalled();
    expect(screen.getByRole("button", { name: "Go back" })).toHaveFocus();
    await user.click(screen.getByRole("button", { name: "Go back" }));
    expect(screen.getByLabelText("Text")).toHaveValue("Lovely park");

    await user.click(screen.getByRole("button", { name: "Close" }));
    await user.click(screen.getByRole("button", { name: "Throw it away" }));
    expect(close).toHaveBeenCalledOnce();
  });

  it("stays when the browser closes the window by itself", async () => {
    const close = vi.fn();
    const { user } = show(<Form onClose={close} />);
    const window = screen.getByRole<HTMLDialogElement>("dialog");
    const force = () => {
      window.close();
      fireEvent(window, new Event("close"));
    };
    await user.type(screen.getByLabelText("Text"), "Lovely park");
    force();
    expect(window.open).toBe(true);
    expect(screen.getByRole("alertdialog")).toBeInTheDocument();
    expect(screen.getByLabelText("Text")).toHaveValue("Lovely park");
    expect(close).not.toHaveBeenCalled();

    await user.click(screen.getByRole("button", { name: "Go back" }));
    await user.clear(screen.getByLabelText("Text"));
    force();
    expect(close).toHaveBeenCalled();
  });
});

it("keeps text that was typed before the page was ready", async () => {
  function Field() {
    const [text, setText] = useState("");
    return (
      <>
        <TextArea label="Text" value={text} onChange={(event) => setText(event.target.value)} />
        <output>{text}</output>
      </>
    );
  }
  const box = document.body.appendChild(document.createElement("div"));
  box.innerHTML = renderToString(<Field />);
  box.querySelector("textarea")!.value = "Typed early";
  const root = await act(async () => hydrateRoot(box, <Field />));
  expect(box.querySelector("textarea")).toHaveValue("Typed early");
  expect(box.querySelector("output")).toHaveTextContent("Typed early");
  await act(async () => root.unmount());
  box.remove();
});

describe("choices that are not sent yet", () => {
  const question = "Your changes are not sent yet.";
  const dialog = () => screen.getByRole("dialog");
  const inside = () => within(dialog());
  const asks = () => screen.queryByRole("alertdialog", { name: question }) !== null;
  /** What the browser does for the Escape key. */
  const escape = () => fireEvent(dialog(), createEvent("cancel", dialog(), { cancelable: true }));
  const pressClose = () => fireEvent.click(inside().getByRole("button", { name: "Close" }));
  const goBack = () => fireEvent.click(screen.getByRole("button", { name: "Go back" }));
  const pick = (group: string, option: string) => fireEvent.click(within(inside().getByRole("radiogroup", { name: group })).getByRole("radio", { name: option }));
  const type = (label: string, value: string) => fireEvent.change(inside().getByLabelText(label), { target: { value } });
  const press = (name: string) => fireEvent.click(screen.getByRole("button", { name }));

  const bazaar = { city_slug: "tehran", neighborhood_slug: "bazaar" };
  const openReview = async (old = false) => {
    const api = signIn("neda");
    const { items } = api.call("GET", "/api/cities/tehran/neighborhoods/bazaar/contents").body as Page<Content>;
    const review = old ? items.find((item) => item.title.startsWith("Lovely after")) : undefined;
    function Page() {
      const [open, setOpen] = useState(true);
      return open && <WriteDialog place={bazaar} review={review} onClose={() => setOpen(false)} onSaved={vi.fn()} />;
    }
    show(<Page />, { me: api.me });
    await screen.findByRole("radiogroup", { name: "Night safety" });
    return api;
  };
  const openCat = async () => {
    const api = signIn("neda");
    show(<MyCats />, { me: api.me });
    fireEvent.click(await screen.findByRole("button", { name: "Change Anar" }));
    await screen.findByLabelText("Its name");
    return api;
  };
  const openBan = async () => {
    const api = signIn("admin");
    show(<Users />, { me: api.me });
    fireEvent.click(await screen.findByRole("button", { name: "Ban Omid" }));
    return api;
  };

  it("asks before stars are lost", async () => {
    await openReview();
    expect(pageAsks()).toBe(false);
    pick("Night safety", "4 out of 5");
    expect(pageAsks()).toBe(true);
    for (const leave of [escape, pressClose]) {
      leave();
      expect(asks()).toBe(true);
      goBack();
      expect(asks()).toBe(false);
      expect(within(inside().getByRole("radiogroup", { name: "Night safety" })).getByRole("radio", { name: "4 out of 5" })).toBeChecked();
    }
    press("Clear Night safety");
    expect(pageAsks()).toBe(false);
    pick("Night safety", "4 out of 5");
    escape();
    press("Throw it away");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(pageAsks()).toBe(false);
  });

  it("compares a review with the one from before", async () => {
    await openReview(true);
    expect(pageAsks()).toBe(false);
    pick("Night safety", "4 out of 5");
    expect(pageAsks()).toBe(true);
    pick("Night safety", "5 out of 5");
    expect(pageAsks()).toBe(false);
    type("Text", "Something else");
    expect(pageAsks()).toBe(true);
  });

  it("asks before a changed cat is lost", async () => {
    await openCat();
    type("Its name", " Anar ");
    expect(pageAsks()).toBe(false);
    const { value: home } = inside().getByLabelText<HTMLSelectElement>("Its neighbourhood");
    const hidden = inside().getByRole("switch");
    const doing = inside().getAllByRole("radio");
    const now = doing.find((radio) => (radio as HTMLInputElement).checked)!;
    const changes: [() => void, () => void][] = [
      [() => type("Its name", "Gol"), () => type("Its name", "Anar")],
      [() => type("Its neighbourhood", "tehran/tajrish"), () => type("Its neighbourhood", home)],
      [() => fireEvent.click(doing.find((radio) => radio !== now)!), () => fireEvent.click(now)],
      [() => fireEvent.click(hidden), () => fireEvent.click(hidden)],
    ];
    for (const [change, undo] of changes) {
      change();
      expect(pageAsks()).toBe(true);
      undo();
      expect(pageAsks()).toBe(false);
    }
    escape();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    press("Change Anar");
    type("Its name", "Gol");
    escape();
    expect(asks()).toBe(true);
    goBack();
    expect(inside().getByLabelText("Its name")).toHaveValue("Gol");
    pressClose();
    press("Throw it away");
    expect(pageAsks()).toBe(false);

    // The next window starts clean.
    press("Add time for Anar");
    fireEvent.click(inside().getAllByRole("radio").at(-1)!);
    escape();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("asks before the reason of a ban is lost", async () => {
    await openBan();
    type("Reason", "  ");
    escape();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    press("Ban Omid");
    type("Reason", "Spam");
    escape();
    expect(asks()).toBe(true);
    goBack();
    expect(inside().getByLabelText("Reason")).toHaveValue("Spam");
  });

  it("does not ask after sending", async () => {
    const windows: [() => Promise<ReturnType<typeof signIn>>, () => void, string][] = [
      [openReview, () => pick("Daytime safety", "3 out of 5"), "Publish"],
      [() => openReview(true), () => type("Text", "Still lovely"), "Save"],
      [openCat, () => type("Its name", "Gol"), "Save"],
      [openBan, () => type("Reason", "Spam"), "Ban"],
    ];
    for (const [open, fill, send] of windows) {
      const { fetch } = await open();
      fill();
      // A refused request keeps the values and the question.
      fetch.mockRejectedValueOnce(new TypeError("down"));
      fireEvent.click(inside().getByRole("button", { name: send }));
      expect(await inside().findByText(/^We cannot reach SafeStep/)).toBeInTheDocument();
      expect(pageAsks()).toBe(true);
      escape();
      expect(asks()).toBe(true);
      goBack();

      fireEvent.click(inside().getByRole("button", { name: send }));
      await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
      expect(asks()).toBe(false);
      // React stops listening a moment after the window is gone.
      await waitFor(() => expect(pageAsks()).toBe(false));
      cleanup();
    }
  });
});
