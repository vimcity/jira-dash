import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync, existsSync } from "node:fs";

const read = (path) => readFileSync(new URL(path, import.meta.url), "utf8");
const metadata = JSON.parse(read("./assets/workflow.json"));
const [header, ...events] = read("./assets/workflow.cast")
  .trim()
  .split("\n")
  .map(JSON.parse);

test("the recording is actual application output, not the earlier mockup", () => {
  assert.equal(header.source.kind, "real-tui");
  assert.equal(header.source.fixtures, "docs/demo/record.py");
  assert.match(header.source.commit, /^[a-f0-9]{40}$/);
  assert.equal(metadata.sourceCommit, header.source.commit);
  const output = events
    .filter((event) => event[1] === "o")
    .map((event) => event[2])
    .join("");
  for (const text of [
    "██████╗  █████╗ ███████╗██╗  ██╗",
    "All Issues",
    "Assigned to Me",
    "NOVA-128",
    "JQL",
    "Description",
    "Comments",
    "Notifications",
  ])
    assert.ok(output.includes(text), `Missing real screen: ${text}`);
  assert.ok(!output.includes("\ufffd"), "No corrupted split UTF-8 codepoints");
  assert.ok(
    !read("./index.html").includes("terminal-sidebar"),
    "No invented sidebar",
  );
});

test("asciinema v2 geometry, theme, and ordered output events are valid", () => {
  assert.equal(header.version, 2);
  assert.match(header.title, /^Jira Dash/);
  assert.ok(metadata.duration <= 50, "Keep the full walkthrough under 50 seconds");
  assert.equal(header.width, metadata.columns);
  assert.equal(header.height, metadata.rows);
  assert.equal(header.theme.palette.split(":").length, 16);
  let previous = -1;
  for (const [seconds, kind, content] of events) {
    assert.ok(seconds >= previous);
    assert.equal(kind, "o");
    assert.equal(typeof content, "string");
    previous = seconds;
  }
  assert.equal(previous, metadata.duration);
});

test("chapters cover real recorded screens and stay within the recording", () => {
  assert.ok(metadata.chapters.length >= 1);
  assert.equal(
    new Set(metadata.chapters.map((chapter) => chapter.title)).size,
    metadata.chapters.length,
  );
  let previous = -1;
  for (const chapter of metadata.chapters) {
    assert.ok(chapter.start > previous && chapter.start < metadata.duration);
    assert.ok(chapter.description);
    previous = chapter.start;
  }
  assert.equal(metadata.verifiedEdits.subtask_assign, true);
  assert.ok(metadata.frames.some((frame) => frame.name === "subtask-assignee"));
  assert.match(metadata.data, /fictional/i);
  assert.match(metadata.reproduce, /record.py --auto/);
});

test("all local website assets and anchor destinations exist", () => {
  const html = read("./index.html");
  const ids = new Set(
    [...html.matchAll(/\bid="([^"]+)"/g)].map((match) => match[1]),
  );
  for (const [, attribute, value] of html.matchAll(/\b(href|src)="([^"]+)"/g)) {
    if (value.startsWith("./"))
      assert.ok(
        existsSync(new URL(value, import.meta.url)),
        `Missing ${attribute}: ${value}`,
      );
    if (value.startsWith("#") && value !== "#")
      assert.ok(ids.has(value.slice(1)), `Missing anchor: ${value}`);
  }
  assert.match(html, /application\/ld\+json/);
  assert.match(html, /href=".\/assets\/workflow\.cast" download/);
  assert.match(html, /social-card.png/);
  assert.ok(
    existsSync(new URL("./vendor/asciinema-player/LICENSE", import.meta.url)),
  );
  assert.ok(existsSync(new URL("./assets/fonts/OFL.txt", import.meta.url)));
});
