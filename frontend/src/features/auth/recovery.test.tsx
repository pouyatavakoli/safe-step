import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { sampleToken } from "@/sample/data";
import { connectSampleApi } from "@/test/api";
import { person, show } from "@/test/render";
import { EmailLinkForm } from "./EmailLinkForm";
import { EmailStatus } from "./EmailStatus";
import { LoginForm } from "./LoginForm";
import { ResetForm } from "./ResetForm";
import { VerifyForm } from "./VerifyForm";

const router = vi.hoisted(() => ({ push: vi.fn(), refresh: vi.fn() }));
vi.mock("next/navigation", () => ({ useRouter: () => router, useSearchParams: () => new URLSearchParams() }));

beforeEach(() => vi.clearAllMocks());
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it.each(["neda@example.test", "nobody@example.test"])("says the same for %s", async (email) => {
  connectSampleApi();
  const { user } = show(<EmailLinkForm kind="password/forgot" />);
  await user.type(screen.getByLabelText("Email"), `${email}{Enter}`);
  expect(await screen.findByText(/^If this email has an account/)).toBeInTheDocument();
});

describe("after sending a link", () => {
  const linkSent = /^If this email has an account/;
  const sendTo = (email: string) => {
    fireEvent.change(screen.getByLabelText("Email"), { target: { value: email } });
    fireEvent.click(screen.getByRole("button", { name: "Send the link" }));
  };
  const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

  it("shows where the link was sent", async () => {
    connectSampleApi();
    const pages = ["neda@example.test", "nobody@example.test"].map(async (email) => {
      const { container, unmount } = show(<EmailLinkForm kind="password/forgot" />);
      const page = within(container);
      fireEvent.change(page.getByLabelText("Email"), { target: { value: ` ${email} ` } });
      fireEvent.click(page.getByRole("button", { name: "Send the link" }));
      expect((await page.findByText(linkSent)).closest("[role=status]")).toHaveTextContent(`Sent to ${email}`);
      expect(page.getByText(email)).toHaveAttribute("dir", "ltr");
      const html = container.innerHTML.replace(email, "");
      unmount();
      return html;
    });
    const [known, unknown] = await Promise.all(pages);
    expect(known).toBe(unknown);
  });

  it("sends the link again after a minute", async () => {
    vi.useFakeTimers();
    const { fetch } = connectSampleApi();
    show(<EmailLinkForm kind="email/resend" />);
    sendTo("sara@example.test");
    await pass(0);
    const button = () => screen.getByRole("button", { name: /^Send again/ });
    expect(button()).toHaveTextContent("Send again in 60 seconds");
    // Nothing around the button tells a screen reader about every second.
    expect(button().closest("[role=status], [role=alert], [aria-live]")).toBeNull();
    await pass(59_000);
    expect(button()).toBeDisabled();
    expect(button()).toHaveTextContent("Send again in 1 seconds");
    await pass(1000);
    expect(button()).toBeEnabled();
    expect(button()).toHaveTextContent(/^Send again$/);

    fireEvent.click(button());
    await pass(0);
    expect(fetch).toHaveBeenCalledTimes(2);
    expect(fetch.mock.calls[1]).toEqual(fetch.mock.calls[0]);
    expect(button()).toBeDisabled();

    // A page in the background gets few ticks, so only the clock counts.
    vi.setSystemTime(Date.now() + 60_000);
    await pass(1000);
    expect(button()).toBeEnabled();
  });

  it("lets people correct their address", async () => {
    const { fetch } = connectSampleApi();
    const { user } = show(<EmailLinkForm kind="password/forgot" />);
    await user.type(screen.getByLabelText("Email"), "neda@exmple.test{Enter}");
    await user.click(await screen.findByRole("button", { name: "Use another address" }));
    const field = screen.getByLabelText("Email");
    expect(field).toHaveValue("neda@exmple.test");
    expect(field).toHaveFocus();
    await user.clear(field);
    await user.type(field, "neda@example.test{Enter}");
    expect((await screen.findByText(linkSent)).closest("[role=status]")).toHaveTextContent("Sent to neda@example.test");
    expect(fetch).toHaveBeenLastCalledWith("/api/auth/password/forgot", expect.objectContaining({ body: '{"email":"neda@example.test"}' }));
  });

  it("keeps the address when there were too many attempts", async () => {
    vi.useFakeTimers();
    const { fetch } = connectSampleApi();
    show(<EmailLinkForm kind="password/forgot" />);
    sendTo("neda@example.test");
    await pass(0);
    await pass(60_000);
    fetch.mockResolvedValue(Response.json({ error: { code: "too_many_attempts", message: "" } }, { status: 429, headers: { "Retry-After": "120" } }));
    fireEvent.click(screen.getByRole("button", { name: "Send again" }));
    await pass(0);
    expect(screen.getByRole("alert")).toHaveTextContent("Too many attempts. Try again in 2 min.");
    expect(screen.getByText(linkSent).closest("[role=status]")).toHaveTextContent("Sent to neda@example.test");
    expect(screen.getByRole("button", { name: /^Send again/ })).toBeDisabled();
  });

  it("does not wait after a request that never arrived", async () => {
    vi.useFakeTimers();
    const { fetch } = connectSampleApi();
    show(<EmailLinkForm kind="password/forgot" />);
    sendTo("neda@example.test");
    await pass(0);
    await pass(60_000);
    fetch.mockRejectedValue(new TypeError("down"));
    fireEvent.click(screen.getByRole("button", { name: "Send again" }));
    await pass(0);
    expect(screen.getByRole("alert")).toHaveTextContent("cannot reach SafeStep");
    expect(screen.getByRole("button", { name: "Send again" })).toBeEnabled();
  });
});

describe("reset", () => {
  it("saves the password, then goes to login", async () => {
    connectSampleApi();
    window.history.replaceState(null, "", `/reset-password?token=${sampleToken}`);
    const { user } = show(<ResetForm token={sampleToken} />);
    expect(window.location.search).toBe("");
    await user.type(screen.getByLabelText("New password"), "a-new-password{Enter}");
    await waitFor(() => expect(router.push).toHaveBeenCalledWith("/login"));
  });

  it("explains an expired link and offers a new one", async () => {
    connectSampleApi();
    const { user } = show(<ResetForm token="old" />);
    await user.type(screen.getByLabelText("New password"), "a-new-password{Enter}");
    expect(await screen.findByRole("alert")).toHaveTextContent("not valid, or it has expired");
    expect(screen.getByRole("link", { name: "Get a new link" })).toHaveAttribute("href", "/forgot-password");
  });
});

describe("verify", () => {
  it("uses the token only after the button is pressed", async () => {
    const { fetch } = connectSampleApi();
    const { user } = show(<VerifyForm token={sampleToken} />);
    expect(fetch).not.toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: "Verify my email" }));
    expect(await screen.findByText(/^Your email is verified/)).toBeInTheDocument();
  });

  it("offers login after verifying as a guest", async () => {
    connectSampleApi();
    for (const [me, name, href] of [[null, "Log in", "/login"], [person(), "My dashboard", "/account"]] as const) {
      const { user, unmount } = show(<VerifyForm token={sampleToken} />, { me });
      await user.click(screen.getByRole("button", { name: "Verify my email" }));
      await screen.findByText(/^Your email is verified/);
      const links = screen.getAllByRole("link");
      expect(links.map((link) => [link.textContent, link.getAttribute("href")])).toEqual([[name, href], ["Go to the map", "/"]]);
      unmount();
    }
  });

  it("offers a new link when this one is old", async () => {
    connectSampleApi();
    const { user } = show(<VerifyForm token="old" />);
    await user.click(screen.getByRole("button", { name: "Verify my email" }));
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Send the link" })).toBeInTheDocument();
  });
});

it("lets an unverified user ask for the link again at login", async () => {
  const fetch = vi.fn(async (path: string) =>
    path.endsWith("/login") ? Response.json({ error: { code: "email_not_verified", message: "" } }, { status: 403 }) : new Response(null, { status: 202 }),
  );
  vi.stubGlobal("fetch", fetch);
  const { user } = show(<LoginForm next="/" />);
  await user.type(screen.getByLabelText("Email"), "sara@example.test");
  await user.type(screen.getByLabelText("Password"), "walk-safely-1{Enter}");
  expect(await screen.findByRole("alert")).toHaveTextContent("verify your email before");
  await user.click(screen.getByRole("button", { name: "Send the link again" }));
  expect(fetch).toHaveBeenLastCalledWith("/api/auth/email/resend", expect.objectContaining({ body: '{"email":"sara@example.test"}' }));
});

it("shows the email status on the account page", () => {
  const { rerender } = show(<EmailStatus />, { me: person({ is_verified: false }) });
  expect(screen.getByText("Email not verified")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Send the link again" })).toBeInTheDocument();
  rerender(<></>);
  show(<EmailStatus />, { me: person() });
  expect(screen.getByText("Email verified")).toBeInTheDocument();
});
