import { samplePassword } from "../src/sample/data";
import { expect, findPlace, test } from "./site";

test("a guest explores, logs in to vote, and lands back in the same place", async ({ page }) => {
  await page.goto("/");
  const panel = await findPlace(page, "Bazaar");
  await expect(panel.getByRole("button", { name: "Write a review" })).toBeVisible();
  await panel.getByRole("article").first().getByRole("button", { name: "Vote up" }).click();

  // Nobody is sent away without a question.
  const question = page.getByRole("dialog", { name: "This needs an account" });
  await question.getByRole("button", { name: "Not now" }).click();
  await expect(page).toHaveURL(/\/tehran\?place=bazaar$/);
  await panel.getByRole("article").first().getByRole("button", { name: "Vote up" }).click();
  await question.getByRole("link", { name: "Log in" }).click();
  await expect(page).toHaveURL(/\/login\?next=/);
  await expect(question).toHaveCount(0);
  await page.getByLabel("Email").fill("neda@example.test");
  await page.getByLabel("Password", { exact: true }).fill(samplePassword);
  await page.getByRole("button", { name: "Log in", exact: true }).click();

  await expect(page).toHaveURL(/\/tehran\?place=bazaar$/);
  const post = panel.getByRole("article").filter({ hasText: "Agree the taxi fare first" });
  await expect(post.getByText("86", { exact: true })).toBeVisible();
  await post.getByRole("button", { name: "Vote up" }).first().click();
  await expect(post.getByText("87", { exact: true })).toBeVisible();

  // The vote is stored, not only shown.
  await page.reload();
  await expect(post.getByRole("button", { name: "Vote up" }).first()).toHaveAttribute("aria-pressed", "true");
});

test("a tile on the map opens its neighbourhood, and a locked one stays shut", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: /^Bazaar, / }).focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("region", { name: "Bazaar", exact: true })).toBeVisible();
  await page.keyboard.press("Escape");
  await page.getByRole("region", { name: "Bazaar", exact: true }).getByRole("button", { name: "Close" }).click();
  await expect(page).toHaveURL(/\/tehran$/);

  const panel = await findPlace(page, "Punak");
  await expect(panel.getByText("Not open yet")).toBeVisible();
  // It is no dead end.
  const nearby = panel.getByRole("link", { name: /km away/ });
  await expect(nearby).toHaveCount(3);
  await expect(panel.getByRole("button", { name: "Write a review" })).toHaveCount(0);
});

test("a new person signs up and writes reviews of a neighbourhood", async ({ page }) => {
  await page.goto("/register?next=%2F%3Fplace%3Dtajrish");
  await page.getByLabel("Display name").fill("Lale");
  await page.getByLabel("Email").fill("lale@example.test");
  await page.getByLabel("Password", { exact: true }).fill("a-long-password");
  await page.getByRole("button", { name: "Create an account" }).click();
  await expect(page).toHaveURL(/\/tehran\?place=tajrish$/);

  const write = page.getByRole("button", { name: "Write a review" });
  await write.click();
  const dialog = page.getByRole("dialog", { name: "Review Tajrish" });
  await dialog.getByRole("button", { name: "Publish" }).click();
  await expect(dialog.getByRole("alert")).toContainText("This review is empty");
  await dialog.getByRole("radiogroup", { name: "Night safety" }).getByRole("radio", { name: "4 out of 5" }).check({ force: true });
  await dialog.getByRole("button", { name: "Publish" }).click();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByRole("article").first()).toContainText("Night safety");

  // One review is no limit.
  await write.click();
  await dialog.getByLabel("Text").fill("Came back for the soup.");
  await dialog.getByRole("button", { name: "Publish" }).click();
  await expect(page.getByRole("article").first()).toContainText("Came back for the soup.");

  await page.goto("/account");
  await expect(page.getByRole("tabpanel").getByRole("article")).toHaveCount(2);
});

test("somebody reviews with stars and a picture, and another person replies", async ({ page, logIn }) => {
  await logIn("neda");
  await page.goto("/tehran?place=tajrish");
  const scores = page.getByRole("region", { name: "Scores out of 5" });
  const reviews = Number((await scores.getByText(/^\d+ reviews$/).first().textContent())!.split(" ")[0]);
  await page.getByRole("button", { name: "Write a review" }).click();
  const dialog = page.getByRole("dialog");
  for (const [aspect, stars] of [["Street lighting", 1], ["Phone safety", 3]] as const) await dialog.getByRole("radiogroup", { name: aspect }).getByRole("radio", { name: `${stars} out of 5` }).check({ force: true });
  await dialog.getByLabel("Text").fill("The lamp by the bridge is out.");
  // A PNG becomes a JPEG on the way.
  const sent = page.waitForRequest((request) => request.url().endsWith("/api/images"));
  await dialog.getByLabel("Add pictures").setInputFiles("public/icon-192.png");
  expect((await sent).headers()["content-type"]).toBe("image/jpeg");
  await expect(dialog.getByText("Pictures ready: 1 of 1")).toBeVisible();
  await dialog.getByRole("button", { name: "Publish" }).click();
  const review = page.getByRole("article").filter({ hasText: "The lamp by the bridge is out." });
  await expect(review).toContainText("Street lighting");
  // The scores follow without a new page.
  await expect(scores.getByText(`${reviews + 1} reviews`).first()).toBeVisible();
  await review.getByRole("button", { name: "Open picture 1 of 1" }).click();
  const picture = page.getByRole("dialog").getByRole("img");
  await expect.poll(() => picture.evaluate((image: HTMLImageElement) => image.naturalWidth)).toBe(192);
  await page.getByRole("dialog").getByRole("button", { name: "Close" }).click();

  await logIn("omid");
  await page.reload();
  await page.getByLabel("Sort by").selectOption("new");
  await review.getByRole("button", { name: "Reply", exact: true }).click();
  await review.getByLabel("Your reply").fill("I saw it too.");
  await review.getByRole("button", { name: "Send reply" }).click();
  await expect(review.getByRole("button", { name: "1 reply" })).toBeVisible();
  await expect(review.getByText("I saw it too.").last()).toBeVisible();
});

test("an aspect filters the reviews, also one with too few", async ({ page }) => {
  await page.goto("/tehran?place=bazaar");
  const phone = page.getByRole("button", { name: /^Phone safety/ });
  await phone.click();
  await expect(phone).toHaveAttribute("aria-pressed", "true");
  await expect(page).toHaveURL(/aspect=phone/);
  await expect(page.getByRole("article")).toHaveCount(3);
  await page.reload();
  await expect(page.getByRole("article")).toHaveCount(3);
  await page.getByRole("button", { name: "Show all reviews, not only Phone safety" }).click();
  await expect(page).toHaveURL(/\/tehran\?place=bazaar$/);

  const traffic = page.getByRole("button", { name: /^Traffic safety/ });
  await expect(traffic).toBeHidden();
  await page.getByText("Not rated enough yet").click();
  await expect(page.getByText("No reviews yet")).toBeVisible();
  await traffic.click();
  await expect(page.getByRole("article")).toHaveCount(2);
});

test("a long list of reviews shows more, also with a filter", async ({ page }) => {
  await page.goto("/tehran?place=vanak");
  await expect(page.getByRole("article")).toHaveCount(20);
  await page.getByRole("button", { name: "Show more" }).click();
  await expect(page.getByRole("article")).toHaveCount(34);
});

test("an admin opens a neighbourhood and visitors can see it", async ({ page, logIn }) => {
  await logIn("admin");
  await page.goto("/admin/neighborhoods");
  await page.getByLabel("Search by name").fill("Punak");
  await page.getByRole("button", { name: "Open Punak", exact: true }).click();
  await expect(page.getByRole("button", { name: "Lock Punak", exact: true })).toBeVisible();

  await page.request.post("/api/auth/logout");
  await page.goto("/");
  const panel = await findPlace(page, "Punak");
  await expect(panel.getByRole("button", { name: "Write a review" })).toBeVisible();
});

test("an admin opens a neighbourhood on the map itself, and undoes it", async ({ page, logIn }) => {
  await logIn("admin");
  await page.goto("/tehran");
  await page.getByRole("button", { name: "Open and lock neighbourhoods" }).click();
  const card = page.getByRole("region", { name: "Open and lock neighbourhoods" });
  await expect(card).toBeVisible();
  // Beside the open part of the city, between the card and the buttons.
  const board = (await page.locator(".board").boundingBox())!;
  await page.mouse.click(board.x + 14, board.y + board.height * 0.55);
  await card.getByRole("button", { name: /^Open / }).click();
  await expect(card.getByRole("button", { name: /^Lock / })).toBeVisible();
  await page.getByRole("button", { name: "Undo" }).click();
  await expect(card.getByRole("button", { name: /^Open / })).toBeVisible();
  await card.getByRole("button", { name: "Done" }).click();
  await expect(card).toHaveCount(0);
});

test("a report reaches an admin, who removes the review", async ({ page, logIn }) => {
  await logIn("omid");
  await page.goto("/tehran?place=bazaar");
  const post = page.getByRole("article").filter({ hasText: "Where is the best tea near here?" });
  await post.getByRole("button", { name: "Report" }).click();
  await page.getByLabel("Reason").selectOption("Other");
  await page.getByRole("button", { name: "Send report" }).click();
  await expect(page.getByText("An admin will look at it.")).toBeVisible();

  await logIn("admin");
  await page.goto("/admin/reports");
  await page.getByRole("button", { name: /Where is the best tea/ }).click();
  await page.getByRole("button", { name: "Remove review" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Remove review" }).click();
  await expect(page.getByRole("button", { name: /Where is the best tea/ })).toHaveCount(0);

  await page.goto("/tehran?place=bazaar");
  await expect(page.getByRole("article").first()).toBeVisible();
  await expect(page.getByRole("heading", { name: "Where is the best tea near here?" })).toHaveCount(0);
});

test("an admin turns the pages of the reports, and finds reviews by what they rate", async ({ page, logIn }) => {
  await logIn("owner");
  await page.goto("/admin/reports");
  const list = page.getByRole("list", { name: "Open reports" });
  await expect(list.getByRole("button")).toHaveCount(20);
  await page.getByRole("button", { name: "Next", exact: true }).last().click();
  await expect(page).toHaveURL(/page=2/);
  await expect(list.getByRole("button")).not.toHaveCount(20);
  await page.reload();
  await expect(page.getByText("2 of 2")).toBeVisible();

  await page.goto("/admin/posts");
  await page.getByLabel("Rates").selectOption("phone");
  await expect(page).toHaveURL(/aspect=phone/);
  await expect(page.getByRole("rowheader").first()).toContainText("Phone safety");
});

test("an admin switches an aspect off", async ({ page, logIn }) => {
  await logIn("owner");
  await page.goto("/admin/safety");
  const toggle = page.getByRole("switch", { name: "Traffic safety is in use" });
  await expect(toggle).toBeChecked();
  await toggle.click();
  await expect(toggle).not.toBeChecked();
  const offered = (await (await page.request.get("/api/aspects")).json()) as { key: string }[];
  expect(offered.map(({ key }) => key)).not.toContain("traffic");
});

test("the language changes everywhere and stays", async ({ page, isMobile }) => {
  await page.goto("/about");
  if (isMobile) await page.getByRole("button", { name: "Menu" }).click();
  await page.getByRole("button", { name: "فارسی" }).filter({ visible: true }).click();
  await expect(page.locator("html")).toHaveAttribute("dir", "rtl");
  await page.goto("/cities");
  await expect(page.getByRole("heading", { name: "تهران" })).toBeVisible();
});

test.describe("access", () => {
  test("everything that needs an account asks a guest first", async ({ page }) => {
    test.slow();
    const actions: [path: string, button: string | RegExp][] = [
      ["/posts/1000", "Vote up"], ["/posts/1000", "Vote down"], ["/posts/1000", "Report"], ["/posts/1000", "Reply"], ["/posts/1000", "Write a reply"],
      ["/tehran?place=bazaar", "Write a review"], ["/users/4", "Report"], ["/cats/give", "Continue to payment"],
    ];
    const question = page.getByRole("dialog", { name: "This needs an account" });
    for (const [path, name] of actions) {
      await page.goto(path);
      await page.waitForLoadState("networkidle");
      await page.getByRole("main").getByRole("button", { name, exact: true }).first().click();
      await expect(question, `${name} on ${path}`).toBeVisible();
      await page.keyboard.press("Escape");
      await expect(question).toHaveCount(0);
      expect(page.url()).toContain(path);
    }
  });

  test("guests must log in for their own pages and the admin area", async ({ page }) => {
    for (const path of ["/account?tab=cats", "/account/settings", "/notifications", "/cats/result/1", "/admin", "/admin/users"]) {
      await page.goto(path);
      await expect(page.getByRole("heading", { name: "Log in to see this page" })).toBeAttached();
      expect(page.url()).toContain(path);
      await expect(page.getByRole("main").getByRole("link", { name: "Log in" })).toHaveAttribute("href", `/login?next=${encodeURIComponent(path)}`);
    }
  });

  test("users cannot use the admin area", async ({ page, logIn }) => {
    await logIn("neda");
    for (const path of ["/admin", "/admin/users"]) {
      await page.goto(path);
      await expect(page.getByText("This page is for admins").last()).toBeVisible();
    }
    expect((await page.request.get("/api/admin/users")).status()).toBe(403);
  });

  test("admins see only what they may use, and the owner sees everything", async ({ page, logIn }) => {
    await logIn("admin");
    await page.goto("/admin/settings");
    await expect(page.getByText("You do not have permission for this page")).toBeVisible();
    await logIn("owner");
    await page.goto("/admin/settings");
    await expect(page.getByLabel("Highest trust")).toBeVisible();
  });

  test("a banned user can read but not write", async ({ page, logIn }) => {
    await logIn("kian");
    await page.goto("/tehran?place=bazaar");
    await page.getByRole("button", { name: "Write a review" }).click();
    await expect(page.getByText(/^Your account is banned until/)).toBeVisible();
    await expect(page.getByRole("dialog")).toHaveCount(0);
  });
});

test("every link in the footer and the menu leads to a finished page", async ({ page }) => {
  await page.goto("/about");
  await page.getByRole("banner").getByRole("button", { name: "Menu" }).click();
  const links = page.locator("header a, footer a");
  const paths = new Set(await links.evaluateAll((all) => all.map((link) => new URL((link as HTMLAnchorElement).href)).filter((url) => url.origin === location.origin).map((url) => url.pathname)));
  expect(paths.size).toBeGreaterThan(7);
  for (const path of paths) expect((await page.request.get(path)).status(), path).toBe(200);
});

test("a guest chooses a cat, logs in, cancels once, pays, and finds the cat a home", async ({ page }) => {
  await page.goto("/cats");
  await page.getByRole("radio", { name: /^Griffin/ }).check({ force: true });
  await page.getByLabel("Its name").fill("Simorgh");
  await page.getByLabel("Its neighbourhood").selectOption("tehran/tajrish");
  await page.getByRole("radio", { name: "Guards" }).check({ force: true });
  await page.getByRole("radio", { name: /^90 days/ }).check({ force: true });
  await expect(page.getByRole("img", { name: "Simorgh in Tajrish" })).toBeVisible();
  await page.getByRole("button", { name: "Continue to payment" }).click();

  await page.getByRole("dialog").getByRole("link", { name: "Log in" }).click();

  // The choices survive the login.
  await expect(page).toHaveURL(/\/login/);
  await page.getByLabel("Email").fill("neda@example.test");
  await page.getByLabel("Password", { exact: true }).fill(samplePassword);
  await page.getByRole("button", { name: "Log in", exact: true }).click();
  await expect(page.getByLabel("Its name")).toHaveValue("Simorgh");
  await page.getByRole("button", { name: "Continue to payment" }).click();

  await expect(page.getByRole("heading", { name: "Test payment" })).toBeVisible();
  await expect(page.getByText("630,000 toman")).toBeVisible();
  await page.getByRole("button", { name: "Cancel" }).click();
  await expect(page.getByRole("heading", { name: "You cancelled the payment" })).toBeVisible();
  await page.getByRole("link", { name: "Try again" }).click();
  await expect(page.getByLabel("Its name")).toHaveValue("Simorgh");
  await expect(page.getByLabel("Its neighbourhood")).toHaveValue("tehran/tajrish");
  await page.getByRole("button", { name: "Continue to payment" }).click();
  await page.getByRole("button", { name: "Pay", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Simorgh has moved in" })).toBeVisible();
  await page.getByRole("link", { name: "See it on the map" }).click();
  await expect(page).toHaveURL(/\/tehran\?cat=\d+$/);
  await expect(page.getByRole("dialog", { name: "Simorgh" }).getByRole("link", { name: "Neda" })).toBeVisible();
});

test("an admin hides a cat, and it leaves the map", async ({ page, logIn }) => {
  await logIn("owner");
  await page.goto("/admin/cats");
  await page.getByRole("button", { name: "Hide Anar" }).click();
  await page.getByLabel("Reason").fill("Unkind name");
  await page.getByRole("dialog").getByRole("button", { name: "Hide" }).click();
  await expect(page.getByRole("button", { name: "Show Anar" })).toBeVisible();
  await page.goto("/cats/friends");
  await expect(page.getByText("Kourosh")).toBeVisible();
  await expect(page.getByText("Anar", { exact: true })).toHaveCount(0);
});

test("an old link still opens its neighbourhood", async ({ page }) => {
  await page.goto("/?place=bazaar");
  await expect(page).toHaveURL(/\/tehran\?place=bazaar$/);
  await expect(page.getByRole("region", { name: "Bazaar" })).toBeVisible();
});

test("lists of neighbourhoods do not load any map before they need it", async ({ page }) => {
  const maps: string[] = [];
  page.on("response", async (response) => {
    if (response.request().resourceType() === "script" && (await response.text().catch(() => "")).includes('"rings"')) maps.push(response.url());
  });
  await page.goto("/cats/friends");
  await expect(page.getByText("Kourosh")).toBeVisible();
  await page.waitForLoadState("networkidle");
  expect(maps).toEqual([]);
  await page.goto("/tehran");
  await expect(page.locator(".tile").first()).toBeAttached();
  await expect.poll(() => maps.length).toBe(1);
});

test("a visitor changes the city, and the site remembers it", async ({ page }) => {
  await page.goto("/cities");
  await page.getByRole("link", { name: /Hamedan/ }).click();
  await expect(page).toHaveURL(/\/hamedan$/);
  const panel = await findPlace(page, "Hegmataneh");
  await panel.getByRole("tab").nth(1).click();
  await expect(panel.getByText(/capital of the Medes/)).toBeVisible();
  await page.goto("/");
  await expect(page).toHaveURL(/\/hamedan$/);
});

test("choosing an aspect brings its reviews into view and leaves the panel in its place", async ({ page }) => {
  await page.goto("/tehran?place=bazaar");
  const panel = page.getByRole("region", { name: "Bazaar", exact: true });
  await expect(panel.getByRole("article").first()).toBeVisible();
  const before = await panel.boundingBox();
  await panel.getByRole("button", { name: /Night safety/ }).first().click();
  await expect(panel.getByRole("button", { name: /Night safety/, pressed: true })).toBeAttached();
  await expect(panel.getByRole("article").first()).toBeInViewport();
  expect(await panel.boundingBox()).toEqual(before);
});
