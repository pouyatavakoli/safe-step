import { describe, expect, it } from "vitest";
import { isEmail, isName, isPassword, safeNext } from "./rules";

describe("form limits", () => {
  it("checks names", () => {
    expect(isName("ن")).toBe(true);
    expect(isName("   ")).toBe(false);
    expect(isName("a".repeat(61))).toBe(false);
  });

  it("counts passwords in bytes", () => {
    expect(isPassword("1234567")).toBe(false);
    expect(isPassword("رمزخ")).toBe(true);
    expect(isPassword("a".repeat(72))).toBe(true);
    expect(isPassword("ر".repeat(37))).toBe(false);
  });

  it("checks emails", () => {
    expect(isEmail(" neda@example.test ")).toBe(true);
    expect(isEmail("neda@")).toBe(false);
  });
});

describe("next", () => {
  it("accepts paths on this site", () => expect(safeNext("/account?tab=posts#top")).toBe("/account?tab=posts#top"));

  it.each(["https://evil.test", "//evil.test", "/\\evil.test", "/\t/evil.test", "/x/..//evil.test", "javascript:alert(1)", "", null])(
    "sends %j home",
    (next) => expect(safeNext(next)).toBe("/"),
  );
});
