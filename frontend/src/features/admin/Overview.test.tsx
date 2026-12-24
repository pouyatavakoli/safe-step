import { screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { adminWith, show } from "@/test/render";
import { Overview } from "./Overview";

it("lists the role and permissions with their city", () => {
  const me = adminWith("reports.review", "users.view");
  me.permissions[0]!.city_id = 1;
  show(<Overview />, { me });
  expect(screen.getByRole("heading", { name: "Your role Admin" })).toBeInTheDocument();
  expect(screen.getByText("Review reports").closest("li")).toHaveTextContent("Tehran");
  expect(screen.getByText("See users").closest("li")).toHaveTextContent("Every city");
});
