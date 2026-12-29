"""Isolated, in-memory API for recording the real TUI with fictional NOVA data.

make_fixture_server() binds IPv4 loopback on an ephemeral port; the caller starts
serve_forever() and owns shutdown()/server_close(). fixture.snapshot() returns an
independent issue-key -> full api.Issue DTO mapping under the fixture lock.

Only the canned demo/dashboard JQL strings below are supported, not general JQL.
No Jira client, credentials, configuration files, or disk storage are involved.
"""

import copy
import datetime as dt
import http.server
import json
import threading
from urllib.parse import parse_qs, unquote, urlsplit


class _FixtureError(Exception):
    def __init__(self, status, message):
        super().__init__(message)
        self.status = status


def _require(condition, message):
    if not condition:
        raise _FixtureError(400, message)


def _method(actual, *allowed):
    if actual not in allowed:
        raise _FixtureError(405, "Method not supported for this fixture route")


def _keys(payload, allowed):
    _require(isinstance(payload, dict) and bool(payload), "Expected a nonempty JSON object")
    _require(not payload.keys() - set(allowed), "Unsupported payload field")


class _Fixture:
    def __init__(self):
        self._lock = threading.RLock()
        self.started_at = dt.datetime.now(dt.timezone.utc)
        self._users = {
            name: {
                "key": name.lower(),
                "name": name.lower(),
                "email": name.lower() + "@example.invalid",
                "display_name": name,
            }
            for name in ("Jordan Lee", "Alex Chen", "Morgan Bell", "Sam Rivera")
        }
        self._me = copy.deepcopy(self._users["Jordan Lee"])
        self._sprint = {
            "id": "24", "name": "Sprint 24", "state": "active",
            "goal": "Make everyday work feel effortless",
            "start_date": self._timestamp(24 * 5),
            "end_date": self._timestamp(-24 * 9),
        }
        self._components = [
            {"id": "10", "name": "Platform", "description": "Shared workspace foundations"},
            {"id": "11", "name": "Experience", "description": "Onboarding and everyday interactions"},
            {"id": "12", "name": "Documentation", "description": "Guides and keyboard reference"},
        ]
        self._versions = [
            {"id": "1", "name": "1.0", "released": False, "archived": False},
            {"id": "2", "name": "1.1", "released": False, "archived": False},
        ]
        self._priorities = [
            {"id": "1", "name": "Highest"}, {"id": "2", "name": "High"},
            {"id": "3", "name": "Medium"}, {"id": "4", "name": "Low"},
        ]
        self._labels = ["experience", "release-1.0", "onboarding", "accessibility", "keyboard", "demo-ready"]
        rows = (
            ("NOVA-128", "Polish the onboarding experience", "Story", "In Progress", "Jordan Lee", "Alex Chen", 5),
            ("NOVA-127", "Keep command palette search responsive", "Task", "In Review", "Alex Chen", "Jordan Lee", 3),
            ("NOVA-126", "Fix low-contrast labels in dark mode", "Bug", "In Progress", "Jordan Lee", "Morgan Bell", 2),
            ("NOVA-125", "Add saved views for the release team", "Story", "To Do", "Sam Rivera", "Jordan Lee", 5),
            ("NOVA-124", "Document the keyboard shortcuts", "Task", "Done", "Alex Chen", "Jordan Lee", 3),
            ("NOVA-123", "Group related activity notifications", "Story", "To Do", "Jordan Lee", "Sam Rivera", 3),
        )
        descriptions = (
            "Give new teammates a clear path from their first launch to their first useful view.\n\nAcceptance criteria:\n* Keep setup steps short and actionable.\n* Make empty states explain the next step.\n* Preserve keyboard navigation throughout.",
            "Keep command palette results responsive while typing quickly.\n\nCache recent matches and preserve the selected command when results arrive.",
            "Improve label contrast against dark surfaces.\n\nCheck focus, selected, and disabled states with the accessibility palette.",
            "Let the release team switch between saved views without rebuilding a query.\n\nKeep view names short and support keyboard selection.",
            "Publish a concise reference for navigation, editing, and search shortcuts.\n\nInclude examples for the issue detail and command palette.",
            "Group related activity into a calmer notification feed.\n\nKeep unread markers and direct links to the relevant comment.",
        )
        self._issues = {}
        for index, row in enumerate(rows):
            key, summary, kind, status, assignee, reporter, points = row
            issue = self._new_issue(key, str(1000 + index), summary, descriptions[index],
                                    kind, status, assignee, reporter, points)
            issue["status"]["id"] = str(index)
            issue["issue_type"]["id"] = str(index)
            issue["updated"] = self._timestamp(index)
            issue["priority"] = copy.deepcopy(self._priorities[1 if index in (0, 2) else 2])
            self._sync_fields(issue)
            self._issues[key] = issue
        self._add_subtask("NOVA-128", "NOVA-130", "Simplify the setup checklist",
                          "Trim first-run setup to a few actionable steps.\n\nKeep every checklist item reachable with the keyboard.")
        self._add_subtask("NOVA-128", "NOVA-131", "Clarify the first-run empty states",
                          "Explain the next useful action when a workspace has no saved views.\n\nUse short, welcoming copy.")
        self._comments = {}
        self._changelog = {}
        for key, issue in self._issues.items():
            self._comments[key] = [
                {"id": key + "-comment", "author": copy.deepcopy(self._users["Morgan Bell"]),
                 "body": "The latest changes are ready for review. The keyboard flow feels much clearer now.",
                 "created": self._timestamp(0.5), "updated": self._timestamp(0.5)},
                {"id": key + "-reply", "author": self.me,
                 "body": "Thanks! I will check the empty states and finish the setup checklist.",
                 "created": self._timestamp(0.2), "updated": self._timestamp(0.2)},
            ]
            self._changelog[key] = [
                {"ID": key + "-status", "Author": copy.deepcopy(self._users["Alex Chen"]),
                 "Field": "status", "FromText": "To Do", "ToText": issue["status"]["name"],
                 "Created": self._timestamp(1)}
            ]
        self._next_key = 132
        self._queries = self._canned_queries()

    @property
    def me(self):
        with self._lock:
            return copy.deepcopy(self._me)

    def snapshot(self):
        with self._lock:
            return copy.deepcopy(self._issues)

    def _timestamp(self, hours=0):
        return (self.started_at - dt.timedelta(hours=hours)).isoformat().replace("+00:00", "Z")

    def _new_issue(self, key, issue_id, summary, description, kind, status, assignee, reporter, points):
        issue = {
            "key": key, "id": issue_id, "summary": summary, "description": description,
            "status": {"id": "3", "name": status,
                       "category": "done" if status == "Done" else "new" if status == "To Do" else "In Progress"},
            "priority": copy.deepcopy(self._priorities[2]),
            "issue_type": {"id": "5" if kind == "Sub-task" else "1", "name": kind, "subtask": kind == "Sub-task"},
            "assignee": copy.deepcopy(self._users[assignee]),
            "reporter": copy.deepcopy(self._users[reporter]),
            "created": self._timestamp(24 * 8), "updated": self._timestamp(),
            "story_points": points, "labels": ["experience", "release-1.0"],
            "flagged": False, "components": ["Platform"],
            "fix_versions": copy.deepcopy(self._versions[:1]),
            "sprint_id": "24", "sprint_name": "Sprint 24",
            "epic_key": "NOVA-100", "epic_name": "A calmer workspace",
            "parent_key": "", "parent_summary": "", "subtasks": [],
            "linked_issues": [], "attachments": [],
        }
        self._sync_fields(issue)
        return issue

    @staticmethod
    def _sync_fields(issue):
        issue["custom_fields"] = {
            "summary": issue["summary"],
            "priority": copy.deepcopy(issue["priority"]),
            "customfield_10016": issue["story_points"],
        }

    def _add_subtask(self, parent_key, key, summary, description=""):
        parent = self._issues[parent_key]
        issue = self._new_issue(key, str(1000 + int(key.split("-")[1])), summary,
                                description, "Sub-task", "To Do", "Jordan Lee", "Jordan Lee", None)
        issue["parent_key"] = parent_key
        issue["parent_summary"] = parent["summary"]
        self._issues[key] = issue
        parent["subtasks"].append(key)
        return issue

    @staticmethod
    def _normalize_jql(jql):
        return " ".join(jql.lower().split())

    def _canned_queries(self):
        # Explicit finite templates from the default dashboards and recording.
        # Unknown expressions fail rather than being treated as a general parser.
        queries = {"": "main"}
        exclusion = "issuetype not in subTaskIssueTypes()"
        scopes = ("sprint in openSprints()", "sprint in (24)", "sprint = 24")
        templates = [
            ("project = NOVA", "main"),
            ("project = NOVA AND " + exclusion, "main"),
            ('project = NOVA AND status = "In Progress"', "progress"),
            ('status = "In Progress"', "progress"),
        ]
        for project in ("", "project = NOVA AND "):
            for field, mode in (("assignee", "assigned"), ("reporter", "reported")):
                base = project + field + " = currentUser()"
                templates.extend(((base, mode), (base + " AND " + exclusion, mode)))
                for scope in scopes:
                    templates.append((base + " AND " + scope + " AND " + exclusion, mode))
            for scope in scopes:
                templates.append((project + scope + " AND " + exclusion, "main"))
                templates.append((project + "assignee = currentUser() AND issuetype in subTaskIssueTypes() AND " + scope, "subtasks"))
        for template, mode in templates:
            for ordering in ("", " ORDER BY updated DESC", " ORDER BY created DESC"):
                queries[self._normalize_jql(template + ordering)] = mode
        return queries

    def _list_issues(self, query):
        _require(not query.keys() - {"jql", "limit", "status", "assignee"}, "Unsupported issue query parameter")
        mode = self._queries.get(self._normalize_jql(query.get("jql", [""])[0]))
        _require(mode is not None, "Only canned demo JQL queries are supported")
        issues = [issue for issue in self._issues.values()
                  if issue["issue_type"]["subtask"] == (mode == "subtasks")]
        if mode in ("assigned", "subtasks"):
            issues = [issue for issue in issues if issue["assignee"] and issue["assignee"]["key"] == self._me["key"]]
        if mode == "reported":
            issues = [issue for issue in issues if issue["reporter"]["key"] == self._me["key"]]
        if mode == "progress":
            issues = [issue for issue in issues if issue["status"]["name"] == "In Progress"]
        if "status" in query:
            issues = [issue for issue in issues if issue["status"]["name"] == query["status"][0]]
        if "assignee" in query:
            issues = [issue for issue in issues if issue["assignee"] and issue["assignee"]["name"] == query["assignee"][0]]
        try:
            limit = int(query.get("limit", ["150"])[0])
        except ValueError:
            raise _FixtureError(400, "Invalid issue limit") from None
        _require(limit >= 0, "Invalid issue limit")
        return issues[:limit]

    def _editable_fields(self, issue):
        return [
            {"id": "priority", "name": "Priority", "type": "priority", "required": True,
             "value": issue["priority"],
             "allowed_values": [{**priority, "value": priority["name"]} for priority in self._priorities]},
            {"id": "customfield_10016", "name": "Story Points", "type": "number", "required": False,
             "value": issue["story_points"]},
            {"id": "summary", "name": "Summary", "type": "string", "required": True,
             "value": issue["summary"]},
        ]

    @staticmethod
    def _transitions():
        return [
            {"id": "31", "name": "Start Progress", "to": {"id": "3", "name": "In Progress", "category": "In Progress"}},
            {"id": "41", "name": "Done", "to": {"id": "4", "name": "Done", "category": "done"}},
        ]

    def _validate_updates(self, payload):
        _keys(payload, ("summary", "description", "labels", "components", "assignee", "story_points", "flagged", "priority"))
        result = copy.deepcopy(payload)
        for name, value in payload.items():
            if name in ("summary", "description"):
                _require(isinstance(value, str) and (name != "summary" or bool(value.strip())), "Invalid " + name)
            elif name in ("labels", "components"):
                _require(isinstance(value, list) and all(isinstance(item, str) and item.strip() for item in value), "Invalid " + name)
                if name == "components":
                    _require(all(item in {component["name"] for component in self._components} for item in value), "Unknown component")
            elif name == "assignee":
                _require(isinstance(value, str), "Assignee must be a username")
                user = next((user for user in self._users.values() if user["name"] == value), None)
                _require(value == "" or user is not None, "Unknown assignee")
                result[name] = copy.deepcopy(user)
            elif name == "story_points":
                _require(value is None or (type(value) is int and value >= 0), "Story points must be a nonnegative integer or null")
            elif name == "flagged":
                _require(type(value) is bool, "Flagged must be a boolean")
            elif name == "priority":
                _require(isinstance(value, dict) and set(value) == {"id"}, "Priority must contain an id")
                priority = next((item for item in self._priorities if item["id"] == value["id"]), None)
                _require(priority is not None, "Unknown priority")
                result[name] = copy.deepcopy(priority)
        return result

    def _update(self, issue, payload):
        changes = self._validate_updates(payload)  # Validate everything before mutating.
        now = dt.datetime.now(dt.timezone.utc).isoformat().replace("+00:00", "Z")
        for field, value in changes.items():
            old = issue[field]
            if old != value:
                self._changelog[issue["key"]].append({
                    "ID": issue["key"] + "-change-" + str(len(self._changelog[issue["key"]])),
                    "Author": self.me, "Field": field, "FromText": str(old),
                    "ToText": str(value), "Created": now,
                })
            issue[field] = value
        issue["updated"] = now
        self._sync_fields(issue)
        for key in issue["subtasks"]:
            self._issues[key]["parent_summary"] = issue["summary"]
        return issue

    def dispatch(self, method, path, query, payload):
        with self._lock:
            return copy.deepcopy(self._dispatch(method, path, query, payload))

    def _dispatch(self, method, path, query, payload):
        fixed = {
            "/api/config": {"jira_url": "https://jira.example.invalid", "jira_project_key": "NOVA"},
            "/api/users/me": self._me,
            "/health": {"jira": "connected"},
            "/api/team/project-key": {"project_key": "NOVA"},
            "/api/team/members": [{"username": user["name"], "display_name": user["display_name"]} for user in self._users.values()],
            "/api/team/labels": {"labels": self._labels},
        }
        if path in fixed:
            _method(method, "GET")
            return fixed[path]
        if path == "/api/issues":
            _method(method, "GET")
            return self._list_issues(query)
        if path in ("/api/sprints", "/api/sprints/active", "/api/sprints/24", "/api/sprints/24/issues"):
            _method(method, "GET")
            if path == "/api/sprints":
                state = query.get("state", [""])[0]
                return [self._sprint] if not state or "active" in state.split(",") else []
            if path.endswith("/issues"):
                return self._list_issues({})
            return self._sprint
        if path in ("/api/epics", "/api/epics/NOVA-100", "/api/epics/NOVA-100/issues"):
            _method(method, "GET")
            if path.endswith("/issues"):
                return self._list_issues({})
            epic = {"key": "NOVA-100", "id": "100", "summary": "A calmer workspace",
                    "description": "Make everyday work feel effortless.",
                    "status": {"id": "3", "name": "In Progress", "category": "In Progress"},
                    "status_name": "In Progress", "issue_count": 6,
                    "created": self._timestamp(200), "updated": self._timestamp(1)}
            return [epic] if path == "/api/epics" else epic
        parts = path.split("/")
        if len(parts) < 4 or parts[1:3] != ["api", "issues"] or parts[3] not in self._issues:
            raise _FixtureError(404, "Unknown fixture route or issue")
        issue = self._issues[parts[3]]
        suffix = "/".join(parts[4:])
        if not suffix:
            _method(method, "GET", "PUT")
            return issue if method == "GET" else self._update(issue, payload)
        options = {
            "available-components": {"components": self._components},
            "available-fix-versions": {"versions": self._versions},
            "editable-fields": self._editable_fields(issue),
            "changelog": self._changelog[issue["key"]],
        }
        if suffix in options:
            _method(method, "GET")
            return options[suffix]
        if suffix.startswith("fields/") and len(parts) == 6:
            field = parts[5]
            field_names = {"summary": "summary", "priority": "priority", "customfield_10016": "story_points"}
            if field not in field_names:
                raise _FixtureError(404, "Unknown editable field")
            _method(method, "PUT")
            _keys(payload, ("value",))
            return self._update(issue, {field_names[field]: payload["value"]})
        if suffix == "components":
            _method(method, "PUT")
            _keys(payload, ("component_ids",))
            ids = payload["component_ids"]
            _require(isinstance(ids, list) and all(isinstance(item, str) for item in ids), "Expected component ids")
            by_id = {item["id"]: item["name"] for item in self._components}
            _require(all(item in by_id for item in ids), "Unknown component id")
            return self._update(issue, {"components": [by_id[item] for item in ids]})
        if suffix == "subtasks":
            _method(method, "GET", "POST")
            if method == "GET":
                return [self._issues[key] for key in issue["subtasks"]]
            _keys(payload, ("summary",))
            self._validate_updates(payload)
            _require(not issue["issue_type"]["subtask"], "Subtasks cannot have subtasks")
            key = "NOVA-" + str(self._next_key)
            self._next_key += 1
            child = self._add_subtask(issue["key"], key, payload["summary"])
            child["created"] = child["updated"] = dt.datetime.now(dt.timezone.utc).isoformat().replace("+00:00", "Z")
            self._comments[key], self._changelog[key] = [], []
            self._update(issue, {"summary": issue["summary"]})
            return child
        if suffix == "comments":
            _method(method, "GET", "POST")
            comments = self._comments[issue["key"]]
            if method == "GET":
                return comments
            _keys(payload, ("comment",))
            body = payload["comment"]
            _require(isinstance(body, str) and bool(body.strip()), "Comment must not be empty")
            now = dt.datetime.now(dt.timezone.utc).isoformat().replace("+00:00", "Z")
            comment = {"id": issue["key"] + "-comment-" + str(len(comments) + 1),
                       "author": self.me, "body": body, "created": now, "updated": now}
            comments.append(comment)
            issue["updated"] = now
            return comment
        if suffix == "transitions":
            _method(method, "GET", "POST")
            if method == "GET":
                return self._transitions()
            _keys(payload, ("transition_id",))
            transition = next((item for item in self._transitions() if item["id"] == payload["transition_id"]), None)
            _require(transition is not None, "Unknown transition")
            old_status = issue["status"]["name"]
            issue["status"] = transition["to"]
            self._update(issue, {"summary": issue["summary"]})
            self._changelog[issue["key"]].append({
                "ID": issue["key"] + "-transition-" + str(len(self._changelog[issue["key"]])),
                "Author": self.me, "Field": "status", "FromText": old_status,
                "ToText": issue["status"]["name"], "Created": issue["updated"],
            })
            return issue
        raise _FixtureError(404, "Unknown fixture route")


class _FixtureHandler(http.server.BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def _json(self, status, data):
        body = json.dumps(data, allow_nan=False).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(body)

    def send_error(self, code, message=None, explain=None):
        self._json(code, {"error": message or "Invalid fixture request"})

    def _handle(self):
        try:
            _require(not self.headers.get("Authorization") and not self.headers.get("Proxy-Authorization"),
                     "Authorization headers are not accepted by this fixture")
            url = urlsplit(self.path)
            _require(not url.scheme and not url.netloc, "Only local API paths are supported")
            payload = None
            if self.command in ("PUT", "POST", "PATCH"):
                _require(not self.headers.get("Transfer-Encoding"), "Transfer encoding is unsupported")
                try:
                    length = int(self.headers.get("Content-Length", "0"))
                except ValueError:
                    raise _FixtureError(400, "Invalid content length") from None
                _require(0 <= length <= 65536, "Expected a JSON payload of at most 64 KiB")
                if length:
                    try:
                        payload = json.loads(self.rfile.read(length))
                    except (ValueError, UnicodeError):
                        raise _FixtureError(400, "Invalid JSON payload") from None
            data = self.server.fixture.dispatch(self.command, unquote(url.path).rstrip("/"),
                                                parse_qs(url.query, keep_blank_values=True), payload)
            self._json(200, data)
        except _FixtureError as error:
            self._json(error.status, {"error": str(error)})

    do_GET = do_PUT = do_POST = do_DELETE = do_PATCH = do_OPTIONS = do_HEAD = _handle


def make_fixture_server():
    """Return a bound, not-yet-serving ThreadingHTTPServer with private fixtures."""
    fixture = _Fixture()
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), _FixtureHandler)
    server.fixture = fixture
    return server
