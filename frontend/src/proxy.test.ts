import { NextRequest } from "next/server";
import { describe, expect, it } from "vitest";
import { proxy } from "./proxy";

const open = (path: string, city?: string) => {
  const answer = proxy(new NextRequest(`http://localhost${path}`, { headers: city ? { cookie: `city=${city}` } : {} }));
  expect(answer.status).toBe(307);
  return answer.headers.get("location")!.replace("http://localhost", "");
};

describe("the main address", () => {
  it("opens the last city, or Tehran", () => {
    expect(open("/")).toBe("/tehran");
    expect(open("/", "shiraz")).toBe("/shiraz");
    // A city that an admin added. Its page says when it does not exist.
    expect(open("/", "new-city")).toBe("/new-city");
    expect(open("/", "admin")).toBe("/tehran");
    expect(open("/", "//evil.example")).toBe("/tehran");
  });
  it("keeps old links to a place, and leads nowhere else", () => {
    expect(open("/?place=bazaar", "shiraz")).toBe("/tehran?place=bazaar");
    expect(open("/?place=%2F%2Fevil.example%26x%3D1")).toBe("/tehran?place=%2F%2Fevil.example%26x%3D1");
  });
});
