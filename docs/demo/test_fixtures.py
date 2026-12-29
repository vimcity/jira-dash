"""Exercise the demo fixture over actual loopback HTTP using only the stdlib."""

import datetime as dt
import http.server
import json
import threading
import unittest
from urllib.error import HTTPError
from urllib.parse import urlencode
from urllib.request import ProxyHandler, Request, build_opener

from fixtures import make_fixture_server


class FixtureServerTests(unittest.TestCase):
    def setUp(self):
        self.server = self.start_server()
        # Never use an environment-configured HTTP proxy, even for these tests.
        self.http = build_opener(ProxyHandler({}))

    def start_server(self):
        server = make_fixture_server()
        self.assertIsInstance(server, http.server.ThreadingHTTPServer)
        self.assertEqual(server.server_address[0], "127.0.0.1")
        self.assertGreater(server.server_port, 0)
        thread = threading.Thread(target=server.serve_forever,
                                  kwargs={"poll_interval": 0.01}, daemon=True)
        thread.start()

        def close():
            server.shutdown()
            server.server_close()
            thread.join(timeout=2)
            self.assertFalse(thread.is_alive())

        self.addCleanup(close)
        return server

    def request(self, path, method="GET", payload=None, status=200, server=None,
                raw=None, headers=None):
        server = server or self.server
        data = raw if raw is not None else json.dumps(payload).encode() if payload is not None else None
        request = Request("http://127.0.0.1:" + str(server.server_port) + path,
                          data=data, method=method,
                          headers=headers or {"Content-Type": "application/json"})
        try:
            response = self.http.open(request, timeout=3)
        except HTTPError as error:
            response = error
        with response:
            self.assertEqual(response.status, status, path)
            self.assertEqual(response.headers.get_content_type(), "application/json")
            result = json.loads(response.read())
        if status >= 400:
            self.assertIn("error", result)
        return result

    def test_factory_is_bound_but_not_serving_and_fresh_instances(self):
        bound = make_fixture_server()
        try:
            self.assertIsInstance(bound, http.server.ThreadingHTTPServer)
            self.assertEqual(bound.server_address[0], "127.0.0.1")
            self.assertEqual(bound.fixture.started_at.tzinfo, dt.timezone.utc)
        finally:
            bound.server_close()  # No shutdown(): serve_forever was never started.
        second = self.start_server()
        self.request("/api/issues/NOVA-128", "PUT", {"summary": "An isolated edit"})
        self.assertEqual(self.request("/api/issues/NOVA-128", server=second)["summary"],
                         "Polish the onboarding experience")
        self.assertNotEqual(second.fixture.snapshot()["NOVA-128"]["summary"],
                            self.server.fixture.snapshot()["NOVA-128"]["summary"])

    def test_initial_dtos_parent_subtask_links_and_startup_routes(self):
        issues = self.request("/api/issues/?limit=150")
        self.assertEqual([issue["key"] for issue in issues],
                         ["NOVA-128", "NOVA-127", "NOVA-126", "NOVA-125", "NOVA-124", "NOVA-123"])
        self.assertEqual(len({issue["description"] for issue in issues}), 6)
        self.assertEqual(self.request("/api/config")["jira_project_key"], "NOVA")
        self.assertEqual(self.request("/health"), {"jira": "connected"})
        self.assertEqual(self.request("/api/team/project-key"), {"project_key": "NOVA"})
        self.assertEqual(self.request("/api/users/me"), self.server.fixture.me)
        self.assertEqual(self.server.fixture.me["display_name"], "Jordan Lee")
        self.assertEqual([user["display_name"] for user in self.request("/api/team/members")],
                         ["Jordan Lee", "Alex Chen", "Morgan Bell", "Sam Rivera"])
        for path in ("/api/sprints/active", "/api/sprints/24"):
            self.assertEqual(self.request(path)["id"], "24")
        self.assertEqual(len(self.request("/api/sprints/?state=active")), 1)
        self.assertEqual(self.request("/api/sprints/?state=closed"), [])
        self.assertEqual(self.request("/api/sprints/24/issues"), issues)
        self.assertEqual(self.request("/api/epics/")[0]["key"], "NOVA-100")
        self.assertEqual(self.request("/api/epics/NOVA-100")["summary"], "A calmer workspace")
        self.assertEqual(self.request("/api/epics/NOVA-100/issues"), issues)
        parent = self.request("/api/issues/NOVA-128")
        children = self.request("/api/issues/NOVA-128/subtasks")
        self.assertEqual(parent["subtasks"], ["NOVA-130", "NOVA-131"])
        self.assertEqual([child["key"] for child in children], parent["subtasks"])
        self.assertNotEqual(children[0]["description"], children[1]["description"])
        for child in children:
            self.assertEqual(child["parent_key"], parent["key"])
            self.assertEqual(child["parent_summary"], parent["summary"])
            self.assertEqual(child["issue_type"]["name"], "Sub-task")
            self.assertTrue(child["issue_type"]["subtask"])
            self.assertEqual(self.request("/api/issues/" + child["key"]), child)
            self.assertEqual(self.request("/api/issues/" + child["key"] + "/subtasks"), [])
        self.assertEqual(len(self.server.fixture.snapshot()), 8)

    def test_option_wrappers_and_recognized_editable_field_metadata(self):
        labels = self.request("/api/team/labels")
        self.assertEqual(set(labels), {"labels"})
        self.assertIn("demo-ready", labels["labels"])
        components = self.request("/api/issues/NOVA-128/available-components")
        self.assertEqual(set(components), {"components"})
        self.assertEqual([(item["id"], item["name"]) for item in components["components"]],
                         [("10", "Platform"), ("11", "Experience"), ("12", "Documentation")])
        versions = self.request("/api/issues/NOVA-128/available-fix-versions")
        self.assertEqual(set(versions), {"versions"})
        self.assertEqual([item["name"] for item in versions["versions"]], ["1.0", "1.1"])
        fields = self.request("/api/issues/NOVA-128/editable-fields")
        self.assertEqual([(field["id"], field["name"], field["type"]) for field in fields],
                         [("priority", "Priority", "priority"),
                          ("customfield_10016", "Story Points", "number"),
                          ("summary", "Summary", "string")])
        self.assertEqual([value["value"] for value in fields[0]["allowed_values"]],
                         ["Highest", "High", "Medium", "Low"])
        self.assertEqual(fields[1]["value"], 5)
        self.assertEqual(fields[2]["value"], "Polish the onboarding experience")

    def test_standard_edits_persist_in_get_query_snapshot_and_subtasks(self):
        payload = {"summary": "A welcoming first launch", "description": "Updated acceptance criteria",
                   "labels": ["onboarding", "demo-ready"], "components": ["Experience"],
                   "assignee": "alex chen", "story_points": 8, "flagged": True}
        updated = self.request("/api/issues/NOVA-128", "PUT", payload)
        for field in ("summary", "description", "labels", "components", "story_points", "flagged"):
            self.assertEqual(updated[field], payload[field])
        self.assertEqual(updated["assignee"]["display_name"], "Alex Chen")
        self.assertEqual(self.request("/api/issues/NOVA-128"), updated)
        self.assertEqual(self.request("/api/issues/")[0], updated)
        self.assertEqual(self.server.fixture.snapshot()["NOVA-128"], updated)
        self.assertEqual(self.request("/api/issues/NOVA-128/subtasks")[0]["parent_summary"], payload["summary"])
        child = self.request("/api/issues/NOVA-130", "PUT", {"summary": "Keep setup focused"})
        self.assertEqual(self.request("/api/issues/NOVA-130"), child)
        self.assertEqual(self.request("/api/issues/NOVA-128/subtasks")[0]["summary"], "Keep setup focused")
        self.assertEqual(self.server.fixture.snapshot()["NOVA-130"]["summary"], "Keep setup focused")
        self.assertEqual(self.request("/api/issues/NOVA-126")["labels"], ["experience", "release-1.0"])
        cleared = self.request("/api/issues/NOVA-128", "PUT", {"assignee": "", "story_points": None, "labels": []})
        self.assertIsNone(cleared["assignee"])
        self.assertIsNone(cleared["story_points"])
        self.assertEqual(cleared["labels"], [])

    def test_actual_component_and_generic_field_payloads_persist(self):
        updated = self.request("/api/issues/NOVA-128/components", "PUT", {"component_ids": ["11", "12"]})
        self.assertEqual(updated["components"], ["Experience", "Documentation"])
        for field_id, value, dto_field, expected in (
            ("customfield_10016", 13, "story_points", 13),
            ("priority", {"id": "4"}, "priority", {"id": "4", "name": "Low"}),
            ("summary", "An even calmer welcome", "summary", "An even calmer welcome"),
        ):
            with self.subTest(field=field_id):
                updated = self.request("/api/issues/NOVA-128/fields/" + field_id, "PUT", {"value": value})
                self.assertEqual(updated[dto_field], expected)
                self.assertEqual(updated["custom_fields"][field_id], expected)
                self.assertEqual(self.request("/api/issues/NOVA-128"), updated)
                self.assertEqual(self.server.fixture.snapshot()["NOVA-128"], updated)
                fields = self.request("/api/issues/NOVA-128/editable-fields")
                self.assertEqual(next(field for field in fields if field["id"] == field_id)["value"], expected)
        self.assertEqual(updated["components"], ["Experience", "Documentation"])
        self.request("/api/issues/NOVA-128/fields/customfield_10016", "PUT", {"value": None})
        self.assertIsNone(self.request("/api/issues/NOVA-128")["story_points"])

    def test_create_subtask_comment_and_transition(self):
        child = self.request("/api/issues/NOVA-128/subtasks", "POST", {"summary": "Review the welcome copy"})
        self.assertEqual(child["key"], "NOVA-132")
        self.assertTrue(child["issue_type"]["subtask"])
        self.assertEqual(child["parent_key"], "NOVA-128")
        self.assertEqual(self.request("/api/issues/NOVA-132"), child)
        self.assertIn(child["key"], self.request("/api/issues/NOVA-128")["subtasks"])
        self.assertEqual(self.request("/api/issues/NOVA-128/subtasks")[-1], child)
        self.assertNotIn(child["key"], [issue["key"] for issue in self.request("/api/issues/")])
        comment = self.request("/api/issues/NOVA-132/comments", "POST", {"comment": "Ready for another look."})
        self.assertEqual(comment["body"], "Ready for another look.")
        self.assertEqual(comment["author"], self.server.fixture.me)
        self.assertEqual(self.request("/api/issues/NOVA-132/comments"), [comment])
        transitions = self.request("/api/issues/NOVA-132/transitions")
        self.assertEqual([item["id"] for item in transitions], ["31", "41"])
        updated = self.request("/api/issues/NOVA-132/transitions", "POST", {"transition_id": "41"})
        self.assertEqual(updated["status"]["name"], "Done")
        self.assertEqual(self.server.fixture.snapshot()["NOVA-132"], updated)
        self.assertEqual(self.request("/api/issues/NOVA-132/changelog")[-1]["ToText"], "Done")

    def test_only_known_canned_demo_jql_filters(self):
        cases = (
            ("project = NOVA AND issuetype not in subTaskIssueTypes() ORDER BY updated DESC", 6),
            ("project = NOVA AND assignee = currentUser() AND sprint in (24) AND issuetype not in subTaskIssueTypes() ORDER BY updated DESC", 3),
            ("project = NOVA AND reporter = currentUser() AND issuetype not in subTaskIssueTypes() ORDER BY updated DESC", 3),
            ('project = NOVA AND status = "In Progress" ORDER BY updated DESC', 2),
            ("assignee = currentUser() AND issuetype in subTaskIssueTypes() AND sprint in openSprints() ORDER BY updated DESC", 2),
        )
        for jql, count in cases:
            with self.subTest(jql=jql):
                issues = self.request("/api/issues/?" + urlencode({"jql": jql, "limit": 150}))
                self.assertEqual(len(issues), count)
        self.request("/api/issues/?" + urlencode({"jql": "project = REAL"}), status=400)
        self.request("/api/issues/?limit=nope", status=400)
        self.assertEqual(len(self.request("/api/issues/?limit=2")), 2)

    def test_bad_payloads_are_json_errors_and_transactional(self):
        before = self.server.fixture.snapshot()
        cases = (
            ("/api/issues/NOVA-128", "PUT", {"summary": "Must not persist", "unknown": 1}),
            ("/api/issues/NOVA-128", "PUT", {"summary": "Must not persist", "labels": "not a list"}),
            ("/api/issues/NOVA-128", "PUT", {"summary": " "}),
            ("/api/issues/NOVA-128", "PUT", {"story_points": True}),
            ("/api/issues/NOVA-128", "PUT", {"assignee": "unknown"}),
            ("/api/issues/NOVA-128", "PUT", {"components": ["Unknown"]}),
            ("/api/issues/NOVA-128/fields/customfield_10016", "PUT", {"value": "8"}),
            ("/api/issues/NOVA-128/fields/customfield_10016", "PUT", {"value": 1.5}),
            ("/api/issues/NOVA-128/fields/customfield_10016", "PUT", {"value": -1}),
            ("/api/issues/NOVA-128/fields/priority", "PUT", {"value": {"id": "999"}}),
            ("/api/issues/NOVA-128/components", "PUT", {"component_ids": ["999"]}),
            ("/api/issues/NOVA-128/subtasks", "POST", {"summary": ""}),
            ("/api/issues/NOVA-130/subtasks", "POST", {"summary": "Nested subtask"}),
            ("/api/issues/NOVA-128/comments", "POST", {"body": "Wrong client payload"}),
            ("/api/issues/NOVA-128/transitions", "POST", {"transition_id": "999"}),
        )
        for path, method, payload in cases:
            with self.subTest(path=path, payload=payload):
                self.request(path, method, payload, status=400)
                self.assertEqual(self.server.fixture.snapshot(), before)
        for raw in (b"{", b"[]", b"null", b"{}", b"\xff"):
            with self.subTest(raw=raw):
                self.request("/api/issues/NOVA-128", "PUT", raw=raw, status=400)
        self.request("/api/issues/NOVA-128", "PUT", status=400)
        self.request("/api/users/me", headers={"Authorization": "Bearer forbidden-demo-token"}, status=400)
        self.assertEqual(self.server.fixture.snapshot(), before)

    def test_unknown_routes_keys_and_writes_fail_without_fallback(self):
        for path in ("/missing", "/api/issues/NOVA-999", "/api/issues/NOVA-999/comments",
                     "/api/issues/NOVA-999/available-components", "/api/issues/NOVA-128/missing",
                     "/api/sprints/999", "/api/epics/NOVA-999"):
            with self.subTest(path=path):
                self.request(path, status=404)
        for method, path, status in (
            ("PUT", "/api/issues/NOVA-999", 404),
            ("PUT", "/api/issues/NOVA-128/fields/unknown", 404),
            ("POST", "/api/issues/NOVA-128/missing", 404),
            ("POST", "/api/issues/NOVA-128", 405),
            ("PUT", "/api/issues/NOVA-128/comments", 405),
            ("DELETE", "/api/issues/NOVA-128", 405),
            ("PATCH", "/api/config", 405),
            ("GET", "/api/issues/NOVA-128/fields/summary", 405),
        ):
            with self.subTest(method=method, path=path):
                payload = {"summary": "No write"} if method in ("PUT", "POST", "PATCH") else None
                self.request(path, method, payload, status=status)
        self.request("/missing", "POST", status=404)
        self.request("/api/config", "PUT", status=405)

    def test_snapshot_and_current_user_have_no_aliased_objects(self):
        snapshot = self.server.fixture.snapshot()
        original = self.server.fixture.snapshot()
        snapshot["NOVA-128"]["summary"] = "Not a real edit"
        snapshot["NOVA-128"]["assignee"]["display_name"] = "Not Jordan"
        snapshot["NOVA-128"]["labels"].append("not-real")
        snapshot["NOVA-128"]["subtasks"].clear()
        snapshot["NOVA-128"]["custom_fields"]["priority"]["name"] = "Not High"
        me = self.server.fixture.me
        me["display_name"] = "Not the current user"
        self.assertEqual(self.server.fixture.snapshot(), original)
        self.assertEqual(self.request("/api/users/me")["display_name"], "Jordan Lee")
        self.request("/api/issues/NOVA-128/fields/priority", "PUT", {"value": {"id": "4"}})
        self.request("/api/issues/NOVA-128", "PUT", {"labels": ["only-this-issue"]})
        self.assertEqual(self.request("/api/issues/NOVA-126"), original["NOVA-126"])
        self.assertEqual(self.request("/api/issues/NOVA-130"), original["NOVA-130"])
        options = self.request("/api/issues/NOVA-128/editable-fields")[0]["allowed_values"]
        self.assertEqual(options[1]["name"], "High")


if __name__ == "__main__":
    unittest.main()
