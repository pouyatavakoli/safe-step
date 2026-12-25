import { screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { getMe } from "@/lib/auth";
import { adminWith, person, show } from "@/test/render";
import AccountPage from "./(site)/account/page";
import AdminLayout from "./admin/layout";

vi.mock("next/headers", () => ({ cookies: async () => ({ get: () => undefined }), headers: async () => new Headers() }));
vi.mock("next/navigation", () => ({
  redirect: (path: string) => {
    throw new Error(`redirect ${path}`);
  },
  usePathname: () => "/admin",
  useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }),
  useSearchParams: () => new URLSearchParams(),
}));
vi.mock("@/lib/auth", () => ({ getMe: vi.fn() }));

const visit = vi.mocked(getMe);
beforeEach(() => visit.mockReset());

describe("protected pages", () => {
  it("ask guests to log in, without a jump", async () => {
    visit.mockResolvedValue(null);
    show(await AccountPage({ params: Promise.resolve({}), searchParams: Promise.resolve({}) }));
    expect(screen.getByRole("heading", { name: "Log in to see this page" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute("href", "/login?next=%2Fadmin");
  });

  it("show guests nothing of the admin area", async () => {
    visit.mockResolvedValue(null);
    show(await AdminLayout({ children: "secret" }));
    expect(screen.getByRole("heading", { name: "Log in to see this page" })).toBeInTheDocument();
    expect(screen.queryByText("secret")).not.toBeInTheDocument();
  });

  it("shows ordinary users that they have no access to admin", async () => {
    visit.mockResolvedValue(person());
    show(await AdminLayout({ children: "secret" }), { me: person() });
    expect(screen.getByRole("heading", { name: "This page is for admins" })).toBeInTheDocument();
    expect(screen.queryByText("secret")).not.toBeInTheDocument();
  });

  it.each([adminWith(), { ...adminWith(), role: "owner" as const }])("lets $role in", async (me) => {
    visit.mockResolvedValue(me);
    show(await AdminLayout({ children: "secret" }), { me });
    expect(screen.getByText("secret")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Back to the site" })).toHaveAttribute("href", "/");
  });
});
