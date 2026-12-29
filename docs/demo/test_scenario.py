"""Validate the recording recipe without launching a TUI or touching user data."""

import copy
import unittest

from fixtures import make_fixture_server
from record import (
    CHAPTERS,
    DURATION,
    FRAMES,
    NEW_SUBTASK,
    SUBTASK_ASSIGNEE,
    SUBTASK_SUFFIX,
    TITLE_SUFFIX,
    automated_keys,
    verify_edits,
)


class ScenarioTests(unittest.TestCase):
    def setUp(self):
        self.server = make_fixture_server()
        self.addCleanup(self.server.server_close)
        self.before = self.server.fixture.snapshot()

    def test_timeline_and_captures_are_inside_recording(self):
        steps = automated_keys()
        self.assertEqual(steps, sorted(steps, key=lambda item: item[0]))
        self.assertTrue(
            all(
                0 < time < DURATION and isinstance(keys, bytes) and keys
                for time, keys in steps
            )
        )
        self.assertEqual(len({frame["name"] for frame in FRAMES}), len(FRAMES))
        self.assertTrue(
            all(0 < frame["time"] < DURATION and frame["contains"] for frame in FRAMES)
        )
        self.assertEqual(
            [c["start"] for c in CHAPTERS], sorted(c["start"] for c in CHAPTERS)
        )
        self.assertTrue(
            all(0 < c["start"] < DURATION and c["screen"] for c in CHAPTERS)
        )

    def test_unchanged_fixtures_cannot_masquerade_as_successful_edits(self):
        with self.assertRaisesRegex(RuntimeError, "Demo edits did not persist"):
            verify_edits(self.before, self.server.fixture.snapshot())

    def test_all_meaningful_edits_are_required_and_either_existing_child_can_be_renamed(
        self,
    ):
        after = copy.deepcopy(self.before)
        parent = after["NOVA-128"]
        parent["summary"] += TITLE_SUFFIX
        parent["labels"].append("onboarding")
        parent["components"].append("Experience")
        parent["priority"]["name"] = "Medium"
        parent["story_points"] = 8
        after["NOVA-131"]["summary"] += SUBTASK_SUFFIX
        after["NOVA-131"]["assignee"] = {"name": SUBTASK_ASSIGNEE}

        after["NOVA-132"] = {
            **copy.deepcopy(after["NOVA-130"]),
            "key": "NOVA-132",
            "summary": NEW_SUBTASK,
        }
        self.assertTrue(all(verify_edits(self.before, after).values()))
        after["NOVA-131"]["assignee"] = None
        with self.assertRaisesRegex(RuntimeError, "subtask_assign"):
            verify_edits(self.before, after)
        after["NOVA-131"]["assignee"] = {"name": SUBTASK_ASSIGNEE}
        parent["story_points"] = 5
        with self.assertRaisesRegex(RuntimeError, "story_points"):
            verify_edits(self.before, after)


if __name__ == "__main__":
    unittest.main()
