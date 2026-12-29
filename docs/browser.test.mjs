import test from "node:test";
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { resolve, extname, sep } from "node:path";
import { chromium } from "playwright";
import AxeBuilder from "@axe-core/playwright";

const root = fileURLToPath(new URL(".", import.meta.url));
const recording = JSON.parse(
  await readFile(new URL("./assets/workflow.json", import.meta.url), "utf8"),
);
const mime = {
  ".html": "text/html",
  ".css": "text/css",
  ".js": "text/javascript",
  ".mjs": "text/javascript",
  ".json": "application/json",
  ".woff2": "font/woff2",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".cast": "application/x-asciicast",
};

test("actual TUI recording playback, assets, accessibility, and responsive layouts", async (t) => {
  const mount = "/jira-dash";
  const server = createServer(async (request, response) => {
    const pathname = new URL(request.url, "http://localhost").pathname;
    if (!pathname.startsWith(`${mount}/`)) {
      response.writeHead(404).end();
      return;
    }
    const path = resolve(
      root,
      "." + pathname.slice(mount.length).replace(/\/$/, "/index.html"),
    );
    if (!path.startsWith(root.endsWith(sep) ? root : root + sep)) {
      response.writeHead(403).end();
      return;
    }
    try {
      response
        .writeHead(200, {
          "Content-Type": mime[extname(path)] || "application/octet-stream",
        })
        .end(await readFile(path));
    } catch {
      response.writeHead(404).end();
    }
  });
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  t.after(() => new Promise((resolve) => server.close(resolve)));
  const browser = await chromium.launch({
    headless: true,
    ...(process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH
      ? { executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH }
      : {}),
  });
  t.after(() => browser.close());
  const context = await browser.newContext({
    viewport: { width: 1440, height: 1000 },
    permissions: ["clipboard-read", "clipboard-write"],
  });
  const page = await context.newPage();
  const errors = [];
  const failedResponses = [];
  const externalRequests = [];
  const base = `http://127.0.0.1:${server.address().port}${mount}`;
  page.on("pageerror", (error) => errors.push(error.message));
  page.on("response", (response) => {
    if (response.status() >= 400) failedResponses.push(response.url());
  });
  page.on("request", (request) => {
    if (!request.url().startsWith(base)) externalRequests.push(request.url());
  });
  await page.goto(`${base}/`, { waitUntil: "networkidle" });
  const screen = page.locator("#player .ap-term");
  const text = () => screen.textContent();
  const accessible = async () => {
    const result = await new AxeBuilder({ page })
      .withTags(["wcag2a", "wcag2aa", "wcag21aa"])
      .analyze();
    assert.deepEqual(
      result.violations.map((v) => ({
        id: v.id,
        nodes: v.nodes.map((n) => n.target),
      })),
      [],
    );
  };

  await t.test(
    "real recording poster and native player controls load",
    async () => {
      await screen.waitFor();
      assert.match(await text(), /All Issues/);
      assert.match(await text(), /Polish the onboarding experience/);
      assert.match(await text(), /REPORTER/);
      assert.equal(await page.locator("h1").textContent(), "Jira Dash");
      assert.equal(
        await page.getByRole("button", { name: "Play", exact: true }).count(),
        1,
      );
      await accessible();
    },
  );

  await t.test(
    "chapter buttons seek to real query, detail, and inbox frames",
    async () => {
      assert.equal(
        await page.locator("[data-chapter]").count(),
        recording.chapters.length,
      );
      for (const [chapter, metadata] of recording.chapters.entries()) {
        const expected = metadata.screen;
        const timestamp = await page.locator(`[data-chapter="${chapter}"] span`).textContent();
        const [minutes, seconds] = timestamp.split(":").map(Number);
        assert.equal(minutes * 60 + seconds, Math.floor(metadata.start));
        await page.locator(`[data-chapter="${chapter}"]`).click();
        await page.waitForFunction(
          (expected) =>
            document
              .querySelector("#player .ap-term")
              .textContent.includes(expected),
          expected,
        );
        assert.ok((await text()).includes(expected));
        if (metadata.title === "Activity inbox")
          assert.match(await text(), /Morgan Bell/);
        if (metadata.title === "Themes") assert.match(await text(), /Dracula/);
        assert.equal(
          await page
            .locator(`[data-chapter="${chapter}"]`)
            .getAttribute("aria-pressed"),
          "true",
        );
      }
      await page.locator('[data-chapter="0"]').click();
      await page.waitForFunction(() =>
        document
          .querySelector("#player .ap-term")
          .textContent.includes("Page 1/1"),
      );
    },
  );

  await t.test("native recording play and pause controls work", async () => {
    await page.getByRole("button", { name: "Play", exact: true }).click();
    await page.getByRole("button", { name: "Pause", exact: true }).waitFor();
    await page.getByRole("button", { name: "Pause", exact: true }).click();
    assert.equal(
      await page.getByRole("button", { name: "Play", exact: true }).count(),
      1,
    );
  });

  await t.test("setup commands are visible before the demo without scrolling", async () => {
    for (const viewport of [{ width: 1366, height: 768 }, { width: 390, height: 844 }]) {
      await page.setViewportSize(viewport);
      await page.evaluate(() => window.scrollTo({ top: 0, behavior: "instant" }));
      const setup = await page.locator("#get-started").boundingBox();
      const demo = await page.locator("#demo").boundingBox();
      const header = await page.locator(".site-header").boundingBox();
      assert.ok(header.height <= 64, `Tall header at ${viewport.width}px`);
      assert.ok(setup.y >= 0 && setup.y + setup.height <= demo.y);
      assert.ok(demo.y <= (viewport.width > 680 ? 275 : 430), `Demo starts too far down at ${viewport.width}px`);
    }
  });

  await t.test(
    "actual captures, copy commands, and downloads are available without external requests",
    async () => {
      await page.locator("#copy-setup").click();
      await page.waitForFunction(
        () => document.querySelector("#copy-feedback").textContent.length > 0,
      );
      assert.match(
        await page.locator("#copy-feedback").textContent(),
        /Copied/,
      );
      assert.equal(
        await page.evaluate(() => navigator.clipboard.readText()),
        await page.locator("#setup-commands").textContent(),
      );
      for (const asset of [
        "terminal-preview.png",
        "views.png",
        "query.png",
        "subtasks.png",
        "subtask-assignee.png",
        "inbox.png",
        "social-card.png",
        "workflow.cast",
        "workflow.json",
      ]) {
        assert.equal(
          (await context.request.get(`${base}/assets/${asset}`)).status(),
          200,
          asset,
        );
      }
      assert.deepEqual(errors, []);
      assert.deepEqual(failedResponses, []);
      assert.deepEqual(externalRequests, []);
    },
  );

  await t.test(
    "layouts do not overflow and remain accessible from 320px to desktop",
    async () => {
      for (const width of [320, 390, 580, 768, 1024, 1440]) {
        await page.setViewportSize({ width, height: 900 });
        await page.waitForFunction(
          () => document.documentElement.scrollWidth <= innerWidth,
        );
        assert.equal(
          await page.evaluate(
            () => document.documentElement.scrollWidth <= innerWidth,
          ),
          true,
          `Overflow at ${width}px`,
        );
        if (width === 768 || width === 1440) {
          const tops = await page.locator(".feature-capture").evaluateAll(
            (captures) => captures.map((capture) => capture.getBoundingClientRect().top),
          );
          assert.equal(tops[0], tops[1], `First screenshot row at ${width}px`);
          assert.equal(tops[2], tops[3], `Second screenshot row at ${width}px`);
        }
      }
      await accessible();
      await page.setViewportSize({ width: 390, height: 844 });
      await accessible();
    },
  );

  await t.test(
    "actual screenshot and setup remain available without JavaScript",
    async () => {
      const noJs = await browser.newContext({
        javaScriptEnabled: false,
        viewport: { width: 390, height: 844 },
      });
      const staticPage = await noJs.newPage();
      await staticPage.goto(`${base}/`);
      assert.match(await staticPage.locator("h1").textContent(), /Jira/i);
      assert.equal(await staticPage.locator("#player img").count(), 1);
      assert.equal(await staticPage.locator("noscript a[download]").count(), 1);
      assert.equal(await staticPage.locator("#features h3").count(), 4);
      const github = staticPage
        .getByRole("navigation", { name: "Main navigation" })
        .getByRole("link", { name: "GitHub", exact: true });
      assert.equal(await github.getAttribute("href"), "https://github.com/vimcity/jira-dash");
      assert.equal(await github.locator("img").evaluate((img) => img.naturalWidth), 16);
      assert.ok(await staticPage.getByRole("heading", { name: "Install from source" }).isVisible());
      assert.match(await staticPage.locator("#setup-commands").textContent(), /go build/);
      await noJs.close();
    },
  );
});
