// Package server implements the REST API consumed by the TUI.
package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
	"github.com/vimcity/jira-dash/internal/jira"
)

// New constructs the HTTP handler for the embedded API server.
func New(jc *jira.Client, cfg *config.Config) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
	})

	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"jira_url":         strings.TrimRight(cfg.JiraURL, "/"),
			"jira_project_key": cfg.JiraProjectKey,
		})
	})

	mux.HandleFunc("GET /api/users/me", func(w http.ResponseWriter, r *http.Request) {
		u, err := jc.CurrentUser()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, u)
	})

	mux.HandleFunc("GET /api/team/project-key", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"project_key": jc.ProjectKey()})
	})

	mux.HandleFunc("GET /api/team/members", func(w http.ResponseWriter, r *http.Request) {
		users, err := jc.AssignableUsers()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		members := make([]api.TeamMember, 0, len(users))
		for _, u := range users {
			members = append(members, api.TeamMember{
				Username:    u.Name,
				DisplayName: u.DisplayName,
			})
		}
		writeJSON(w, http.StatusOK, members)
	})

	mux.HandleFunc("GET /api/team/labels", func(w http.ResponseWriter, r *http.Request) {
		labels, err := jc.ProjectLabels()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string][]string{"labels": labels})
	})

	// --- Attachments ---
	mux.HandleFunc("GET /api/attachments", func(w http.ResponseWriter, r *http.Request) {
		contentURL := r.URL.Query().Get("url")
		if contentURL == "" {
			writeErr(w, http.StatusBadRequest, fmt.Errorf("attachment URL is required"))
			return
		}
		data, contentType, err := jc.DownloadAttachment(contentURL)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	})

	// --- Issues collection ---
	mux.HandleFunc("GET /api/issues/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/issues/" {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		limit, _ := strconv.Atoi(q.Get("limit"))
		if limit <= 0 {
			limit = 100
		}
		if jql := q.Get("jql"); jql != "" {
			issues, err := jc.SearchIssues(jql, limit)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, err)
				return
			}
			writeJSON(w, http.StatusOK, issues)
			return
		}
		issues, err := jc.SearchIssuesSimple(
			q.Get("status"),
			q.Get("assignee"),
			q.Get("sprint_id"),
			q.Get("reporter"),
			q.Get("priority"),
			limit,
		)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, issues)
	})

	mux.HandleFunc("POST /api/issues/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/issues/" {
			http.NotFound(w, r)
			return
		}
		var body struct {
			Summary     string   `json:"summary"`
			Description string   `json:"description"`
			IssueType   string   `json:"issue_type"`
			Priority    *string  `json:"priority"`
			Labels      []string `json:"labels"`
			Assignee    *string  `json:"assignee"`
			StoryPoints *int     `json:"story_points"`
			EpicKey     *string  `json:"epic_key"`
			ParentKey   *string  `json:"parent_key"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if body.IssueType == "" {
			body.IssueType = cfg.JiraDefaultIssueType
		}
		iss, err := jc.CreateIssue(body.Summary, body.Description, body.IssueType, body.Assignee, body.Priority, body.Labels, body.StoryPoints, body.EpicKey, body.ParentKey)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusCreated, iss)
	})

	// --- Single issue ---
	mux.HandleFunc("GET /api/issues/{key}/editable-fields", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		fields, err := jc.EditableFields(key)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		issue, err := jc.GetIssue(key)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		for i := range fields {
			fields[i].Value = issue.CustomFields[fields[i].ID]
		}
		writeJSON(w, http.StatusOK, fields)
	})

	mux.HandleFunc("PUT /api/issues/{key}/fields/{fieldID}", func(w http.ResponseWriter, r *http.Request) {
		key, fieldID := r.PathValue("key"), r.PathValue("fieldID")
		editable, err := jc.EditableFields(key)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		allowed := false
		for _, field := range editable {
			if field.ID == fieldID {
				allowed = true
				break
			}
		}
		if !allowed {
			writeErr(w, http.StatusBadRequest, fmt.Errorf("field %q is not editable for issue %s", fieldID, key))
			return
		}
		var request struct {
			Value json.RawMessage `json:"value"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request.Value) == 0 {
			writeErr(w, http.StatusBadRequest, fmt.Errorf("field value is required"))
			return
		}
		var value interface{}
		if err := json.Unmarshal(request.Value, &value); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		issue, err := jc.UpdateIssue(key, map[string]interface{}{fieldID: value})
		if err != nil {
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		writeJSON(w, http.StatusOK, issue)
	})

	mux.HandleFunc("GET /api/issues/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		if strings.Contains(key, "/") {
			http.NotFound(w, r)
			return
		}
		iss, err := jc.GetIssue(key)
		if err != nil {
			writeErr(w, http.StatusNotFound, err)
			return
		}
		writeJSON(w, http.StatusOK, iss)
	})

	mux.HandleFunc("PUT /api/issues/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		if strings.Contains(key, "/") {
			http.NotFound(w, r)
			return
		}
		var raw map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		fields := map[string]interface{}{}
		if v, ok := raw["summary"]; ok {
			fields["summary"] = v
		}
		if v, ok := raw["description"]; ok {
			fields["description"] = v
		}
		if v, ok := raw["assignee"]; ok {
			if s, ok := v.(string); ok && s != "" {
				fields["assignee"] = map[string]string{"name": s}
			}
		}
		if v, ok := raw["labels"]; ok {
			fields["labels"] = v
		}
		if v, ok := raw["story_points"]; ok && v != nil {
			fieldID := jc.StoryPointsFieldID()
			if fieldID == "" {
				writeErr(w, http.StatusInternalServerError, fmt.Errorf("story points field is not configured; set JIRA_STORY_POINTS_FIELD"))
				return
			}
			fields[fieldID] = v
		}
		if v, ok := raw["flagged"]; ok {
			fieldID, err := jc.FlaggedFieldID()
			if err != nil {
				writeErr(w, http.StatusInternalServerError, err)
				return
			}
			flagged, _ := v.(bool)
			if flagged {
				fields[fieldID] = []map[string]string{{"value": "Impediment"}}
			} else {
				fields[fieldID] = nil
			}
		}
		iss, err := jc.UpdateIssue(key, fields)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, iss)
	})

	mux.HandleFunc("DELETE /api/issues/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		if strings.Contains(key, "/") {
			http.NotFound(w, r)
			return
		}
		if err := jc.DeleteIssue(key); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	registerIssueSubroutes(mux, jc)

	// Epics
	mux.HandleFunc("GET /api/epics/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/epics/" {
			http.NotFound(w, r)
			return
		}
		epics, err := jc.ListEpics()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, epics)
	})

	mux.HandleFunc("GET /api/epics/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		e, err := jc.GetEpic(key)
		if err != nil {
			writeErr(w, http.StatusNotFound, err)
			return
		}
		writeJSON(w, http.StatusOK, e)
	})

	mux.HandleFunc("GET /api/epics/{key}/issues", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		issues, err := jc.EpicIssues(key)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		if issues == nil {
			issues = []api.Issue{}
		}
		writeJSON(w, http.StatusOK, issues)
	})

	registerSprintRoutes(mux, jc)

	return mux
}

func registerIssueSubroutes(mux *http.ServeMux, jc *jira.Client) {
	mux.HandleFunc("GET /api/issues/{key}/comments", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		cc, err := jc.GetComments(key)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, cc)
	})

	mux.HandleFunc("GET /api/issues/{key}/changelog", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		items, err := jc.GetChangelog(key)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, items)
	})

	mux.HandleFunc("POST /api/issues/{key}/comments", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		var body struct {
			Comment string `json:"comment"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		cmt, err := jc.AddComment(key, body.Comment)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusCreated, cmt)
	})

	mux.HandleFunc("GET /api/issues/{key}/subtasks", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		subs, err := jc.GetSubtasks(key)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, subs)
	})

	mux.HandleFunc("POST /api/issues/{key}/subtasks", func(w http.ResponseWriter, r *http.Request) {
		parent := r.PathValue("key")
		var body struct {
			Summary string `json:"summary"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		iss, err := jc.CreateSubtask(parent, body.Summary)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusCreated, iss)
	})

	mux.HandleFunc("GET /api/issues/{key}/transitions", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		tr, err := jc.GetTransitions(key)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, tr)
	})

	mux.HandleFunc("POST /api/issues/{key}/transitions", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		var body struct {
			TransitionID string `json:"transition_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		iss, err := jc.TransitionIssue(key, body.TransitionID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, iss)
	})

	mux.HandleFunc("GET /api/issues/{key}/available-fix-versions", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		parts := strings.SplitN(key, "-", 2)
		if len(parts) < 1 {
			writeErr(w, http.StatusBadRequest, fmt.Errorf("bad issue key"))
			return
		}
		vers, err := jc.ProjectVersions(parts[0])
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"versions": vers})
	})

	mux.HandleFunc("GET /api/resolutions", func(w http.ResponseWriter, r *http.Request) {
		resolutions, err := jc.Resolutions()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"resolutions": resolutions})
	})

	mux.HandleFunc("POST /api/issues/{key}/fix-versions/create", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		var body struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		name := strings.TrimSpace(body.Name)
		if name == "" {
			writeErr(w, http.StatusBadRequest, fmt.Errorf("name required"))
			return
		}
		parts := strings.SplitN(key, "-", 2)
		if len(parts) < 1 || parts[0] == "" {
			writeErr(w, http.StatusBadRequest, fmt.Errorf("bad issue key"))
			return
		}
		version, err := jc.CreateProjectVersion(parts[0], name)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, version)
	})

	mux.HandleFunc("PUT /api/issues/{key}/fix-versions", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		var body struct {
			VersionIDs []string `json:"version_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		fix := make([]map[string]string, 0, len(body.VersionIDs))
		for _, id := range body.VersionIDs {
			fix = append(fix, map[string]string{"id": id})
		}
		iss, err := jc.UpdateIssue(key, map[string]interface{}{"fixVersions": fix})
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, iss)
	})

	mux.HandleFunc("PUT /api/issues/{key}/resolve-defect", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		var body struct {
			TransitionID string   `json:"transition_id"`
			Resolution   string   `json:"resolution"`
			VersionIDs   []string `json:"version_ids"`
			FixedInBuild string   `json:"fixed_in_build"`
			Comment      string   `json:"comment"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if strings.TrimSpace(body.TransitionID) == "" {
			writeErr(w, http.StatusBadRequest, fmt.Errorf("transition_id required"))
			return
		}
		updateFields := map[string]interface{}{}
		transitionFields := map[string]interface{}{}
		if body.VersionIDs != nil {
			fix := make([]map[string]string, 0, len(body.VersionIDs))
			for _, id := range body.VersionIDs {
				if id == "" {
					continue
				}
				fix = append(fix, map[string]string{"id": id})
			}
			updateFields["fixVersions"] = fix
			transitionFields["fixVersions"] = fix
		}
		if strings.TrimSpace(body.FixedInBuild) != "" {
			fieldID, err := jc.FixedInBuildFieldID()
			if err != nil {
				writeErr(w, http.StatusInternalServerError, err)
				return
			}
			updateFields[fieldID] = strings.TrimSpace(body.FixedInBuild)
			transitionFields[fieldID] = strings.TrimSpace(body.FixedInBuild)
		}
		if len(updateFields) > 0 {
			if _, err := jc.UpdateIssue(key, updateFields); err != nil {
				writeErr(w, http.StatusInternalServerError, err)
				return
			}
		}
		if strings.TrimSpace(body.Resolution) != "" {
			transitionFields["resolution"] = map[string]string{"name": strings.TrimSpace(body.Resolution)}
		}
		iss, err := jc.TransitionIssueWithFields(key, body.TransitionID, transitionFields)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		if strings.TrimSpace(body.Comment) != "" {
			if _, err := jc.AddComment(key, strings.TrimSpace(body.Comment)); err != nil {
				writeErr(w, http.StatusInternalServerError, err)
				return
			}
			iss, err = jc.GetIssue(key)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, err)
				return
			}
		}
		writeJSON(w, http.StatusOK, iss)
	})

	mux.HandleFunc("GET /api/issues/{key}/available-components", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		parts := strings.SplitN(key, "-", 2)
		if len(parts) < 1 {
			writeErr(w, http.StatusBadRequest, fmt.Errorf("bad issue key"))
			return
		}
		comps, err := jc.ProjectComponents(parts[0])
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"components": comps})
	})

	mux.HandleFunc("PUT /api/issues/{key}/components", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		var body struct {
			ComponentIDs []string `json:"component_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		comp := make([]map[string]string, 0, len(body.ComponentIDs))
		for _, id := range body.ComponentIDs {
			comp = append(comp, map[string]string{"id": id})
		}
		iss, err := jc.UpdateIssue(key, map[string]interface{}{"components": comp})
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, iss)
	})

	mux.HandleFunc("GET /api/issues/{key}/available-epics", func(w http.ResponseWriter, r *http.Request) {
		epics, err := jc.ListEpics()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		type row struct {
			Key    string `json:"key"`
			Name   string `json:"name"`
			Status string `json:"status"`
		}
		out := make([]row, 0, len(epics))
		for _, e := range epics {
			out = append(out, row{
				Key:    e.Key,
				Name:   e.Summary,
				Status: e.StatusName,
			})
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"epics": out})
	})

	mux.HandleFunc("PUT /api/issues/{key}/epic-link", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		var epic interface{}
		var ok bool
		epic, ok = body["epic_key"]
		if !ok {
			writeErr(w, http.StatusBadRequest, fmt.Errorf("epic_key required"))
			return
		}
		fieldID := jc.EpicLinkFieldID()
		if fieldID == "" {
			writeErr(w, http.StatusInternalServerError, fmt.Errorf("epic link field is not configured; set JIRA_EPIC_LINK_FIELD"))
			return
		}
		fields := map[string]interface{}{fieldID: epic}
		iss, err := jc.UpdateIssue(key, fields)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, iss)
	})

	mux.HandleFunc("POST /api/issues/{key}/clone", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		var body struct {
			NewSummary *string `json:"new_summary"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		iss, err := jc.CloneIssue(key, body.NewSummary)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, iss)
	})

	mux.HandleFunc("GET /api/issue-link-types", func(w http.ResponseWriter, r *http.Request) {
		choices, err := jc.LinkTypeChoices()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, choices)
	})

	mux.HandleFunc("GET /api/issues/{key}/links", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		iss, err := jc.GetIssue(key)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, iss.LinkedIssues)
	})

	mux.HandleFunc("POST /api/issues/{key}/links", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		var body struct {
			LinkedIssueKey string `json:"linked_issue_key"`
			LinkType       string `json:"link_type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if err := jc.LinkIssues(key, body.LinkedIssueKey, body.LinkType); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		iss, err := jc.GetIssue(key)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusCreated, iss)
	})

	mux.HandleFunc("DELETE /api/issues/{key}/links/{other}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		other := r.PathValue("other")
		if err := jc.UnlinkIssues(key, other); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func registerSprintRoutes(mux *http.ServeMux, jc *jira.Client) {
	mux.HandleFunc("GET /api/sprints/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/sprints/" {
			http.NotFound(w, r)
			return
		}
		state := r.URL.Query().Get("state")
		list, err := jc.ListSprints(state)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})

	mux.HandleFunc("GET /api/sprints/active", func(w http.ResponseWriter, r *http.Request) {
		sp, err := jc.GetActiveSprint()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		if sp == nil {
			writeErr(w, http.StatusNotFound, fmt.Errorf("no active sprint"))
			return
		}
		writeJSON(w, http.StatusOK, sp)
	})

	mux.HandleFunc("POST /api/sprints/active/refresh", func(w http.ResponseWriter, r *http.Request) {
		sp, err := jc.GetActiveSprint()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		if sp == nil {
			writeErr(w, http.StatusNotFound, fmt.Errorf("no active sprint"))
			return
		}
		writeJSON(w, http.StatusOK, sp)
	})

	mux.HandleFunc("GET /api/sprints/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "active" || strings.HasPrefix(id, "active") {
			http.NotFound(w, r)
			return
		}
		sp, err := jc.GetSprint(id)
		if err != nil {
			writeErr(w, http.StatusNotFound, err)
			return
		}
		writeJSON(w, http.StatusOK, sp)
	})

	mux.HandleFunc("GET /api/sprints/{id}/issues", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		issues, err := jc.SprintIssues(id)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, issues)
	})

	mux.HandleFunc("POST /api/sprints/{id}/issues", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var keys []string
		if err := json.NewDecoder(r.Body).Decode(&keys); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if err := jc.AddIssuesToSprint(id, keys); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(os.Stderr, "json encode: %v\n", err)
	}
}

func writeErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"detail": err.Error()})
}
