import "@testing-library/jest-dom/vitest";
import { cleanup, configure } from "@testing-library/react";
import { afterEach } from "vitest";
import { loadCity } from "@/features/cities/cities";

afterEach(cleanup);

// Tests draw at once and cannot wait for the shapes of a city the way a page does.
await loadCity("tehran");

// The map is large, and drawing it on a busy computer can take more than the usual second.
configure({ asyncUtilTimeout: 4000 });

// The test DOM does not have modal dialogs yet.
HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
  this.open = true;
};
HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) {
  this.open = false;
};

// The test DOM has no layout, so every measured element gets the same size.
globalThis.ResizeObserver ??= class {
  constructor(private readonly tell: ResizeObserverCallback) {}
  observe(target: Element) {
    this.tell([{ target, contentRect: { width: 1000, height: 700 } } as unknown as ResizeObserverEntry], this as unknown as ResizeObserver);
  }
  unobserve() {}
  disconnect() {}
};
