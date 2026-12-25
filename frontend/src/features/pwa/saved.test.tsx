import { act, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MapView } from "@/features/map/MapView";
import { connectSampleApi } from "@/test/api";
import { show } from "@/test/render";
import { Offline } from "./Offline";

vi.mock("next/navigation", () => ({ usePathname: () => "/tehran", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const online = (value: boolean) => vi.spyOn(window.navigator, "onLine", "get").mockReturnValue(value);
const comeBack = () => act(() => void window.dispatchEvent(new Event("online")));

describe("saved scores", () => {
  it("say from which day they are, until fresh ones arrive", async () => {
    const { fetch } = connectSampleApi();
    const answer = fetch.getMockImplementation()!;
    let saved = true;
    fetch.mockImplementation(async (path, init) => {
      const response = await answer(path, init);
      if (saved && path.endsWith("/map")) response.headers.set("X-Saved-At", "2026-03-05T10:00:00Z");
      return response;
    });
    show(<MapView city="tehran" />);
    expect(await screen.findByText("Saved scores from 05/03/2026")).toBeInTheDocument();

    saved = false;
    online(false);
    comeBack();
    expect(screen.getByText("Saved scores from 05/03/2026")).toBeInTheDocument();
    online(true);
    comeBack();
    await waitFor(() => expect(screen.queryByText(/^Saved scores/)).not.toBeInTheDocument());
  });
});

describe("the offline page", () => {
  it("does not reload on a false alarm", async () => {
    const reload = vi.fn();
    vi.stubGlobal("location", { ...window.location, reload });
    const fetch = vi.fn().mockRejectedValueOnce(new TypeError("down")).mockResolvedValue(new Response());
    vi.stubGlobal("fetch", fetch);
    show(<Offline />);
    comeBack();
    await waitFor(() => expect(fetch).toHaveBeenCalledOnce());
    expect(reload).not.toHaveBeenCalled();
    comeBack();
    await waitFor(() => expect(reload).toHaveBeenCalledOnce());
  });
});
