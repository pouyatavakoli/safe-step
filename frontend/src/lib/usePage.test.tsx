import { act, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { noteAnswer } from "./saved";
import { usePage } from "./usePage";

vi.mock("next/navigation", () => ({ useSearchParams: () => new URLSearchParams(window.location.search) }));

type Item = { id: number };
const items = (from: number, to: number): Item[] => Array.from({ length: to - from + 1 }, (_, i) => ({ id: from + i }));
/** A list with the ids from 1 to `total`, in pages as the API sends them. */
const list = (total: number) => async (path: string) => {
  const offset = Number(new URL(path, "http://localhost").searchParams.get("offset"));
  return Response.json({ items: items(offset + 1, Math.min(total, offset + 20)), total });
};

const fetch = vi.fn<(path: string, init?: RequestInit) => Promise<Response>>();
beforeEach(() => {
  fetch.mockReset();
  vi.stubGlobal("fetch", fetch);
});
afterEach(() => {
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

const open = (path = "/reports?status=open") => renderHook(({ path }) => usePage<Item>(path), { initialProps: { path } });
const asked = () => fetch.mock.calls.map(([path]) => path);
const ids = (hook: ReturnType<typeof open>["result"]) => hook.current.items?.map(({ id }) => id);

test("loads one page, and keeps its number in the address", async () => {
  fetch.mockImplementation(list(45));
  const { result } = open();
  await waitFor(() => expect(result.current.items).toHaveLength(20));
  expect(result.current).toMatchObject({ page: 0, pages: 3, total: 45 });

  act(() => result.current.setPage(2));
  await waitFor(() => expect(ids(result)).toEqual([41, 42, 43, 44, 45]));
  expect(window.location.search).toBe("?page=3");
  act(() => result.current.setPage(0));
  await waitFor(() => expect(ids(result)![0]).toBe(1));
  expect(window.location.search).toBe("");
  expect(asked()).toEqual(["/api/reports?status=open&limit=20&offset=0", "/api/reports?status=open&limit=20&offset=40", "/api/reports?status=open&limit=20&offset=0"]);
});

test("opens the page in the address", async () => {
  window.history.replaceState(null, "", "/?page=2");
  fetch.mockImplementation(list(45));
  const { result } = open();
  await waitFor(() => expect(ids(result)![0]).toBe(21));
  expect(fetch).toHaveBeenCalledTimes(1);
});

test.each(["0", "-1", "x", "1.5", "99999999999"])("opens the first page for the number %s", async (number) => {
  window.history.replaceState(null, "", `/?page=${number}`);
  fetch.mockImplementation(list(45));
  const { result } = open();
  await waitFor(() => expect(ids(result)![0]).toBe(1));
  expect(result.current.page).toBe(0);
});

test("starts at the first page of another search, without asking for a page between", async () => {
  window.history.replaceState(null, "", "/?page=3");
  fetch.mockImplementation(list(45));
  const { result, rerender } = open();
  await waitFor(() => expect(result.current.items).toHaveLength(5));
  rerender({ path: "/reports?status=decided" });
  // The old list would be wrong under the new search.
  expect(result.current.items).toBeUndefined();
  await waitFor(() => expect(ids(result)![0]).toBe(1));
  expect(result.current.page).toBe(0);
  expect(window.location.search).toBe("");
  expect(asked().slice(1)).toEqual(["/api/reports?status=decided&limit=20&offset=0"]);
});

test("steps back when the last item of the last page is gone", async () => {
  window.history.replaceState(null, "", "/?page=3");
  fetch.mockImplementation(list(41));
  const { result } = open();
  await waitFor(() => expect(ids(result)).toEqual([41]));
  fetch.mockImplementation(list(40));
  act(() => result.current.reload());
  await waitFor(() => expect(ids(result)![0]).toBe(21));
  expect(result.current).toMatchObject({ page: 1, pages: 2, total: 40 });
  expect(window.location.search).toBe("?page=2");
});

test("shows an empty list when nothing is left", async () => {
  window.history.replaceState(null, "", "/?page=7");
  fetch.mockImplementation(list(0));
  const { result } = open();
  await waitFor(() => expect(result.current.items).toEqual([]));
  expect(result.current).toMatchObject({ page: 0, pages: 1, total: 0 });
});

test("keeps the old items while the next page loads, and ignores a late answer", async () => {
  fetch.mockImplementation(list(60));
  const { result } = open();
  await waitFor(() => expect(result.current.items).toHaveLength(20));

  let late!: (response: Response) => void;
  fetch.mockReturnValueOnce(new Promise((done) => (late = done)));
  act(() => result.current.setPage(1));
  expect(result.current).toMatchObject({ page: 1, turning: true });
  expect(ids(result)![0]).toBe(1);

  act(() => result.current.setPage(2));
  await waitFor(() => expect(ids(result)![0]).toBe(41));
  expect(result.current.turning).toBe(false);
  await act(async () => late(await list(60)("/reports?offset=20")));
  expect(ids(result)![0]).toBe(41);
});

test("a page that failed can be tried again", async () => {
  fetch.mockImplementation(list(45));
  const { result } = open();
  await waitFor(() => expect(result.current.items).toHaveLength(20));
  fetch.mockResolvedValueOnce(Response.json({}, { status: 500 }));
  act(() => result.current.setPage(1));
  await waitFor(() => expect(result.current.error).toBeDefined());
  act(() => result.current.reload());
  await waitFor(() => expect(ids(result)![0]).toBe(21));
  expect(result.current.error).toBeUndefined();
});

test("asks again for a saved answer when the connection is back", async () => {
  fetch.mockImplementation(list(3));
  const { result } = open();
  await waitFor(() => expect(result.current.items).toHaveLength(3));
  const path = "/reports?status=open&limit=20&offset=0";
  act(() => noteAnswer(path, "2026-12-30T10:00:00Z"));
  fetch.mockImplementation(list(4));
  act(() => void window.dispatchEvent(new Event("online")));
  await waitFor(() => expect(result.current.items).toHaveLength(4));
  noteAnswer(path, null);
});
