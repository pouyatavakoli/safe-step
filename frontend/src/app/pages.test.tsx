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
vi.mock("@/lib/auth", async () => {
  const { redirect } = await import("next/navigation");
  const { loginPath } = await import("@/lib/access");
  const getMe = vi.fn();
  return { getMe, requireUser: async (path: string) => (await getMe()) ?? redirect(loginPath(path)) };
});

const visit = vi.mocked(getMe);
beforeEach(() => visit.mockReset());

describe("protected pages", () => {
  it("sends guests to login", async () => {
    visit.mockResolvedValue(null);
    await expect(AccountPage({ params: Promise.resolve({}), searchParams: Promise.resolve({}) })).rejects.toThrow("redirect /login?next=%2Faccount");
    await expect(AdminLayout({ children: "secret" })).rejects.toThrow("redirect /login?next=%2Fadmin");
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
