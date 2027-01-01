import { readFileSync } from "node:fs";
import { expect, it } from "vitest";
import { safetyMessages } from "./messages";

it("translates every label that the seed creates", () => {
  const rules = readFileSync("../docs/RULES.md", "utf8");
  const section = rules.split("## Safety options")[1]!.split("\n## ")[0]!;
  const rows = section.split("\n").filter((line) => line.startsWith("|")).map((line) => line.split("|").map((cell) => cell.trim()));
  // Dimensions have the label in the third column, and options in the fourth.
  const labels = rows.flatMap((cells) => (/^\d+$/.test(cells[1]!) ? [cells[3]!] : /^\d+$/.test(cells[2]!) ? [cells[4]!] : []));
  expect(labels).toHaveLength(19);
  const names = safetyMessages.fa.names;
  expect(labels.filter((label) => !/[\u0600-\u06ff]/.test(names[label] ?? ""))).toEqual([]);
});
