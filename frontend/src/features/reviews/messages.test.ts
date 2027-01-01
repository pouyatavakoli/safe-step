import { readFileSync } from "node:fs";
import { expect, it } from "vitest";
import { aspects } from "@/sample/data";
import { reviewMessages } from "./messages";

/** The table of aspects in docs/RULES.md, as rows of cells. */
const rows = readFileSync("../docs/RULES.md", "utf8")
  .split("## Aspects")[1]!
  .split("\n## ")[0]!
  .split("\n")
  .map((line) => line.split("|").map((cell) => cell.trim().replace(/`/g, "")))
  .filter((cells) => /^\d+$/.test(cells[1] ?? ""));

it("translates every aspect that the seed creates", () => {
  expect(rows).toHaveLength(8);
  const names = reviewMessages.fa.names;
  expect(rows.map((cells) => cells[3]!).filter((label) => !/[\u0600-\u06ff]/.test(names[label] ?? ""))).toEqual([]);
});

it("has the same aspects in the sample", () => {
  expect(aspects.map(({ sort_order, key, label }) => [String(sort_order), key, label])).toEqual(rows.map((cells) => cells.slice(1, 4)));
});
