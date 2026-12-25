import { screen, waitFor } from "@testing-library/react";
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
afterEach(() => vi.unstubAllGlobals());

it.each(["neda@example.test", "nobody@example.test"])("says the same for %s", async (email) => {
  connectSampleApi();
  const { user } = show(<EmailLinkForm kind="password/forgot" />);
  await user.type(screen.getByLabelText("Email"), `${email}{Enter}`);
  expect(await screen.findByText(/^If this email has an account/)).toBeInTheDocument();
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
