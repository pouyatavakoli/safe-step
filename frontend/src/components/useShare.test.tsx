import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { show } from "@/test/render";
import { useShare } from "./useShare";

function Share({ text }: { text?: string }) {
  const share = useShare();
  return <button onClick={() => void share("/tehran?place=bazaar", "Bazaar, Tehran", text)}>Share</button>;
}
const url = `${window.location.origin}/tehran?place=bazaar`;
const withMenu = (share: () => Promise<void>) => Object.defineProperty(navigator, "share", { value: share, configurable: true });
afterEach(() => void Reflect.deleteProperty(navigator, "share"));

it("opens the share menu of the phone", async () => {
  const menu = vi.fn().mockResolvedValue(undefined);
  const user = userEvent.setup();
  withMenu(menu);
  show(<Share />);
  await user.click(screen.getByRole("button"));
  expect(menu).toHaveBeenCalledWith({ title: "Bazaar, Tehran", url });
});

it("gives the text to the share menu", async () => {
  const menu = vi.fn().mockResolvedValue(undefined);
  const user = userEvent.setup();
  withMenu(menu);
  show(<Share text="I like it here." />);
  await user.click(screen.getByRole("button"));
  expect(menu).toHaveBeenCalledWith({ title: "Bazaar, Tehran", text: "I like it here.", url });
});

it("copies the text with the link", async () => {
  const user = userEvent.setup();
  const { unmount } = show(<Share text="I like it here." />);
  await user.click(screen.getByRole("button"));
  expect(await screen.findByText("Link copied")).toBeInTheDocument();
  expect(await navigator.clipboard.readText()).toBe(`I like it here.\n${url}`);
  unmount();
  show(<Share />);
  await user.click(screen.getByRole("button", { name: "Share" }));
  await vi.waitFor(async () => expect(await navigator.clipboard.readText()).toBe(url));
});

it("says nothing when somebody closes the menu", async () => {
  const user = userEvent.setup();
  withMenu(() => Promise.reject(new DOMException("closed", "AbortError")));
  show(<Share />);
  await user.click(screen.getByRole("button"));
  expect(screen.queryByText(url)).not.toBeInTheDocument();
});

it("copies the link where there is no menu", async () => {
  const user = userEvent.setup();
  show(<Share />);
  await user.click(screen.getByRole("button"));
  expect(await screen.findByText("Link copied")).toBeInTheDocument();
  expect(await navigator.clipboard.readText()).toBe(url);
});

it("copies the old way without HTTPS, and shows the link when nothing works", async () => {
  const user = userEvent.setup();
  vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(new TypeError("not allowed"));
  const copy = vi.fn(() => (document.activeElement as HTMLTextAreaElement).value === url);
  Object.defineProperty(document, "execCommand", { value: copy, configurable: true });
  show(<Share />);
  await user.click(screen.getByRole("button"));
  expect(await screen.findByText("Link copied")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Share" })).toHaveFocus();
  copy.mockReturnValue(false);
  await user.click(screen.getByRole("button", { name: "Share" }));
  expect(await screen.findByText(new RegExp("could not copy the link.*place=bazaar"))).toBeInTheDocument();
  Reflect.deleteProperty(document, "execCommand");
  vi.restoreAllMocks();
});
