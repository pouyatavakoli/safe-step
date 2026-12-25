import { screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { samplePassword } from "@/sample/data";
import { connectSampleApi } from "@/test/api";
import { show } from "@/test/render";
import { LoginForm } from "./LoginForm";
import { RegisterForm } from "./RegisterForm";

const router = vi.hoisted(() => ({ push: vi.fn(), refresh: vi.fn() }));
vi.mock("next/navigation", () => ({ useRouter: () => router, useSearchParams: () => new URLSearchParams() }));

beforeEach(() => vi.clearAllMocks());
afterEach(() => vi.unstubAllGlobals());

const sent = (fetch: ReturnType<typeof connectSampleApi>["fetch"]) => JSON.parse(fetch.mock.calls[0]![1]!.body as string);

describe("login form", () => {
  async function fill(user: ReturnType<typeof show>["user"], email: string, password: string) {
    await user.type(screen.getByLabelText("Email"), email);
    await user.type(screen.getByLabelText("Password"), password);
  }

  it("logs in with the keyboard and goes to the next page", async () => {
    const { fetch } = connectSampleApi();
    const { user } = show(<LoginForm next="/account" />);
    await fill(user, "neda@example.test", `${samplePassword}{Enter}`);
    await waitFor(() => expect(router.push).toHaveBeenCalledWith("/account"));
    expect(router.refresh).toHaveBeenCalled();
    expect(sent(fetch)).toEqual({ email: "neda@example.test", password: samplePassword, stay_signed_in: false });
  });

  it("shows the password on request, and hides it again", async () => {
    connectSampleApi();
    const { user } = show(<LoginForm next="/" />);
    await fill(user, "neda@example.test", "walk");
    const [field, eye] = [screen.getByLabelText("Password"), screen.getByRole("button", { name: "Show password" })];
    expect(field).toHaveAttribute("type", "password");
    await user.click(eye);
    expect(field).toHaveAttribute("type", "text");
    expect(eye).toHaveAttribute("aria-pressed", "true");
    // The field keeps the focus, so typing goes on.
    await user.keyboard("-safely");
    expect(field).toHaveValue("walk-safely");
    await user.click(eye);
    expect(field).toHaveAttribute("type", "password");
  });

  it("sends stay_signed_in when it is ticked", async () => {
    const { fetch } = connectSampleApi();
    const { user } = show(<LoginForm next="/" />);
    await user.click(screen.getByRole("checkbox", { name: "Stay signed in for 30 days" }));
    await fill(user, "neda@example.test", `${samplePassword}{Enter}`);
    await waitFor(() => expect(router.push).toHaveBeenCalled());
    expect(sent(fetch).stay_signed_in).toBe(true);
  });

  it("says when the password is wrong", async () => {
    connectSampleApi();
    const { user } = show(<LoginForm next="/" />);
    await fill(user, "neda@example.test", "something-else{Enter}");
    expect(await screen.findByRole("alert")).toHaveTextContent("The email or password is not right.");
    expect(router.push).not.toHaveBeenCalled();
  });

  it("says when to try again after too many attempts", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => new Response("{}", { status: 429, headers: { "Retry-After": "300" } })));
    const { user } = show(<LoginForm next="/" />);
    await fill(user, "neda@example.test", "something-else{Enter}");
    expect(await screen.findByRole("alert")).toHaveTextContent("Try again in 5 min.");
  });

  it("asks for both fields before sending", async () => {
    const { fetch } = connectSampleApi();
    const { user } = show(<LoginForm next="/" />);
    await user.click(screen.getByRole("button", { name: "Log in" }));
    expect(screen.getByLabelText("Email")).toBeInvalid();
    expect(screen.getByLabelText("Password")).toBeInvalid();
    expect(fetch).not.toHaveBeenCalled();
  });
});

describe("register form", () => {
  async function fill(user: ReturnType<typeof show>["user"], email: string, password = "long-enough") {
    await user.type(screen.getByLabelText("Display name"), "Leila");
    await user.type(screen.getByLabelText("Email"), email);
    await user.type(screen.getByLabelText("Password"), `${password}{Enter}`);
  }

  it("creates an account", async () => {
    connectSampleApi();
    const { user } = show(<RegisterForm next="/" />);
    await fill(user, "leila@example.test");
    await waitFor(() => expect(router.push).toHaveBeenCalledWith("/"));
  });

  it("refuses a short password without sending it", async () => {
    const { fetch } = connectSampleApi();
    const { user } = show(<RegisterForm next="/" />);
    await fill(user, "leila@example.test", "short");
    expect(screen.getByLabelText("Password")).toBeInvalid();
    expect(fetch).not.toHaveBeenCalled();
  });

  it("offers login and reset when the email is in use", async () => {
    connectSampleApi();
    const { user } = show(<RegisterForm next="/account" />);
    await fill(user, "neda@example.test");
    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("This email is already in use.");
    expect(screen.getByRole("link", { name: "Reset the password" })).toHaveAttribute("href", "/forgot-password");
    expect(alert.querySelector('a[href="/login?next=%2Faccount"]')).toBeInTheDocument();
  });
});
