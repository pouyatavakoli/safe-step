import { fireEvent, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { show } from "@/test/render";
import { halfSheet, restingPlace, Sheet } from "./Sheet";

afterEach(() => vi.restoreAllMocks());

function open() {
  const onClose = vi.fn();
  vi.spyOn(HTMLElement.prototype, "clientHeight", "get").mockReturnValue(1000);
  const view = show(
    <Sheet label="Bazaar" header={<h2>Bazaar</h2>} onClose={onClose}>
      Text
    </Sheet>,
  );
  const sheet = screen.getByRole("region", { name: "Bazaar" });
  sheet.style.position = "absolute";
  return { ...view, onClose, sheet };
}

/** Drags slowly, so only the distance counts. */
function drag(by: number) {
  const target = screen.getByRole("heading", { name: "Bazaar" });
  fireEvent.pointerDown(target, { pointerId: 1, clientY: 500 });
  fireEvent.pointerMove(target, { pointerId: 1, clientY: 500 + by });
  fireEvent.pointerCancel(target, { pointerId: 1, clientY: 500 + by });
}

describe("sheet", () => {
  it("rests at the nearest place, and a quick flick goes further", () => {
    expect(restingPlace(halfSheet, 0)).toBe("half");
    expect(restingPlace(0.8, 0)).toBe("full");
    expect(restingPlace(0.2, 0)).toBe("closed");
    expect(restingPlace(halfSheet, 2)).toBe("full");
    expect(restingPlace(halfSheet, -2)).toBe("closed");
  });

  it("closes when it is dragged down", () => {
    const { onClose } = open();
    drag(350);
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("grows when it is dragged up, and stays for a small move", () => {
    const { onClose, sheet } = open();
    drag(-300);
    expect(sheet).toHaveClass("is-full");
    drag(3);
    expect(sheet).toHaveClass("is-full");
    expect(onClose).not.toHaveBeenCalled();
  });

  it("works without dragging", async () => {
    const { user, onClose, sheet } = open();
    await user.click(screen.getByRole("button", { name: "Make this panel larger" }));
    expect(sheet).toHaveClass("is-full");
    await user.click(screen.getByRole("button", { name: "Make this panel smaller" }));
    expect(sheet).not.toHaveClass("is-full");
    await user.keyboard("{Escape}");
    expect(onClose).toHaveBeenCalledOnce();
  });
});
