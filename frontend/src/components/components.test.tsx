import { screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { ApiError } from "@/lib/api";
import { show } from "@/test/render";
import { Dialog } from "./Dialog";
import { TextField } from "./Field";
import { Loading, LoadError } from "./Status";
import { Tabs } from "./Tabs";
import { useToast } from "./Toast";

it("connects a field with its hint and error", () => {
  show(<TextField label="Name" hint="Up to 60" error="Too long" />);
  const input = screen.getByRole("textbox", { name: "Name" });
  expect(input).toBeInvalid();
  expect(input).toHaveAccessibleDescription("Up to 60 Too long");
});

it("closes a dialog with its button", async () => {
  const close = vi.fn();
  const { user } = show(<Dialog title="Rate" onClose={close}>…</Dialog>);
  expect(screen.getByRole("dialog", { name: "Rate" })).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Close" }));
  expect(close).toHaveBeenCalledOnce();
});

it("moves between tabs with the arrow keys", async () => {
  function Example() {
    const [tab, setTab] = useState<"a" | "b">("a");
    return <Tabs label="Example" tabs={{ a: "First", b: "Second" }} value={tab} onChange={setTab}>{`Panel ${tab}`}</Tabs>;
  }
  const { user } = show(<Example />);
  await user.click(screen.getByRole("tab", { name: "First" }));
  await user.keyboard("{ArrowRight}");
  expect(screen.getByRole("tab", { name: "Second" })).toHaveFocus();
  expect(screen.getByRole("tabpanel", { name: "Second" })).toHaveTextContent("Panel b");
});

it("shows a message whose action runs once", async () => {
  const undo = vi.fn();
  function Example() {
    const toast = useToast();
    return <button onClick={() => toast({ text: "Locked", action: { label: "Undo", run: undo } })}>Go</button>;
  }
  const { user } = show(<Example />);
  await user.click(screen.getByRole("button", { name: "Go" }));
  await user.click(screen.getByRole("button", { name: "Undo" }));
  expect(undo).toHaveBeenCalledOnce();
  expect(screen.queryByText("Locked")).not.toBeInTheDocument();
});

it("says one short thing while the rosette turns", () => {
  show(<Loading />);
  expect(screen.getByText("Loading…").closest("[role=status]")).toHaveTextContent(/^Loading…$/);
  expect(document.querySelectorAll(".rosette path")).toHaveLength(12);
});

describe("load error", () => {
  it("lets people whose session has ended log in again, without a jump", () => {
    show(<LoadError error={new ApiError(401, "unauthenticated", "")} retry={vi.fn()} />);
    expect(screen.getByText("You are no longer logged in.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Log in" })).toBeInTheDocument();
  });

  it("says when to try again, in the chosen language", async () => {
    const retry = vi.fn();
    const { user } = show(<LoadError error={new ApiError(429, "too_many_attempts", "", 90)} retry={retry} />, { locale: "fa" });
    expect(screen.getByRole("alert")).toHaveTextContent("۲ دقیقه");
    await user.click(screen.getByRole("button", { name: "تلاش دوباره" }));
    expect(retry).toHaveBeenCalledOnce();
  });
});
