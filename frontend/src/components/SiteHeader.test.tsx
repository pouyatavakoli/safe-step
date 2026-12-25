import { screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { adminWith, person, show } from "@/test/render";
import { SiteHeader } from "./SiteHeader";

vi.mock("next/navigation", () => ({ usePathname: () => "/", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));

const openMenu = (user: ReturnType<typeof show>["user"]) => user.click(screen.getByRole("button", { name: "Menu" }));

describe("site header", () => {
  it("offers login and sign up to guests", () => {
    show(<SiteHeader />);
    expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute("href", "/login");
    expect(screen.getByRole("link", { name: "Sign up" })).toHaveAttribute("href", "/register");
  });

  it("gives a user their own pages but no admin link", async () => {
    const { user } = show(<SiteHeader />, { me: person() });
    expect(screen.queryByRole("link", { name: "Log in" })).not.toBeInTheDocument();
    await openMenu(user);
    expect(screen.getByRole("link", { name: "My dashboard" })).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Admin" })).not.toBeInTheDocument();
  });

  it("shows the admin link to admins", async () => {
    const { user } = show(<SiteHeader />, { me: adminWith() });
    await openMenu(user);
    expect(screen.getByRole("link", { name: "Admin" })).toHaveAttribute("href", "/admin");
  });

  it("closes the menu with Escape and with a click outside", async () => {
    const { user } = show(<SiteHeader />, { me: person() });
    await openMenu(user);
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("link", { name: "Settings" })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Menu" })).toHaveFocus();
    await openMenu(user);
    await user.click(document.body);
    expect(screen.queryByRole("link", { name: "Settings" })).not.toBeInTheDocument();
  });

  it("speaks Persian", () => {
    show(<SiteHeader />, { locale: "fa" });
    expect(screen.getByRole("link", { name: "نقشه" })).toBeInTheDocument();
  });
});
