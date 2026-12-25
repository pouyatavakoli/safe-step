import { render, screen } from "@testing-library/react";
import { renderToString } from "react-dom/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { LocaleProvider } from "@/lib/i18n/client";
import { connectSampleApi } from "@/test/api";
import { show } from "@/test/render";
import { PlaceSearch } from "./PlaceSearch";

const path = vi.hoisted(() => ({ now: "/tehran" }));
vi.mock("next/navigation", () => ({ usePathname: () => path.now }));

let pushState: ReturnType<typeof vi.spyOn>;
beforeEach(() => {
  path.now = "/tehran";
  connectSampleApi();
  pushState = vi.spyOn(window.history, "pushState").mockImplementation(() => {});
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("search", () => {
  it.each([
    ["en", "tajr", "Tajrish"],
    ["fa", "تجريش", "تجریش"],
  ] as const)("finds a place in %s with the keyboard", async (locale, text, name) => {
    const { user } = show(<PlaceSearch />, { locale });
    await user.type(screen.getByRole("combobox"), text);
    expect(screen.getByRole("option", { name: new RegExp(name) })).toHaveAttribute("aria-selected", "true");
    await user.keyboard("{Enter}");
    expect(pushState).toHaveBeenCalledWith(null, "", "/tehran?place=tajrish");
    expect(screen.queryByRole("option")).not.toBeInTheDocument();
  });

  it("marks locked places and opens the one that is clicked", async () => {
    const { user } = show(<PlaceSearch />);
    await user.type(screen.getByRole("combobox"), "punak");
    await user.click((await screen.findAllByRole("option", { name: /Not open yet/ }))[0]!);
    expect(pushState).toHaveBeenCalledWith(null, "", expect.stringMatching(/punak/));
  });

  it("says when nothing matches", async () => {
    const { user } = show(<PlaceSearch />);
    await user.type(screen.getByRole("combobox"), "zzz");
    expect(screen.getByText("No neighbourhood has this name.")).toBeInTheDocument();
  });

  it("picks up what somebody typed before the page was ready", async () => {
    const page = (
      <LocaleProvider locale="en">
        <PlaceSearch />
      </LocaleProvider>
    );
    const container = document.body.appendChild(document.createElement("div"));
    container.innerHTML = renderToString(page);
    const field = container.querySelector("input")!;
    field.value = "tajr";
    field.focus();
    render(page, { container, hydrate: true });
    expect(await screen.findByRole("option", { name: /Tajrish/ })).toBeInTheDocument();
  });

  it("stays off other pages", () => {
    path.now = "/cities";
    show(<PlaceSearch />);
    expect(screen.queryByRole("combobox")).not.toBeInTheDocument();
  });
});
