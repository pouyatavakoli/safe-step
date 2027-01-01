import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { LoginForm } from "@/features/auth/LoginForm";
import { WriteDialog } from "@/features/content/WriteDialog";
import type { Content, Page } from "@/lib/types";
import { samplePassword } from "@/sample/data";
import { signIn, connectSampleApi } from "@/test/api";
import { show } from "@/test/render";

const router = vi.hoisted(() => ({ push: vi.fn(), refresh: vi.fn() }));
vi.mock("next/navigation", () => ({ usePathname: () => "/tehran", useRouter: () => router, useSearchParams: () => new URLSearchParams() }));

beforeEach(() => vi.clearAllMocks());
afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

const ended = "Your login has ended. Log in again, then come back and send this.";
const place = { city_slug: "tehran", neighborhood_slug: "bazaar" };
type Call = ReturnType<typeof signIn>["call"];
const logIn = (call: Call, name: string) => call("POST", "/api/auth/login", { email: `${name}@example.test`, password: samplePassword });
const comeBack = (state: DocumentVisibilityState = "visible") => {
  vi.spyOn(document, "visibilityState", "get").mockReturnValue(state);
  fireEvent(document, new Event("visibilitychange"));
};

/** Neda wrote a text, and her session ended in another tab before she pressed the button. */
async function sendTooLate(locale: "en" | "fa" = "en") {
  const { me, call, fetch } = signIn("neda");
  const [onClose, onSaved] = [vi.fn(), vi.fn()];
  const { user } = show(<WriteDialog place={place} onClose={onClose} onSaved={onSaved} />, { me, locale });
  await user.type(screen.getByLabelText(locale === "en" ? "Text" : "متن"), "Quiet in the morning");
  call("POST", "/api/auth/logout");
  const publish = () => user.click(screen.getByRole("button", { name: locale === "en" ? "Publish" : "انتشار" }));
  await publish();
  const alert = await screen.findByRole("alert");
  return { user, call, fetch, publish, alert, onClose, onSaved };
}

it("offers login when the session has ended", async () => {
  const { alert, onClose } = await sendTooLate();
  expect(alert).toHaveTextContent(ended);
  const link = within(alert).getByRole("link", { name: "Log in in a new tab" });
  expect(link).toHaveAttribute("href", "/login");
  expect(link).toHaveAttribute("target", "_blank");
  expect(link).toHaveAttribute("rel", "noopener");
  expect(onClose).not.toHaveBeenCalled();
});

it("offers it in Persian too", async () => {
  const { alert } = await sendTooLate("fa");
  expect(alert).toHaveTextContent("مدت ورود شما تمام شده است. دوباره وارد شوید، بعد برگردید و این را بفرستید.");
  expect(within(alert).getByRole("link", { name: "ورود در برگهٔ تازه" })).toHaveAttribute("href", "/login");
});

it("keeps the text and sends it after login", async () => {
  const { call, fetch, publish, onSaved } = await sendTooLate();
  expect(screen.getByLabelText("Text")).toHaveValue("Quiet in the morning");
  const sent = () => fetch.mock.calls.filter(([, init]) => init?.method === "POST").length;
  logIn(call, "mina");
  comeBack();
  await waitFor(() => expect(router.refresh).toHaveBeenCalled());
  // Nothing is sent by itself.
  expect(sent()).toBe(1);
  await publish();
  await waitFor(() => expect(onSaved).toHaveBeenCalledOnce());
  expect(sent()).toBe(2);
  const [newest] = (call("GET", "/api/cities/tehran/neighborhoods/bazaar/contents?sort=new").body as Page<Content>).items;
  // Whoever is logged in now is the writer.
  expect(newest).toMatchObject({ body: "Quiet in the morning", author: { display_name: "Mina" } });
});

it("keeps the text when the tab is visible again", async () => {
  const { call } = await sendTooLate();
  logIn(call, "neda");
  comeBack("hidden");
  expect(router.refresh).not.toHaveBeenCalled();
  comeBack();
  await waitFor(() => expect(router.refresh).toHaveBeenCalledOnce());
  expect(screen.getByRole("dialog")).toBeInTheDocument();
  expect(screen.getByLabelText("Text")).toHaveValue("Quiet in the morning");
});

it("does not read the page again while nobody is logged in", async () => {
  const { fetch } = await sendTooLate();
  comeBack();
  await waitFor(() => expect(fetch).toHaveBeenLastCalledWith("/api/me", expect.anything()));
  await fetch.mock.results.at(-1)!.value;
  await new Promise((done) => setTimeout(done));
  expect(router.refresh).not.toHaveBeenCalled();
});

it("does not read the page again without this message", async () => {
  const { me } = signIn("neda");
  const { user } = show(<WriteDialog place={place} onClose={vi.fn()} onSaved={vi.fn()} />, { me });
  vi.stubGlobal("fetch", vi.fn(async () => new Response("{}", { status: 500 })));
  await user.type(screen.getByLabelText("Text"), "Quiet in the morning");
  await user.click(screen.getByRole("button", { name: "Publish" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("Something went wrong on our side.");
  comeBack();
  expect(router.refresh).not.toHaveBeenCalled();
  expect(vi.mocked(fetch).mock.calls.filter(([path]) => path !== "/api/aspects")).toHaveLength(1);
});

it("does not change the message for a wrong password", async () => {
  connectSampleApi();
  const { user } = show(<LoginForm next="/" />);
  await user.type(screen.getByLabelText("Email"), "neda@example.test");
  await user.type(screen.getByLabelText("Password"), "something-else{Enter}");
  const alert = await screen.findByRole("alert");
  expect(alert).toHaveTextContent("The email or password is not right.");
  expect(alert).not.toHaveTextContent(ended);
  expect(screen.queryByRole("link", { name: "Log in in a new tab" })).not.toBeInTheDocument();
});
