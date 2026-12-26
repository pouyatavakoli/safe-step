import { act, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { usePages } from "./usePages";

type Item = { id: number };
const items = (from: number, to: number): Item[] => Array.from({ length: to - from + 1 }, (_, i) => ({ id: from + i }));
const answer = (list: Item[], total: number) => Response.json({ items: list, total });

const fetch = vi.fn<(path: string, init?: RequestInit) => Promise<Response>>();
beforeEach(() => {
  fetch.mockReset();
  vi.stubGlobal("fetch", fetch);
});
afterEach(() => vi.unstubAllGlobals());

const open = (path = "/posts?sort=new") => renderHook(({ path }) => usePages<Item>(path), { initialProps: { path } });

test("reads 20 at a time, and shows an item that moved to the next page once", async () => {
  fetch.mockResolvedValueOnce(answer(items(1, 20), 24)).mockResolvedValueOnce(answer(items(20, 24), 24));
  const { result } = open();
  await waitFor(() => expect(result.current.items).toHaveLength(20));
  expect(result.current.hasMore).toBe(true);

  await act(() => result.current.loadMore());
  expect(fetch.mock.calls.map(([path]) => path)).toEqual(["/api/posts?sort=new&limit=20&offset=0", "/api/posts?sort=new&limit=20&offset=20"]);
  expect(result.current.items!.map(({ id }) => id)).toEqual(items(1, 24).map(({ id }) => id));
  expect(result.current.hasMore).toBe(false);
});

test("a second press while more is loading asks only once", async () => {
  fetch.mockResolvedValueOnce(answer(items(1, 20), 40));
  const { result } = open();
  await waitFor(() => expect(result.current.items).toHaveLength(20));

  let finish!: (response: Response) => void;
  fetch.mockReturnValueOnce(new Promise((done) => (finish = done)));
  let first!: Promise<void>;
  act(() => void (first = result.current.loadMore()));
  expect(result.current.loadingMore).toBe(true);
  await act(() => result.current.loadMore());
  expect(fetch).toHaveBeenCalledTimes(2);

  await act(async () => {
    finish(answer(items(21, 40), 40));
    await first;
  });
  expect(result.current.loadingMore).toBe(false);
  expect(result.current.items).toHaveLength(40);
});

test("a deleted item leaves nothing more to show", async () => {
  fetch.mockResolvedValueOnce(answer(items(1, 3), 3));
  const { result } = open();
  await waitFor(() => expect(result.current.items).toHaveLength(3));
  act(() => result.current.update((all) => all.filter(({ id }) => id !== 2)));
  expect(result.current.items).toHaveLength(2);
  expect(result.current.hasMore).toBe(false);
});

test("a failed first page can be tried again", async () => {
  fetch.mockResolvedValueOnce(Response.json({}, { status: 500 })).mockResolvedValueOnce(answer(items(1, 2), 2));
  const { result } = open();
  await waitFor(() => expect(result.current.error).toBeDefined());
  expect(result.current.items).toBeUndefined();

  act(() => result.current.reload());
  await waitFor(() => expect(result.current.items).toHaveLength(2));
  expect(result.current.error).toBeUndefined();
});

test("a new address never shows the old list", async () => {
  fetch.mockResolvedValueOnce(answer(items(1, 3), 3)).mockResolvedValueOnce(answer(items(7, 8), 2));
  const { result, rerender } = open();
  await waitFor(() => expect(result.current.items).toHaveLength(3));

  rerender({ path: "/posts?sort=top" });
  expect(result.current.items).toBeUndefined();
  await waitFor(() => expect(result.current.items?.map(({ id }) => id)).toEqual([7, 8]));
});
