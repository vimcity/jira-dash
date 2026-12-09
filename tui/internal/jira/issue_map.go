package jira

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/vimcity/jira-dash/internal/api"
)

var (
	sprintStringRe = regexp.MustCompile(`id=(\d+)`)
	sprintNameRe   = regexp.MustCompile(`name=([^,\]]+)`)
)

// MapIssue converts a Jira /issue or /search issue JSON object into api.Issue.
func (client *Client) MapIssue(data []byte) (*api.Issue, error) {
	var doc struct {
		Key    string                 `json:"key"`
		ID     string                 `json:"id"`
		Fields map[string]interface{} `json:"fields"`
	}
	var rawDoc struct {
		Fields map[string]json.RawMessage `json:"fields"`
	}
	if err := json.Unmarshal(data, &rawDoc); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Fields == nil {
		return nil, fmt.Errorf("missing fields")
	}
	f := doc.Fields

	sprintID, sprintName := client.extractSprint(f)

	_ = client.StoryPointsFieldID()
	spField, points := client.extractStoryPoints(f)

	subtasks := extractSubtaskKeys(f)

	linked := extractLinks(f)

	epicKey, epicName := client.extractEpic(f)

	fixVersions := extractVersions(f)

	attachments := extractAttachments(f)

	st := extractStatus(f)
	prio := extractPriority(f)
	it := extractIssueType(f)

	assignee := mapUserField(f["assignee"])
	reporter := mapUserField(f["reporter"])
	if reporter == nil {
		reporter = &api.User{}
	}

	desc := stringField(f["description"])

	labels := stringSliceField(f["labels"])

	components := extractComponentNames(f["components"])

	parentKey, parentSummary := extractParent(f, epicKey != "")
	flagged := client.extractFlagged(f)
	foundInBuildID, _ := client.FoundInBuildFieldID()
	fixedInBuildID, _ := client.FixedInBuildFieldID()
	verifiedInBuildID, _ := client.VerifiedInBuildFieldID()

	issue := &api.Issue{
		Key:             doc.Key,
		ID:              doc.ID,
		Summary:         stringField(f["summary"]),
		Description:     desc,
		Status:          st,
		Priority:        prio,
		IssueType:       it,
		Assignee:        assignee,
		Reporter:        *reporter,
		Created:         parseJiraTime(stringField(f["created"])),
		Updated:         parseJiraTime(stringField(f["updated"])),
		StoryPoints:     points,
		Labels:          labels,
		FoundInBuild:    customFieldText(f[foundInBuildID]),
		FixedInBuild:    customFieldText(f[fixedInBuildID]),
		VerifiedInBuild: customFieldText(f[verifiedInBuildID]),
		Flagged:         flagged,
		Components:      components,
		FixVersions:     fixVersions,
		SprintID:        sprintID,
		SprintName:      sprintName,
		EpicKey:         epicKey,
		EpicName:        epicName,
		ParentKey:       parentKey,
		ParentSummary:   parentSummary,
		Subtasks:        subtasks,
		LinkedIssues:    linked,
		Attachments:     attachments,
		CustomFields:    customFieldValues(rawDoc.Fields),
	}
	_ = spField // field id remembered in extractStoryPoints
	return issue, nil
}

func customFieldValues(fields map[string]json.RawMessage) map[string]json.RawMessage {
	values := make(map[string]json.RawMessage)
	for key, value := range fields {
		if strings.HasPrefix(key, "customfield_") && string(value) != "null" {
			values[key] = value
		}
	}
	return values
}

func (client *Client) extractFlagged(f map[string]interface{}) bool {
	candidates := []string{}
	client.mutex.Lock()
	if client.cfg.JiraFlaggedField != "" {
		candidates = append(candidates, client.cfg.JiraFlaggedField)
	}
	if client.flaggedField != "" {
		candidates = append(candidates, client.flaggedField)
	}
	client.mutex.Unlock()
	candidates = append(candidates, "Flagged")

	for _, key := range candidates {
		if key == "" {
			continue
		}
		v, ok := f[key]
		if !ok || v == nil {
			continue
		}
		if isFlaggedFieldValue(v) {
			client.mutex.Lock()
			if client.flaggedField == "" && strings.HasPrefix(key, "customfield_") {
				client.flaggedField = key
			}
			client.mutex.Unlock()
			return true
		}
	}
	return false
}

func isFlaggedFieldValue(v interface{}) bool {
	switch x := v.(type) {
	case []interface{}:
		for _, item := range x {
			if isFlaggedFieldValue(item) {
				return true
			}
		}
	case map[string]interface{}:
		value := strings.ToLower(strings.TrimSpace(stringField(x["value"])))
		name := strings.ToLower(strings.TrimSpace(stringField(x["name"])))
		return value == "impediment" || name == "impediment" || value == "flagged" || name == "flagged"
	case string:
		s := strings.ToLower(strings.TrimSpace(x))
		return s == "impediment" || s == "flagged"
	case bool:
		return x
	}
	return false
}

func stringField(v interface{}) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	default:
		return fmt.Sprint(x)
	}
}

func customFieldText(value interface{}) string {
	switch field := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(field)
	case map[string]interface{}:
		for _, key := range []string{"value", "name", "key", "summary", "displayName"} {
			if text := customFieldText(field[key]); text != "" {
				return text
			}
		}
	case []interface{}:
		values := make([]string, 0, len(field))
		for _, item := range field {
			if text := customFieldText(item); text != "" {
				values = append(values, text)
			}
		}
		return strings.Join(values, ", ")
	default:
		return strings.TrimSpace(fmt.Sprint(field))
	}
	return ""
}

func stringSliceField(v interface{}) []string {
	arr, ok := v.([]interface{})
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, e := range arr {
		out = append(out, stringField(e))
	}
	return out
}

func mapUserField(v interface{}) *api.User {
	m, ok := v.(map[string]interface{})
	if !ok || m == nil {
		return nil
	}
	key := stringField(m["key"])
	if key == "" {
		key = stringField(m["accountId"])
	}
	name := stringField(m["name"])
	if name == "" {
		name = stringField(m["displayName"])
	}
	return &api.User{
		Key:         key,
		Name:        name,
		Email:       stringField(m["emailAddress"]),
		DisplayName: stringField(m["displayName"]),
	}
}

func extractStatus(f map[string]interface{}) api.Status {
	m, ok := f["status"].(map[string]interface{})
	if !ok {
		return api.Status{}
	}
	cat := ""
	if sc, ok := m["statusCategory"].(map[string]interface{}); ok {
		cat = stringField(sc["name"])
	}
	return api.Status{
		ID:       stringField(m["id"]),
		Name:     stringField(m["name"]),
		Category: cat,
	}
}

func extractPriority(f map[string]interface{}) *api.Priority {
	m, ok := f["priority"].(map[string]interface{})
	if !ok || m == nil {
		return nil
	}
	return &api.Priority{
		ID:   stringField(m["id"]),
		Name: stringField(m["name"]),
	}
}

func extractIssueType(f map[string]interface{}) api.IssueType {
	m, ok := f["issuetype"].(map[string]interface{})
	if !ok {
		return api.IssueType{}
	}
	sub := false
	if b, ok := m["subtask"].(bool); ok {
		sub = b
	}
	return api.IssueType{
		ID:      normalizeJiraID(m["id"]),
		Name:    stringField(m["name"]),
		Subtask: sub,
	}
}

func (client *Client) extractSprint(f map[string]interface{}) (id, name string) {
	fieldID, err := client.fieldID(client.cfg.JiraSprintField, "Sprint")
	if err != nil || fieldID == "" {
		return "", ""
	}
	candidates := []string{fieldID}
	for _, key := range candidates {
		v, ok := f[key]
		if !ok || v == nil {
			continue
		}
		switch x := v.(type) {
		case []interface{}:
			if len(x) == 0 {
				continue
			}
			last := x[len(x)-1]
			switch s := last.(type) {
			case map[string]interface{}:
				return stringField(s["id"]), stringField(s["name"])
			case string:
				if m := sprintStringRe.FindStringSubmatch(s); len(m) > 1 {
					id = m[1]
				}
				if m := sprintNameRe.FindStringSubmatch(s); len(m) > 1 {
					name = m[1]
				}
				return id, name
			}
		}
	}
	return "", ""
}

func (client *Client) extractStoryPoints(f map[string]interface{}) (fieldID string, points *int) {
	client.mutex.Lock()
	defer client.mutex.Unlock()

	candidates := []string{}
	if client.cfg.JiraStoryPointsField != "" {
		candidates = append(candidates, client.cfg.JiraStoryPointsField)
	}
	if client.storyPointsField != "" {
		candidates = append(candidates, client.storyPointsField)
	}

	for _, key := range candidates {
		if key == "" {
			continue
		}
		v, ok := f[key]
		if !ok || v == nil {
			continue
		}
		var n int
		switch x := v.(type) {
		case float64:
			n = int(x)
		case int:
			n = x
		case json.Number:
			nn, _ := x.Int64()
			n = int(nn)
		default:
			continue
		}
		if client.storyPointsField == "" {
			client.storyPointsField = key
		}
		return key, &n
	}
	return "", nil
}

// StoryPointsFieldID returns the resolved custom field id for writes.
func (client *Client) StoryPointsFieldID() string {
	client.mutex.Lock()
	configured := client.cfg.JiraStoryPointsField
	cached := client.storyPointsField
	client.mutex.Unlock()
	if configured != "" {
		return configured
	}
	if cached != "" {
		return cached
	}
	id, err := client.lookupFieldIDByName("Story Points")
	if err != nil {
		return ""
	}
	client.mutex.Lock()
	client.storyPointsField = id
	client.mutex.Unlock()
	return id
}

// EpicLinkFieldID returns the custom field id for epic link writes.
func (client *Client) EpicLinkFieldID() string {
	client.mutex.Lock()
	defer client.mutex.Unlock()
	if client.cfg.JiraEpicLinkField != "" {
		return client.cfg.JiraEpicLinkField
	}
	if client.epicLinkField != "" {
		return client.epicLinkField
	}
	return ""
}

func (client *Client) extractEpic(f map[string]interface{}) (key, name string) {
	var candidates []string
	if client.cfg.JiraEpicLinkField != "" {
		candidates = append(candidates, client.cfg.JiraEpicLinkField)
	}
	client.mutex.Lock()
	if client.epicLinkField != "" {
		candidates = append(candidates, client.epicLinkField)
	}
	client.mutex.Unlock()
	for _, field := range candidates {
		if field == "" {
			continue
		}
		v, ok := f[field]
		if !ok || v == nil {
			continue
		}
		key = strings.TrimSpace(stringField(v))
		summaryKey := field + "_summary"
		if s, ok := f[summaryKey]; ok {
			name = stringField(s)
		}
		client.mutex.Lock()
		if client.epicLinkField == "" && key != "" {
			client.epicLinkField = field
		}
		client.mutex.Unlock()
		if key != "" {
			return key, name
		}
	}

	if par, ok := f["parent"].(map[string]interface{}); ok && par != nil {
		it, _ := par["fields"].(map[string]interface{})
		var issuetype string
		if it != nil {
			if im, ok := it["issuetype"].(map[string]interface{}); ok {
				issuetype = stringField(im["name"])
			}
		}
		if strings.EqualFold(issuetype, "Epic") {
			return stringField(par["key"]), stringFieldFromFields(it, "summary")
		}
	}
	return "", ""
}

func stringFieldFromFields(fields map[string]interface{}, key string) string {
	if fields == nil {
		return ""
	}
	return stringField(fields[key])
}

func extractParent(f map[string]interface{}, skipBecauseEpic bool) (key, summary string) {
	if skipBecauseEpic {
		return "", ""
	}
	par, ok := f["parent"].(map[string]interface{})
	if !ok || par == nil {
		return "", ""
	}
	key = stringField(par["key"])
	if flds, ok := par["fields"].(map[string]interface{}); ok {
		summary = stringField(flds["summary"])
	}
	return key, summary
}

func extractSubtaskKeys(f map[string]interface{}) []string {
	v, ok := f["subtasks"].([]interface{})
	if !ok {
		return nil
	}
	out := make([]string, 0, len(v))
	for _, e := range v {
		if m, ok := e.(map[string]interface{}); ok {
			out = append(out, stringField(m["key"]))
		}
	}
	return out
}

func extractLinks(f map[string]interface{}) []api.IssueLink {
	v, ok := f["issuelinks"].([]interface{})
	if !ok {
		return nil
	}
	var out []api.IssueLink
	for _, e := range v {
		m, ok := e.(map[string]interface{})
		if !ok {
			continue
		}
		lt := ""
		if typ, ok := m["type"].(map[string]interface{}); ok {
			lt = stringField(typ["name"])
		}
		var linkedKey string
		var linked *api.IssueLink
		if outw, ok := m["outwardIssue"].(map[string]interface{}); ok {
			linkedKey = stringField(outw["key"])
			linked = buildLink(linkDescription(m, lt, true), linkedKey, outw)
		} else if inw, ok := m["inwardIssue"].(map[string]interface{}); ok {
			linkedKey = stringField(inw["key"])
			linked = buildLink(linkDescription(m, lt, false), linkedKey, inw)
		}
		if linked != nil {
			out = append(out, *linked)
		}
	}
	return out
}

func linkDescription(link map[string]interface{}, typeName string, outward bool) string {
	if typ, ok := link["type"].(map[string]interface{}); ok {
		if outward {
			if s := stringField(typ["outward"]); s != "" {
				return s
			}
		} else if s := stringField(typ["inward"]); s != "" {
			return s
		}
	}
	return typeName
}

func buildLink(linkType, key string, issue map[string]interface{}) *api.IssueLink {
	if key == "" {
		return nil
	}
	var sum, st *string
	if flds, ok := issue["fields"].(map[string]interface{}); ok {
		s := stringField(flds["summary"])
		sum = &s
		if stt, ok := flds["status"].(map[string]interface{}); ok {
			n := stringField(stt["name"])
			st = &n
		}
	}
	return &api.IssueLink{
		LinkedIssueKey:     key,
		LinkType:           linkType,
		LinkedIssueSummary: sum,
		LinkedIssueStatus:  st,
	}
}

func extractVersions(f map[string]interface{}) []api.Version {
	v, ok := f["fixVersions"].([]interface{})
	if !ok {
		return nil
	}
	var out []api.Version
	for _, e := range v {
		m, ok := e.(map[string]interface{})
		if !ok {
			continue
		}
		out = append(out, api.Version{
			ID:       stringField(m["id"]),
			Name:     stringField(m["name"]),
			Released: boolField(m["released"]),
			Archived: boolField(m["archived"]),
		})
	}
	return out
}

func boolField(v interface{}) bool {
	b, _ := v.(bool)
	return b
}

func extractComponentNames(v interface{}) []string {
	arr, ok := v.([]interface{})
	if !ok {
		return nil
	}
	var out []string
	for _, e := range arr {
		if m, ok := e.(map[string]interface{}); ok {
			out = append(out, stringField(m["name"]))
		}
	}
	return out
}

func extractAttachments(f map[string]interface{}) []api.Attachment {
	v, ok := f["attachment"].([]interface{})
	if !ok {
		return nil
	}
	var out []api.Attachment
	for _, e := range v {
		m, ok := e.(map[string]interface{})
		if !ok {
			continue
		}
		a := api.Attachment{
			ID:         stringField(m["id"]),
			Filename:   stringField(m["filename"]),
			Size:       intField(m["size"]),
			MimeType:   stringField(m["mimeType"]),
			ContentURL: stringField(m["content"]),
			Created:    parseJiraTime(stringField(m["created"])),
			Author:     mapUserField(m["author"]),
		}
		out = append(out, a)
	}
	return out
}

func intField(v interface{}) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	default:
		return 0
	}
}
