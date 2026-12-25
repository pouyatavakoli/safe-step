import { fireEvent, screen } from "@testing-library/react";
import { useState } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { canGoBack, forget, visit } from "@/lib/trail";
import { show } from "@/test/render";
import { BackButton } from "./BackButton";
import { Dialog } from "./Dialog";
import { Sheet } from "./Sheet";
import { around, Steps } from "./Steps";

const router = vi.hoisted(() => ({ back: vi.fn(), push: vi.fn() }));
vi.mock("next/navigation", () => ({ useRouter: () => router }));
beforeEach(() => {
  forget();
  router.back.mockReset();
});

describe("back button", () => {
  it("leads people from outside to the page above", () => {
    visit("/posts/1");
    show(<BackButton to="/tehran?place=bazaar" />);
    const link = screen.getByRole("link", { name: "Back" });
    expect(link).toHaveAttribute("href", "/tehran?place=bazaar");
    fireEvent.click(link);
    expect(router.back).not.toHaveBeenCalled();
  });

  it("goes to the last page of the site", () => {
    visit("/tehran");
    visit("/posts/1");
    show(<BackButton to="/" />);
    fireEvent.click(screen.getByRole("link", { name: "Back" }));
    expect(router.back).toHaveBeenCalledOnce();
  });

  it("does not return to a page that is done, or go round in circles", () => {
    visit("/login");
    visit("/account/settings");
    expect(canGoBack()).toBe(false);
    forget();
    visit("/cats");
    visit("/cats/friends");
    visit("/cats");
    expect(canGoBack()).toBe(false);
  });
});

describe("previous and next", () => {
  it("goes round a list, and stays away from a list of one", () => {
    expect(around([1, 2, 3], 0)).toEqual([3, 2]);
    expect(around([1, 2, 3], 2)).toEqual([2, 1]);
    expect(around([1], 0)).toBeNull();
    expect(around([1, 2], -1)).toBeNull();
  });

  it("names where it goes, and mirrors its arrows", async () => {
    const go = vi.fn();
    const { user, container } = show(<Steps previous={null} next={{ name: "Tajrish", go }} />);
    expect(screen.getByRole("button", { name: "Previous" })).toBeDisabled();
    await user.click(screen.getByRole("button", { name: "Next: Tajrish" }));
    expect(go).toHaveBeenCalledOnce();
    expect(container.querySelectorAll("svg.rtl\\:-scale-x-100")).toHaveLength(2);
  });
});

it("gives the focus back to the button that opened a sheet", async () => {
  function Example() {
    const [open, setOpen] = useState(false);
    return (
      <>
        <button onClick={() => setOpen(true)}>Open</button>
        {open && (
          <Sheet label="Bazaar" header={<button>Inside</button>} onClose={() => setOpen(false)}>
            Text
          </Sheet>
        )}
      </>
    );
  }
  const { user } = show(<Example />);
  await user.click(screen.getByRole("button", { name: "Open" }));
  await user.click(screen.getByRole("button", { name: "Inside" }));
  await user.keyboard("{Escape}");
  expect(screen.queryByRole("region")).not.toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Open" })).toHaveFocus();
});

it("closes a dialog with Escape", () => {
  const close = vi.fn();
  show(<Dialog title="Rate" onClose={close}>…</Dialog>);
  fireEvent(screen.getByRole("dialog"), new Event("cancel", { cancelable: true }));
  expect(close).toHaveBeenCalledOnce();
});
