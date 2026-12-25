import { screen } from "@testing-library/react";
import { useState } from "react";
import { expect, it, vi } from "vitest";
import { useFilter } from "@/lib/useFilter";
import { show } from "@/test/render";
import { SearchField } from "./SearchField";

const address = vi.hoisted(() => ({ query: "q=mina" }));
vi.mock("next/navigation", () => ({ useSearchParams: () => new URLSearchParams(address.query) }));

function Plain() {
  const [text, setText] = useState("");
  return <SearchField label="Search" value={text} onChange={setText} />;
}
function InAddress() {
  const [text, setText] = useFilter("q", "");
  return <SearchField label="Search" value={text} onChange={setText} />;
}

it("empties with the button and with Escape, and keeps the focus", async () => {
  const { user } = show(<Plain />);
  const field = screen.getByRole("searchbox", { name: "Search" });
  expect(screen.queryByRole("button")).not.toBeInTheDocument();
  await user.type(field, "abc");
  await user.click(screen.getByRole("button", { name: "Clear search" }));
  expect(field).toHaveValue("");
  expect(field).toHaveFocus();
  await user.type(field, "abc{Escape}");
  expect(field).toHaveValue("");
});

it("starts with the search in the address, and writes the next one there", async () => {
  window.history.replaceState(null, "", "/admin/users?q=mina&page=2");
  const { user } = show(<InAddress />);
  const field = screen.getByRole("searchbox");
  expect(field).toHaveValue("mina");
  await user.type(field, " s");
  expect(window.location.search).toBe("?q=mina+s&page=2");
  await user.clear(field);
  expect(window.location.search).toBe("?page=2");
  window.history.replaceState(null, "", "/");
});
