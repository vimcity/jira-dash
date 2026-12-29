# Website and demo

The [project site](https://vimcity.github.io/jira-dash/) is a static site in this
directory. Its demo and screenshots come from the real TUI using fictional data.

## Preview

From the repository root:

```sh
python3 -m http.server 4173 --bind 127.0.0.1 --directory docs
```

Open <http://127.0.0.1:4173/>. No frontend build or Jira access is required.

## Update the demo

Run `python3 docs/demo/record.py --auto` in a terminal. It builds the Go app,
records it at 2× playback speed, and verifies edits (including subtask
assignment) against a temporary loopback fixture API.
Do not record against live Jira. The chapter and frame times live in
[`assets/workflow.json`](assets/workflow.json).

With the preview server running:

```sh
npm ci --prefix docs
npm exec --prefix docs -- playwright install chromium
npm run capture:frames --prefix docs
npm test --prefix docs
npm run test:browser --prefix docs
python3 -B -m unittest discover -s docs/demo
```

## Publish on GitHub Pages

Once the repo is public and the site files are on `main`, choose **Settings →
Pages → Deploy from a branch → `main` → `/docs`**, then save. Once it loads,
set the repository's **About → Website** to `https://vimcity.github.io/jira-dash/`.

## Credits

[asciinema player](vendor/asciinema-player/README.md) (Apache-2.0) and a subset
of JetBrainsMono Nerd Font ([SIL OFL](assets/fonts/OFL.txt)). The GitHub mark is
from [Primer Octicons](https://github.com/primer/octicons/blob/v19.15.3/icons/mark-github-16.svg)
([MIT](assets/github-mark.LICENSE)).
