import { render, screen, within } from "@testing-library/react";
import { renderToString } from "react-dom/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { LocaleProvider } from "@/lib/i18n/client";
import { connectSampleApi } from "@/test/api";
import { show } from "@/test/render";
import { SiteSearch } from "./SiteSearch";

const path = vi.hoisted(() => ({ now: "/tehran" }));
const push = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ usePathname: () => path.now, useRouter: () => ({ push }) }));

let pushState: ReturnType<typeof vi.spyOn>;
beforeEach(() => {
  path.now = "/tehran";
  localStorage.clear();
  push.mockReset();
  connectSampleApi();
  pushState = vi.spyOn(window.history, "pushState").mockImplementation(() => {});
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const field = () => screen.getByRole("combobox");
const group = (name: string) => within(screen.getByRole("group", { name }));

describe("site search", () => {
  it.each([
    ["en", "tajr", "Tajrish"],
    ["fa", "تجريش", "تجریش"],
  ] as const)("finds a place in %s with the keyboard", async (locale, text, name) => {
    const { user } = show(<SiteSearch />, { locale });
    await user.type(field(), text);
    expect(screen.getByRole("option", { name: new RegExp(name) })).toHaveAttribute("aria-selected", "true");
    await user.keyboard("{Enter}");
    expect(pushState).toHaveBeenCalledWith(null, "", "/tehran?place=tajrish");
    expect(screen.queryByRole("option")).not.toBeInTheDocument();
  });

  it("finds places in other cities, from any page", async () => {
    path.now = "/help";
    const { user } = show(<SiteSearch />);
    await user.type(field(), "hafezieh");
    await user.click(screen.getByRole("option", { name: /Hafezieh.*Shiraz/ }));
    expect(push).toHaveBeenCalledWith("/shiraz?place=hafezieh");
  });

  it("understands a place and its city together", async () => {
    const { user } = show(<SiteSearch />);
    await user.type(field(), "ganjnameh hamedan");
    expect(await screen.findByRole("option", { name: /Ganjnameh.*Hamedan/ })).toBeInTheDocument();
  });

  it("finds cities, open or not", async () => {
    const { user } = show(<SiteSearch />);
    await user.type(field(), "isf");
    expect(await group("Cities").findByRole("option", { name: /Isfahan.*Not open yet/ })).toBeInTheDocument();
    await user.clear(field());
    await user.type(field(), "shiraz{Enter}");
    expect(push).toHaveBeenCalledWith("/shiraz");
  });

  it("finds cats by their name and by their person", async () => {
    const { user } = show(<SiteSearch />);
    await user.type(field(), "anar");
    const cat = await within(await screen.findByRole("group", { name: "Cats" })).findByRole("option", { name: /^Anar/ });
    await user.clear(field());
    await user.type(field(), "neda");
    expect(await within(await screen.findByRole("group", { name: "Cats" })).findByRole("option", { name: /^Anar/ })).toBeInTheDocument();
    expect(cat).not.toBeInTheDocument();
  });

  it("marks locked places, and leads to all matches when there are many", async () => {
    const { user } = show(<SiteSearch />);
    await user.type(field(), "shahrak");
    expect((await screen.findAllByRole("option", { name: /Not open yet/ })).length).toBeGreaterThan(0);
    await user.click(screen.getByRole("option", { name: /^See all \d+ in Tehran$/ }));
    expect(push).toHaveBeenCalledWith("/neighborhoods?city=tehran&q=shahrak");
  });

  it("offers recent searches, and forgets them", async () => {
    const { user } = show(<SiteSearch />);
    await user.type(field(), "tajr{Enter}");
    await user.tab();
    await user.click(field());
    expect(group("Recent searches").getByRole("option", { name: /Tajrish/ })).toBeInTheDocument();
    await user.click(screen.getByRole("option", { name: "Clear recent searches" }));
    expect(screen.queryByRole("option")).not.toBeInTheDocument();
    expect(localStorage.getItem("recent-searches")).toBeNull();
  });

  it("says what to try when nothing matches", async () => {
    const { user } = show(<SiteSearch />);
    await user.type(field(), "zzz");
    expect(screen.getAllByText("Nothing found for “zzz”.")).not.toHaveLength(0);
    expect(screen.getByText(/another spelling/)).toBeInTheDocument();
  });

  it("picks up what somebody typed before the page was ready", async () => {
    const page = (
      <LocaleProvider locale="en">
        <SiteSearch />
      </LocaleProvider>
    );
    const container = document.body.appendChild(document.createElement("div"));
    container.innerHTML = renderToString(page);
    const input = container.querySelector("input")!;
    input.value = "tajr";
    input.focus();
    render(page, { container, hydrate: true });
    expect(await screen.findByRole("option", { name: /Tajrish/ })).toBeInTheDocument();
  });
});
