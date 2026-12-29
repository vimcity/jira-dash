const $ = (selector) => document.querySelector(selector);
let player;
let chapterTimer;

try {
  const response = await fetch("./assets/workflow.json");
  if (!response.ok) throw new Error("Recording metadata is unavailable");
  const metadata = await response.json();
  $("#demo-detail").prepend(`${Math.round(metadata.duration)} sec · `);
  await document.fonts.load('14px "Jira Demo Mono"');
  const chapterButtons = metadata.chapters.map((chapter, index) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = index === 0 ? "chapter active" : "chapter";
    button.dataset.chapter = String(index);
    button.setAttribute("aria-pressed", String(index === 0));
    const number = document.createElement("span");
    number.textContent = String(index + 1).padStart(2, "0");
    button.append(number, document.createTextNode(chapter.title));
    return button;
  });
  $(".chapter-buttons").replaceChildren(...chapterButtons);
  const container = $("#player");
  container.replaceChildren();
  player = AsciinemaPlayer.create("./assets/workflow.cast", container, {
    theme: "auto/asciinema",
    autoPlay: false,
    preload: true,
    controls: true,
    fit: "width",
    poster: "npt:0.5",
    terminalFontFamily: "Jira Demo Mono, monospace",
    terminalFontSize: "14px",
    terminalLineHeight: 1.2,
    cursorMode: "steady",
    markers: metadata.chapters.map((chapter) => [chapter.start, chapter.title]),
  });

  const updateChapter = () => {
    const current = player.getCurrentTime();
    const index = Math.max(
      0,
      metadata.chapters.findLastIndex((chapter) => chapter.start <= current),
    );
    document.querySelectorAll("[data-chapter]").forEach((button) => {
      const active = Number(button.dataset.chapter) === index;
      button.classList.toggle("active", active);
      button.setAttribute("aria-pressed", String(active));
    });
  };
  player.addEventListener("playing", () => {
    clearInterval(chapterTimer);
    chapterTimer = setInterval(updateChapter, 250);
  });
  for (const event of ["pause", "ended"]) {
    player.addEventListener(event, () => {
      clearInterval(chapterTimer);
      updateChapter();
    });
  }
  document.querySelectorAll("[data-chapter]").forEach((button) => {
    button.addEventListener("click", async () => {
      await player.pause();
      await player.seek(
        metadata.chapters[Number(button.dataset.chapter)].start,
      );
      updateChapter();
    });
  });
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) player.pause();
  });
} catch (error) {
  $("#player-status").textContent =
    "Playback could not load. The captures below show the actual app; you can also download the .cast recording.";
  $(".chapter-buttons").replaceChildren();
}

$("#copy-setup").addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText($("#setup-commands").textContent);
    $("#copy-feedback").textContent =
      "Copied. Add your Jira settings to .env before running the app.";
    $("#copy-setup").innerHTML = 'Copied <span aria-hidden="true">✓</span>';
  } catch {
    $("#copy-feedback").textContent =
      "Clipboard unavailable. Select and copy the commands above.";
  }
});
