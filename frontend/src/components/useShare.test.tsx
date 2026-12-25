import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { show } from "@/test/render";
import { useShare } from "./useShare";

function Share() {
  const share = useShare();
  return <button onClick={() => void share("/tehran?place=bazaar", "Bazaar, Tehran")}>Share</button>;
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
