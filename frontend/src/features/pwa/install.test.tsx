import { act, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { show } from "@/test/render";
import { InstallCard, InstallItem } from "./InstallCard";
import { Pwa } from "./Pwa";

const agent = (value: string) => vi.spyOn(window.navigator, "userAgent", "get").mockReturnValue(value);
beforeEach(() => {
  localStorage.clear();
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => {}, removeEventListener: () => {} }));
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  vi.useRealTimers();
});

const page = () =>
  show(
    <>
      <Pwa />
      <InstallCard />
      <InstallItem />
    </>,
  );
const offer = () => {
  const event = Object.assign(new Event("beforeinstallprompt", { cancelable: true }), { prompt: vi.fn(async () => ({ outcome: "accepted" as const })) });
  act(() => void window.dispatchEvent(event));
  return event;
};
const card = () => screen.queryByRole("region", { name: "Install SafeStep" });

describe("installing", () => {
  it("offers nothing in a browser that cannot install", () => {
    page();
    expect(screen.queryByText("Install SafeStep")).not.toBeInTheDocument();
  });

  it("opens the window of the browser, once", async () => {
    const { user } = page();
    const event = offer();
    expect(event.defaultPrevented).toBe(true);
    await user.click(within(card()!).getByRole("button", { name: "Install SafeStep" }));
    expect(event.prompt).toHaveBeenCalledOnce();
    expect(card()).not.toBeInTheDocument();
    act(() => void window.dispatchEvent(new Event("appinstalled")));
    expect(screen.getByText("SafeStep is on your home screen.")).toBeInTheDocument();
  });

  it("stays away for 30 days after somebody closes it, but not in the menu", async () => {
    const { user, unmount } = page();
    offer();
    await user.click(within(card()!).getByRole("button", { name: "Close" }));
    expect(card()).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Install SafeStep" })).toBeInTheDocument();
    unmount();

    vi.useFakeTimers({ now: Date.now() + 29 * 86_400_000, toFake: ["Date"] });
    const later = page();
    offer();
    expect(card()).not.toBeInTheDocument();
    later.unmount();
    vi.setSystemTime(Date.now() + 2 * 86_400_000);
    page();
    offer();
    expect(card()).toBeInTheDocument();
  });

  it("explains the steps on an iPhone, and not inside the installed app", async () => {
    agent("Mozilla/5.0 (iPhone; CPU iPhone OS 26_0 like Mac OS X)");
    const { user, unmount } = page();
    await user.click(within(card()!).getByRole("button", { name: "Install SafeStep" }));
    expect(within(screen.getByRole("dialog", { name: "Put SafeStep on your home screen" })).getAllByRole("listitem")).toHaveLength(3);
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    unmount();

    vi.stubGlobal("matchMedia", (query: string) => ({ matches: query.includes("standalone"), media: query, addEventListener: () => {}, removeEventListener: () => {} }));
    page();
    expect(card()).not.toBeInTheDocument();
  });
});
