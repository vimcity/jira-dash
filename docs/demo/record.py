#!/usr/bin/env python3
"""Record the real Jira Dash against an isolated, mutable fictional API.

No real Jira credentials, user configuration, or existing caches reach the app.
The automated tour verifies its edits before replacing the published recording.
"""

import argparse
import codecs
import fcntl
import json
import os
from pathlib import Path
import pty
import select
import signal
import struct
import subprocess
import sys
import tempfile
import termios
import threading
import time
import tty

from fixtures import make_fixture_server

ROOT = Path(__file__).resolve().parents[2]
DURATION = 94
PLAYBACK_RATE = 2
TITLE_SUFFIX = " — ready for review"
SUBTASK_SUFFIX = " — reviewed"
NEW_SUBTASK = "Verify keyboard navigation"
SUBTASK_ASSIGNEE = "morgan bell"


def chapter(start, title, description, screen):
    return {
        "start": start,
        "title": title,
        "description": description,
        "screen": screen,
    }


CHAPTERS = [
    chapter(
        1,
        "Saved views",
        "Navigate the actual shared issue table and switch to Assigned to Me.",
        "All Issues",
    ),
    chapter(
        5.5,
        "Filtering",
        "Type in Find to narrow the visible issues, then open the matching issue.",
        "Find",
    ),
    chapter(
        11.5,
        "Edit a ticket",
        "Edit the issue title and save it through the local fixture API.",
        "Edit Title",
    ),
    chapter(
        17.5,
        "Pickers & fields",
        "Search and save labels and components, then use Jira field metadata to change priority and story points.",
        "Edit Labels",
    ),
    chapter(
        45.5,
        "Subtasks",
        "Rename, assign, and create subtasks without leaving the parent issue.",
        "Subtasks for NOVA-128",
    ),
    chapter(
        55,
        "Assign a subtask",
        "Filter assignable users, autocomplete the name with Tab, and confirm with Enter.",
        "Morgan Bell (@morgan bell)",
    ),
    chapter(72.5, "JQL", "Run an ad-hoc query over the updated fixture issues.", "JQL"),
    chapter(
        78.5,
        "Activity inbox",
        "Read the seeded fictional activity and mark it read.",
        "Notifications",
    ),
    chapter(
        84.5,
        "Themes",
        "Switch to Catppuccin Latte and back without losing the current view.",
        "Theme / Appearance",
    ),
]
FRAMES = [
    {"name": "terminal-preview", "time": 0.7, "contains": "All Issues"},
    {"name": "views", "time": 4.5, "contains": "Assigned to Me"},
    {"name": "filter", "time": 7, "contains": "onboarding"},
    {"name": "detail", "time": 10, "contains": "Description"},
    {"name": "title-editor", "time": 13, "contains": "ready for review"},
    {"name": "labels", "time": 20.5, "contains": "Edit Labels"},
    {"name": "components", "time": 27.5, "contains": "Edit Components"},
    {"name": "field-picker", "time": 32, "contains": "Edit fields"},
    {"name": "priority-picker", "time": 35, "contains": "Edit Priority"},
    {"name": "points-editor", "time": 41, "contains": "Edit Story Points"},
    {"name": "subtasks", "time": 46, "contains": "Subtasks for NOVA-128"},
    {"name": "subtask-rename", "time": 49, "contains": "Rename subtask:"},
    {"name": "subtask-assignee", "time": 55, "contains": "Morgan Bell (@morgan bell)"},
    {"name": "subtask-assigned", "time": 58, "contains": "@Morgan Bell"},
    {"name": "subtask-create", "time": 62, "contains": "Create new subtask:"},
    {"name": "comments", "time": 68, "contains": "Comments"},
    {"name": "query", "time": 75, "contains": 'status = "In Progress"'},
    {"name": "inbox", "time": 80, "contains": "Notifications"},
    {"name": "theme-picker", "time": 84.5, "contains": "Catppuccin Latte"},
    {"name": "light-theme", "time": 88, "contains": "Theme saved: Catppuccin Latte"},
]


def automated_keys():
    steps = [
        (1.5, b"j"),
        (2.5, b"k"),
        (3.5, b"t"),
        (5, b"f"),
        (6, b"onboarding"),
        (8, b"\r"),
        (9, b"v"),
        (11, b"E"),
        (12, b"\x05" + TITLE_SUFFIX.encode()),
        (14, b"\r"),
        (17, b"l"),
        (19, b"onboard"),
        (20, b"\r"),
        (22, b"\x13"),
        (24, b"C"),
        (26, b"Experience"),
        (27, b"\r"),
        (29, b"\x13"),
        (31, b"g"),
        (34, b"\r"),
        (36, b"\x1b[B"),
        (37, b"\r"),
        (39, b"P"),
        (40, b"\x05\x7f"),
        (40.5, b"8"),
        (42, b"\r"),
        (45, b"s"),
        (47, b"r"),
        (48, b"\x05" + SUBTASK_SUFFIX.encode()),
        (50, b"\r"),
        (52, b"a"),
        (53, b"morg"),
        (54.5, b"\t"),
        (56, b"\r"),
        (60, b"\x1b[B\x1b[B\r"),
        (61, NEW_SUBTASK.encode()),
        (63, b"\r"),
        (66, b"\x1b"),
        (67, b"\x04"),
        (70, b"\x1b"),
        (71, b"x"),
        (72, b"J"),
        (74, b'project = NOVA AND status = "In Progress" ORDER BY updated DESC'),
        (76, b"\r"),
        (78, b"i"),
        (81, b"a"),
        (82, b"\x1b"),
        (84, b"\x14"),
        (85, b"latte"),
        (86, b"\r"),
        (89, b"\x14"),
        (90, b"frappe"),
        (91, b"\r"),
    ]
    # The generic field-list search accepts individual key events, not a paste.
    steps.extend((33 + index * 0.1, char.encode()) for index, char in enumerate("prio"))
    return sorted(steps, key=lambda step: step[0])


def verify_edits(before, after):
    parent = after["NOVA-128"]
    checks = {
        "title": parent["summary"] == before["NOVA-128"]["summary"] + TITLE_SUFFIX,
        "labels": "onboarding" in parent["labels"],
        "components": "Experience" in parent["components"],
        "priority": parent["priority"]["name"] == "Medium",
        "story_points": parent["story_points"] == 8,
        "subtask_rename": any(
            key in after and after[key]["summary"] == issue["summary"] + SUBTASK_SUFFIX
            for key, issue in before.items()
            if issue.get("parent_key") == "NOVA-128"
        ),
        "subtask_assign": any(
            key in after
            and (original.get("assignee") or {}).get("name") != SUBTASK_ASSIGNEE
            and (after[key].get("assignee") or {}).get("name") == SUBTASK_ASSIGNEE
            for key, original in before.items()
            if original.get("parent_key") == "NOVA-128"
        ),
        "subtask_create": any(
            issue["summary"] == NEW_SUBTASK and issue.get("parent_key") == "NOVA-128"
            for issue in after.values()
        ),
    }
    failed = [name for name, passed in checks.items() if not passed]
    if failed:
        raise RuntimeError("Demo edits did not persist: " + ", ".join(failed))
    return checks


def seed_notifications(server, directory):
    directory.mkdir()
    issues = server.fixture.snapshot()
    now = server.fixture.started_at
    items = []
    for key in ["NOVA-128", "NOVA-126", "NOVA-127"]:
        issue = issues[key]
        items.append(
            {
                "key": key,
                "summary": issue["summary"],
                "status": issue["status"]["name"],
                "issue_type": issue["issue_type"]["name"],
                "url": f"http://127.0.0.1:{server.server_port}/browse/{key}",
                "updated_at": issue["updated"],
                "events": [
                    {
                        "id": "demo:" + key,
                        "kind": "comment",
                        "actor": "Morgan Bell",
                        "detail": "The latest changes are ready for review.",
                        "at": issue["updated"],
                        "read": False,
                    }
                ],
            }
        )
    (directory / "inbox.json").write_text(
        json.dumps({"epoch": int(now.timestamp()), "items": items})
    )
    (directory / "state.json").write_text(
        json.dumps(
            {
                "last_run": int(now.timestamp()),
                "in_scope": {key: True for key in issues},
                "last_status": {
                    key: issue["status"]["name"] for key, issue in issues.items()
                },
            }
        )
    )


def write_metadata(output, header, checks):
    metadata = {
        "title": "Jira Dash — actual application walkthrough",
        "format": "asciicast-v2",
        "duration": DURATION / PLAYBACK_RATE,
        "columns": header["width"],
        "rows": header["height"],
        "recording": output.name,
        "data": "Fictional, mutable local API fixtures; no real Jira data or credentials. All recorded writes affect only temporary fixture memory.",
        "capture": "Real Go application from the checked-out working tree, compiled without fixture-specific UI changes and run in a PTY, with automated playback at twice the recorded pace. Source commit identifies its base; sourceWorkingTreeDirty declares local changes.",
        "sourceCommit": header["source"]["commit"],
        "sourceWorkingTreeDirty": header["source"]["working_tree_dirty"],
        "reproduce": "python3 docs/demo/record.py --auto",
        "chapters": [
            {**item, "start": item["start"] / PLAYBACK_RATE} for item in CHAPTERS
        ],
        "frames": [{**item, "time": item["time"] / PLAYBACK_RATE} for item in FRAMES],
        "verifiedEdits": checks,
    }
    output.with_suffix(".json").write_text(json.dumps(metadata, indent=2) + "\n")


def record(output, cols, rows, automated=False):
    with tempfile.TemporaryDirectory(prefix="jira-tui-demo-") as temp:
        binary = str(Path(temp) / "jira-tui")
        subprocess.run(
            ["go", "build", "-trimpath", "-o", binary, "./tui/cmd/jira-tui/"],
            cwd=ROOT,
            check=True,
        )
        server = make_fixture_server()
        threading.Thread(target=server.serve_forever, daemon=True).start()
        before = server.fixture.snapshot()
        notify_dir = Path(temp) / "notify"
        seed_notifications(server, notify_dir)
        env = {
            "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
            "TERM": "xterm-256color",
            "COLORTERM": "truecolor",
            "LANG": "en_US.UTF-8",
            "TZ": "UTC",
            "HOME": temp,
            "XDG_CONFIG_HOME": temp + "/config",
            "XDG_CACHE_HOME": temp + "/cache",
            "JIRA_TUI_ENV_FILE": "/dev/null",
            "JIRA_BACKEND_URL": f"http://127.0.0.1:{server.server_port}",
            "JIRA_PROJECT_KEY": "NOVA",
            "JIRA_NOTIFY_DIR": str(notify_dir),
        }
        pid, fd = pty.fork()
        if pid == 0:
            fcntl.ioctl(0, termios.TIOCSWINSZ, struct.pack("HHHH", rows, cols, 0, 0))
            os.chdir(temp)
            os.execve(binary, [binary], env)
        decoder = codecs.getincrementaldecoder("utf-8")()
        old = termios.tcgetattr(sys.stdin)
        output.parent.mkdir(parents=True, exist_ok=True)
        pending = None
        checks = None
        header = {
            "version": 2,
            "width": cols,
            "height": rows,
            "title": "Jira Dash — real application recording, fictional NOVA fixture data",
            "env": {"TERM": "xterm-256color"},
            "theme": {
                "fg": "#c6d0f5",
                "bg": "#303446",
                "palette": "#232634:#e78284:#a6d189:#e5c890:#8caaee:#ca9ee6:#81c8be:#c6d0f5:#414559:#e78284:#a6d189:#e5c890:#8caaee:#babbf1:#81c8be:#c6d0f5",
            },
            "source": {
                "kind": "real-tui",
                "fixtures": "docs/demo/record.py",
                "backend": "docs/demo/fixtures.py",
                "commit": subprocess.check_output(
                    ["git", "rev-parse", "HEAD"], cwd=ROOT, text=True
                ).strip(),
                "working_tree_dirty": bool(
                    subprocess.check_output(
                        ["git", "status", "--porcelain"], cwd=ROOT, text=True
                    ).strip()
                ),
            },
        }
        try:
            with tempfile.NamedTemporaryFile(
                mode="w",
                dir=output.parent,
                prefix=".workflow-",
                suffix=".tmp",
                delete=False,
            ) as cast:
                pending = Path(cast.name)
                cast.write(json.dumps(header) + "\n")
                start = time.monotonic()
                script = automated_keys()
                tty.setraw(sys.stdin)
                while True:
                    elapsed = time.monotonic() - start
                    if automated:
                        while script and elapsed >= script[0][0]:
                            os.write(fd, script.pop(0)[1])
                        if elapsed >= DURATION:
                            checks = verify_edits(before, server.fixture.snapshot())
                            cast.write(
                                json.dumps([DURATION / PLAYBACK_RATE, "o", ""]) + "\n"
                            )
                            break
                    ready, _, _ = select.select([fd, sys.stdin], [], [], 0.02)
                    ended = False
                    for source in ready:
                        try:
                            chunk = os.read(
                                fd if source == fd else sys.stdin.fileno(), 65536
                            )
                        except OSError:
                            chunk = b""
                        if not chunk:
                            ended = True
                            break
                        if source == fd:
                            os.write(sys.stdout.fileno(), chunk)
                            cast.write(
                                json.dumps(
                                    [
                                        round(
                                            elapsed
                                            / (PLAYBACK_RATE if automated else 1),
                                            4,
                                        ),
                                        "o",
                                        decoder.decode(chunk),
                                    ]
                                )
                                + "\n"
                            )
                            cast.flush()
                        else:
                            os.write(fd, chunk)
                    if ended:
                        if automated:
                            raise RuntimeError(
                                "The TUI exited before the walkthrough completed"
                            )
                        break
            pending.replace(output)
            if automated:
                write_metadata(output, header, checks)
            print("\r\nSaved real TUI recording: " + str(output))
        except Exception:
            if pending is not None and pending.exists():
                failure = Path(tempfile.mkdtemp(prefix="jira-demo-failure-"))
                pending.replace(failure / "workflow.cast")
                (failure / "fixtures.json").write_text(
                    json.dumps(server.fixture.snapshot(), indent=2)
                )
                print(
                    "\r\nFailed capture retained privately: " + str(failure),
                    file=sys.stderr,
                )
            raise
        finally:
            termios.tcsetattr(sys.stdin, termios.TCSADRAIN, old)
            os.write(
                sys.stdout.fileno(),
                b"\x1b[?1049l\x1b[?25h\x1b[?1000l\x1b[?1002l\x1b[?1006l\x1b[?2004l",
            )
            os.close(fd)
            try:
                os.kill(pid, signal.SIGTERM)
            except ProcessLookupError:
                pass
            os.waitpid(pid, 0)
            server.shutdown()
            server.server_close()
            if pending is not None:
                pending.unlink(missing_ok=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--output", type=Path, default=ROOT / "docs/assets/workflow.cast"
    )
    parser.add_argument("--cols", type=int, default=120)
    parser.add_argument("--rows", type=int, default=30)
    parser.add_argument(
        "--auto",
        action="store_true",
        help="Record and verify the real filtering, editing, picker, subtask, JQL, inbox, and theme workflows",
    )
    args = parser.parse_args()
    record(args.output.resolve(), args.cols, args.rows, args.auto)
