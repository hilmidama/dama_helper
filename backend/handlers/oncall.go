package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	appdb "dama-helper/db"
	"dama-helper/jira"
)

var syncMu sync.Mutex // prevent concurrent syncs

// GET /api/oncall/debug?jql=... — test arbitrary JQL and return raw Jira response (first 3 results)
func DebugSync(w http.ResponseWriter, r *http.Request) {
	cfg, err := LoadConfig()
	if err != nil || cfg.JiraURL == "" {
		writeError(w, fmt.Errorf("jira not configured"), http.StatusBadRequest)
		return
	}

	jql := r.URL.Query().Get("jql")
	if jql == "" {
		jql = `project = "QC" ORDER BY updated DESC`
	}

	client := jira.NewClient(cfg.JiraURL, cfg.Email, cfg.APIToken)
	data, err := client.SearchIssuesCursor(jql, []string{"status", "resolutiondate"}, 50, "")
	if err != nil {
		writeError(w, err, http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

// POST /api/oncall/sync
func StartSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !syncMu.TryLock() {
		writeError(w, fmt.Errorf("sync already running"), http.StatusConflict)
		return
	}

	cfg, err := LoadConfig()
	if err != nil || cfg.JiraURL == "" {
		syncMu.Unlock()
		writeError(w, fmt.Errorf("jira not configured"), http.StatusBadRequest)
		return
	}

	res, err := appdb.DB.Exec(`INSERT INTO sync_log (started_at, status) VALUES (datetime('now'), 'running')`)
	if err != nil {
		syncMu.Unlock()
		writeError(w, err, http.StatusInternalServerError)
		return
	}
	syncID, _ := res.LastInsertId()

	go runSync(jira.NewClient(cfg.JiraURL, cfg.Email, cfg.APIToken), cfg, syncID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"sync_id": syncID, "status": "running"})
}

// GET /api/oncall/sync/status
func SyncStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	row := appdb.DB.QueryRow(`
		SELECT id, started_at, COALESCE(finished_at,''), tickets_synced, total_tickets, status, COALESCE(error,'')
		FROM sync_log ORDER BY id DESC LIMIT 1
	`)

	var id, synced, total int64
	var startedAt, finishedAt, status, errMsg string
	if err := row.Scan(&id, &startedAt, &finishedAt, &synced, &total, &status, &errMsg); err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"status": "never"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":             id,
		"status":         status,
		"tickets_synced": synced,
		"total_tickets":  total,
		"started_at":     startedAt,
		"finished_at":    finishedAt,
		"error":          errMsg,
	})
}

// GET /api/oncall/search?q=...
func SearchOnCall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeError(w, fmt.Errorf("q is required"), http.StatusBadRequest)
		return
	}

	ftsQuery := buildFTSQuery(q)
	if ftsQuery == "" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"tickets": []interface{}{}, "total": 0})
		return
	}

	rows, err := appdb.DB.Query(`
		SELECT t.key, t.summary, t.status, t.issue_type, t.assignee,
		       COALESCE(t.created_at,''), COALESCE(t.resolved_at,''),
		       COALESCE(t.resolution_comment,''), COALESCE(t.all_comments,'')
		FROM tickets_fts f
		JOIN tickets t ON f.rowid = t.rowid
		WHERE tickets_fts MATCH ?
		ORDER BY f.rank
		LIMIT 10
	`, ftsQuery)
	if err != nil {
		writeError(w, err, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Result struct {
		Key               string `json:"key"`
		Summary           string `json:"summary"`
		Status            string `json:"status"`
		IssueType         string `json:"issue_type"`
		Assignee          string `json:"assignee"`
		CreatedAt         string `json:"created_at"`
		ResolvedAt        string `json:"resolved_at"`
		ResolutionComment string `json:"resolution_comment"`
		AllComments       string `json:"all_comments"`
	}

	var tickets []Result
	for rows.Next() {
		var t Result
		if err := rows.Scan(
			&t.Key, &t.Summary, &t.Status, &t.IssueType, &t.Assignee,
			&t.CreatedAt, &t.ResolvedAt, &t.ResolutionComment, &t.AllComments,
		); err != nil {
			continue
		}
		tickets = append(tickets, t)
	}

	if tickets == nil {
		tickets = []Result{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"tickets": tickets, "total": len(tickets)})
}

// POST /api/oncall/explain
// Body: { "query": "...", "tickets": [...top results...] }
func ExplainOnCall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cfg, err := LoadConfig()
	if err != nil || cfg.AnthropicKey == "" {
		writeError(w, fmt.Errorf("Anthropic API key not configured"), http.StatusBadRequest)
		return
	}

	var body struct {
		Query   string `json:"query"`
		Tickets []struct {
			Key               string `json:"key"`
			Summary           string `json:"summary"`
			Assignee          string `json:"assignee"`
			ResolvedAt        string `json:"resolved_at"`
			ResolutionComment string `json:"resolution_comment"`
		} `json:"tickets"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, fmt.Errorf("invalid JSON"), http.StatusBadRequest)
		return
	}

	var sb strings.Builder
	sb.WriteString("You are an on-call engineer assistant. Based on how similar issues were resolved in the past, help the engineer fix the current issue quickly.\n\n")
	sb.WriteString("## Current Issue\n")
	sb.WriteString(body.Query + "\n")
	sb.WriteString("\n## Similar Resolved Issues\n")
	for _, t := range body.Tickets {
		sb.WriteString(fmt.Sprintf("\n### [%s] %s\n", t.Key, t.Summary))
		if t.Assignee != "" {
			sb.WriteString(fmt.Sprintf("Resolved by: %s on %s\n", t.Assignee, t.ResolvedAt))
		}
		if t.ResolutionComment != "" {
			sb.WriteString(fmt.Sprintf("How it was resolved:\n%s\n", t.ResolutionComment))
		}
	}
	sb.WriteString(`
## Your Task
1. **Root cause** — likely cause based on the pattern in similar issues
2. **Steps to fix** — concrete steps based on how past issues were resolved
3. **Who to contact** — person who resolved the most similar issue (if applicable)

Be direct and actionable. 3-5 bullet points max per section.`)

	explanation, err := callClaude(cfg.AnthropicKey, sb.String())
	if err != nil {
		writeError(w, err, http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"explanation": explanation})
}

// --- internal helpers ---

func buildFTSQuery(raw string) string {
	replacer := strings.NewReplacer(
		`"`, ` `, `*`, ` `, `(`, ` `, `)`, ` `, `-`, ` `, `^`, ` `, `:`, ` `,
		`/`, ` `, `\`, ` `, `[`, ` `, `]`, ` `, `{`, ` `, `}`, ` `, `|`, ` `,
		`!`, ` `, `?`, ` `, `.`, ` `, `,`, ` `, `@`, ` `, `#`, ` `, `%`, ` `,
	)
	cleaned := replacer.Replace(raw)

	seen := map[string]bool{}
	var words []string
	for _, w := range strings.Fields(cleaned) {
		lower := strings.ToLower(w)
		if len(lower) >= 3 && !seen[lower] {
			seen[lower] = true
			words = append(words, lower)
		}
	}
	if len(words) == 0 {
		return ""
	}
	if len(words) > 20 {
		words = words[:20]
	}
	return strings.Join(words, " OR ")
}

type storedComment struct {
	Author  string `json:"author"`
	Body    string `json:"body"`
	Created string `json:"created"`
}

func runSync(client *jira.Client, cfg *Config, syncID int64) {
	defer syncMu.Unlock()

	fail := func(err error) {
		appdb.DB.Exec(
			`UPDATE sync_log SET status='failed', finished_at=datetime('now'), error=? WHERE id=?`,
			err.Error(), syncID,
		)
	}

	const boardID = 278
	log.Printf("[sync] fetching board %d issues via Agile API", boardID)

	startAt := 0
	synced := 0
	for {
		batchData, err := client.GetBoardIssues(boardID, 100, startAt, nil)
		if err != nil {
			fail(fmt.Errorf("fetch page: %w", err))
			return
		}
		var batch struct {
			Total  int         `json:"total"`
			Issues []JiraIssue `json:"issues"`
		}
		if err := json.Unmarshal(batchData, &batch); err != nil {
			fail(err)
			return
		}
		if len(batch.Issues) == 0 {
			break
		}
		for _, issue := range batch.Issues {
			if err := upsertTicket(issue); err == nil {
				synced++
			}
		}
		startAt += len(batch.Issues)
		appdb.DB.Exec(`UPDATE sync_log SET tickets_synced=?, total_tickets=? WHERE id=?`, synced, batch.Total, syncID)
		log.Printf("[sync] progress: %d / %d", synced, batch.Total)

		if startAt >= batch.Total {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}

	// Rebuild FTS index after all data is inserted
	appdb.DB.Exec(`INSERT INTO tickets_fts(tickets_fts) VALUES('rebuild')`)
	appdb.DB.Exec(
		`UPDATE sync_log SET status='done', finished_at=datetime('now'), tickets_synced=? WHERE id=?`,
		synced, syncID,
	)
}

func upsertTicket(issue JiraIssue) error {
	f := issue.Fields
	description := strings.TrimSpace(adfToText(f.Description))

	assignee, assigneeEmail := "", ""
	if f.Assignee != nil {
		assignee = f.Assignee.DisplayName
		assigneeEmail = f.Assignee.EmailAddress
	}

	var resolutionComment, allCommentsJSON string
	if f.Comment != nil && len(f.Comment.Comments) > 0 {
		var stored []storedComment
		for _, c := range f.Comment.Comments {
			body := strings.TrimSpace(adfToText(c.Body))
			stored = append(stored, storedComment{Author: c.Author.DisplayName, Body: body, Created: c.Created})
		}
		resolutionComment = bestComment(f.Comment.Comments)
		if b, err := json.Marshal(stored); err == nil {
			allCommentsJSON = string(b)
		}
	}

	_, err := appdb.DB.Exec(`
		INSERT INTO tickets
			(key, summary, description, status, issue_type, assignee, assignee_email,
			 created_at, resolved_at, resolution_comment, all_comments, synced_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,datetime('now'))
		ON CONFLICT(key) DO UPDATE SET
			summary=excluded.summary, description=excluded.description,
			status=excluded.status, assignee=excluded.assignee,
			resolved_at=excluded.resolved_at,
			resolution_comment=excluded.resolution_comment,
			all_comments=excluded.all_comments, synced_at=excluded.synced_at
	`,
		issue.Key, f.Summary, description, f.Status.Name, f.IssueType.Name,
		assignee, assigneeEmail, f.Created, f.ResolutionDate,
		resolutionComment, allCommentsJSON,
	)
	return err
}
