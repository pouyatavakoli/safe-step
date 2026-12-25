import { screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { connectSampleApi } from "@/test/api";
import { adminWith, show } from "@/test/render";
import { Overview } from "./Overview";

afterEach(() => vi.unstubAllGlobals());

it("lists the role and permissions with their city", async () => {
  connectSampleApi();
  const me = adminWith("reports.review", "users.view");
  me.permissions[0]!.city_id = 1;
  show(<Overview />, { me });
  expect(screen.getByRole("heading", { name: "Your role Admin" })).toBeInTheDocument();
  await waitFor(() => expect(screen.getByText("Review reports").closest("li")).toHaveTextContent("Tehran"));
  expect(screen.getByText("See users").closest("li")).toHaveTextContent("Every city");
});
