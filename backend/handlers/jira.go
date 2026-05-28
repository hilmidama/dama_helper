package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"dama-helper/jira"
)

// isTicketKey returns true if q looks like a Jira issue key, e.g. "QC-20082"
func isTicketKey(q string) bool {
	parts := strings.SplitN(q, "-", 2)
	if len(parts) != 2 {
		return false
	}
	if len(parts[0]) == 0 || len(parts[1]) == 0 {
		return false
	}
	for _, c := range parts[1] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// searchCondition builds the JQL text condition for a query,
// supporting both free text and exact issue key lookup.
func searchCondition(q string) string {
	if isTicketKey(q) {
		return fmt.Sprintf(`(key = "%s" OR text ~ "%s")`, q, q)
	}
	return fmt.Sprintf(`text ~ %q`, q)
}

func newJiraClient() (*jira.Client, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	if cfg.JiraURL == "" || cfg.Email == "" || cfg.APIToken == "" {
		return nil, fmt.Errorf("jira not configured — please save settings first")
	}
	return jira.NewClient(cfg.JiraURL, cfg.Email, cfg.APIToken), nil
}

func writeJSON(w http.ResponseWriter, data []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func writeError(w http.ResponseWriter, err error, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// GET /api/jira/my-tickets?from=2025-12-31&to=2026-06-29
// Returns tickets assigned to the current user that have NO Story linked yet.
func GetMyTickets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	client, err := newJiraClient()
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	cfg, _ := LoadConfig()
	now := time.Now()

	from := r.URL.Query().Get("from")
	if from == "" {
		from = fmt.Sprintf("%d-01-01", now.Year()-1) // default: start of last year
	}
	to := r.URL.Query().Get("to")
	if to == "" {
		to = fmt.Sprintf("%d-12-31", now.Year()) // default: end of current year
	}

	var parts []string
	if cfg.Project != "" {
		parts = append(parts, fmt.Sprintf(`project = "%s"`, cfg.Project))
	}
	parts = append(parts, `assignee = currentUser()`)
	parts = append(parts, `(issuetype = Task OR issuetype = Bug OR issuetype = "Fast Track")`)
	parts = append(parts, fmt.Sprintf(`created >= "%s"`, from))
	parts = append(parts, fmt.Sprintf(`created <= "%s"`, to))
	parts = append(parts, `status != "Won't Fix"`)

	jql := strings.Join(parts, " AND ") + " ORDER BY updated DESC"

	rawData, err := client.SearchIssues(jql, nil, 100)
	if err != nil {
		writeError(w, err, http.StatusBadGateway)
		return
	}

	// Parse and filter out tickets already linked to a Story
	var result SearchResponse
	if err := json.Unmarshal(rawData, &result); err != nil {
		writeError(w, err, http.StatusInternalServerError)
		return
	}

	unlinked := make([]JiraIssue, 0, len(result.Issues))
	for _, issue := range result.Issues {
		if !hasStoryLink(issue) {
			unlinked = append(unlinked, issue)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"total":       len(unlinked),
		"total_found": result.Total,
		"issues":      unlinked,
	})
}

// GET /api/jira/search?q=text&type=Bug
func SearchTickets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	client, err := newJiraClient()
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	q := r.URL.Query().Get("q")
	issueType := r.URL.Query().Get("type")

	cfg, _ := LoadConfig()

	var conditions []string
	if cfg.Project != "" {
		conditions = append(conditions, fmt.Sprintf("project = %s", cfg.Project))
	}
	if q != "" {
		conditions = append(conditions, searchCondition(q))
	}
	if issueType != "" {
		conditions = append(conditions, fmt.Sprintf("issuetype = %q", issueType))
	}

	jql := strings.Join(conditions, " AND ")
	if jql == "" {
		jql = "ORDER BY updated DESC"
	} else {
		jql += " ORDER BY updated DESC"
	}

	data, err := client.SearchIssues(jql, nil, 50)
	if err != nil {
		writeError(w, err, http.StatusBadGateway)
		return
	}
	writeJSON(w, data)
}

// GET /api/jira/stories?q=text
func GetStories(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	client, err := newJiraClient()
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	q := r.URL.Query().Get("q")
	cfg, _ := LoadConfig()

	var conditions []string
	// When searching by exact key, skip the issuetype filter so the ticket is always found
	if isTicketKey(q) {
		conditions = append(conditions, fmt.Sprintf(`key = "%s"`, q))
	} else {
		conditions = append(conditions, `issuetype = Story`)
		if cfg.Project != "" {
			conditions = append(conditions, fmt.Sprintf("project = %s", cfg.Project))
		}
		if q != "" {
			conditions = append(conditions, searchCondition(q))
		}
	}

	jql := strings.Join(conditions, " AND ") + " ORDER BY updated DESC"

	data, err := client.SearchIssues(jql, nil, 50)
	if err != nil {
		writeError(w, err, http.StatusBadGateway)
		return
	}
	writeJSON(w, data)
}

// GET /api/jira/link-types
func GetLinkTypes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	client, err := newJiraClient()
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	data, err := client.GetIssueLinkTypes()
	if err != nil {
		writeError(w, err, http.StatusBadGateway)
		return
	}
	writeJSON(w, data)
}

// POST /api/jira/link
// Body: { "ticket_key": "PROJ-1", "story_key": "PROJ-2", "link_type": "Relates" }
func LinkTicket(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	client, err := newJiraClient()
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	var body struct {
		TicketKey string `json:"ticket_key"`
		StoryKey  string `json:"story_key"`
		LinkType  string `json:"link_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, fmt.Errorf("invalid JSON"), http.StatusBadRequest)
		return
	}
	if body.TicketKey == "" || body.StoryKey == "" {
		writeError(w, fmt.Errorf("ticket_key and story_key are required"), http.StatusBadRequest)
		return
	}
	if body.LinkType == "" {
		body.LinkType = "Relates"
	}

	if err := client.CreateIssueLink(body.LinkType, body.TicketKey, body.StoryKey); err != nil {
		writeError(w, err, http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "linked"})
}

// GET /api/jira/ticket/{key}
func GetTicket(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	client, err := newJiraClient()
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	key := strings.TrimPrefix(r.URL.Path, "/api/jira/ticket/")
	if key == "" {
		writeError(w, fmt.Errorf("ticket key required"), http.StatusBadRequest)
		return
	}

	data, err := client.GetIssue(key)
	if err != nil {
		writeError(w, err, http.StatusBadGateway)
		return
	}
	writeJSON(w, data)
}
