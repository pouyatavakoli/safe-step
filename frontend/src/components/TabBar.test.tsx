import { screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { person, show } from "@/test/render";
import { TabBar } from "./TabBar";

const path = vi.hoisted(() => ({ now: "/" }));
vi.mock("next/navigation", () => ({ usePathname: () => path.now, useSearchParams: () => new URLSearchParams() }));

describe("bottom bar", () => {
  it("marks the page that is open", () => {
    path.now = "/cities";
    show(<TabBar />);
    expect(screen.getByRole("link", { name: "Cities" })).toHaveAttribute("aria-current", "page");
    expect(screen.getByRole("link", { name: "Map" })).not.toHaveAttribute("aria-current");
  });

  it("offers login to guests and the dashboard to members", () => {
    path.now = "/account/settings";
    const { unmount } = show(<TabBar />);
    expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute("href", "/login");
    unmount();
    show(<TabBar />, { me: person() });
    expect(screen.getByRole("link", { name: "Me" })).toHaveAttribute("aria-current", "page");
  });
});
