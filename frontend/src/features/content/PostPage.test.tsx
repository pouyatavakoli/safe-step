import { screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { Content, Page } from "@/lib/types";
import { connectSampleApi } from "@/test/api";
import { show } from "@/test/render";
import { PostPage } from "./PostPage";

vi.mock("next/navigation", () => ({ usePathname: () => "/posts/1", useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }), useSearchParams: () => new URLSearchParams() }));
afterEach(() => vi.unstubAllGlobals());

const firstPost = (call: ReturnType<typeof connectSampleApi>["call"]) =>
  (call("GET", "/api/cities/tehran/neighborhoods/bazaar/contents?sort=top").body as Page<Content>).items.find((post) => post.reply_count > 0 && post.title)!;

describe("post page", () => {
  it("shows a guest the post with its replies", async () => {
    const { call } = connectSampleApi();
    const post = firstPost(call);
    show(<PostPage id={String(post.id)} />);
    expect(await screen.findByRole("heading", { name: post.title })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /repl(y|ies)/ })).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByRole("link", { name: /See scores and more reviews/ })).toHaveAttribute("href", "/tehran?place=bazaar");
  });

  it("leads to the posts beside it, from new to old", async () => {
    const { call } = connectSampleApi();
    const posts = (call("GET", "/api/cities/tehran/neighborhoods/bazaar/contents?sort=new&limit=100").body as Page<Content>).items.filter((post) => post.status === "visible");
    show(<PostPage id={String(posts[1]!.id)} />);
    expect(await screen.findByRole("link", { name: /^Previous: / })).toHaveAttribute("href", `/posts/${posts[0]!.id}`);
    expect(screen.getByRole("link", { name: /^Next: / })).toHaveAttribute("href", `/posts/${posts[2]!.id}`);
    expect(screen.getByRole("link", { name: "Back" })).toHaveAttribute("href", "/tehran?place=bazaar");
  });

  it("copies the link where there is no share menu", async () => {
    const { call } = connectSampleApi();
    const post = firstPost(call);
    const { user } = show(<PostPage id={String(post.id)} />);
    await user.click(await screen.findByRole("button", { name: "Share" }));
    expect(await screen.findByText("Link copied")).toBeInTheDocument();
    expect(await navigator.clipboard.readText()).toBe(`${window.location.origin}/posts/${post.id}`);
  });

  it("names a neighbour without a title by the start of its text", async () => {
    const { call } = connectSampleApi();
    const posts = (call("GET", "/api/cities/tehran/neighborhoods/bazaar/contents?sort=new&limit=100").body as Page<Content>).items;
    const at = posts.findIndex((post) => post.body === "Lovely but watch your phone.");
    show(<PostPage id={String(posts[at - 1]!.id)} />);
    expect(await screen.findByRole("link", { name: "Next: Lovely but watch your phone." })).toBeInTheDocument();
  });

  it("says when a post is gone", async () => {
    connectSampleApi();
    show(<PostPage id="1" />);
    expect(await screen.findByText("This review is no longer here.")).toBeInTheDocument();
  });
});
