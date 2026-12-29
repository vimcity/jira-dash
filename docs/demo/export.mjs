import { chromium } from "playwright";
import { readFile, writeFile } from "node:fs/promises";

const base = process.argv[2] || "http://127.0.0.1:4173/";
const assets = new URL("../assets/", import.meta.url);
const metadata = JSON.parse(
  await readFile(new URL("workflow.json", assets), "utf8"),
);
const browser = await chromium.launch({
  headless: true,
  ...(process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH
    ? { executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH }
    : {}),
});
try {
  const page = await browser.newPage({
    viewport: { width: 1440, height: 1100 },
    deviceScaleFactor: 1,
  });
  await page.goto(base, { waitUntil: "networkidle" });
  await page.evaluate(async () => {
    await document.fonts.load('14px "Jira Demo Mono"');
    const target = document.createElement("div");
    target.id = "capture-target";
    target.style.width = "1200px";
    document.body.append(target);
    window.capturePlayer = AsciinemaPlayer.create(
      "./assets/workflow.cast",
      target,
      {
        controls: false,
        fit: "width",
        theme: "auto/asciinema",
        terminalFontFamily: "Jira Demo Mono, monospace",
        terminalFontSize: "14px",
        terminalLineHeight: 1.2,
      },
    );
    await window.capturePlayer.play();
    await window.capturePlayer.pause();
  });
  for (const frame of metadata.frames) {
    await page.evaluate(
      async (time) => window.capturePlayer.seek(time),
      frame.time,
    );
    const terminal = page.locator("#capture-target .ap-term");
    if (frame.contains) {
      await page.waitForFunction(
        (expected) =>
          document
            .querySelector("#capture-target .ap-term")
            .textContent.includes(expected),
        frame.contains,
      );
    }
    await terminal.screenshot({
      path: new URL(`${frame.name}.png`, assets).pathname,
    });
    console.log(
      `Exported ${frame.name}.png from real recording at ${frame.time}s`,
    );
  }
  const image = (
    await readFile(new URL("terminal-preview.png", assets))
  ).toString("base64");
  const socialPath = new URL("social-card.svg", assets);
  const social = (await readFile(socialPath, "utf8")).replace(
    /href="data:image\/png;base64,[^"]+"/,
    `href="data:image/png;base64,${image}"`,
  );
  await writeFile(socialPath, social);
  await page.setViewportSize({ width: 1200, height: 630 });
  await page.goto(new URL("assets/social-card.svg", base).href, {
    waitUntil: "networkidle",
  });
  await page.screenshot({ path: new URL("social-card.png", assets).pathname });
} finally {
  await browser.close();
}
