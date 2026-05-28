package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// GET /api/jira/advice?key=PROJ-123
func GetAdvice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cfg, err := LoadConfig()
	if err != nil || cfg.AnthropicKey == "" {
		writeError(w, fmt.Errorf("Anthropic API key not configured — add it in Settings"), http.StatusBadRequest)
		return
	}

	client, err := newJiraClient()
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	key := r.URL.Query().Get("key")
	if key == "" {
		writeError(w, fmt.Errorf("key is required"), http.StatusBadRequest)
		return
	}

	// 1. Fetch the ticket
	ticketData, err := client.GetIssue(key)
	if err != nil {
		writeError(w, err, http.StatusBadGateway)
		return
	}
	var ticket JiraIssue
	if err := json.Unmarshal(ticketData, &ticket); err != nil {
		writeError(w, err, http.StatusInternalServerError)
		return
	}

	// 2. Fetch Stories that are siblings under the same parent (Epic/Story)
	var stories []JiraIssue
	if ticket.Fields.Parent != nil {
		parentKey := ticket.Fields.Parent.Key
		jql := fmt.Sprintf(`parent = "%s" AND issuetype = Story ORDER BY created ASC`, parentKey)
		storiesData, err := client.SearchIssues(jql, nil, 20)
		if err == nil {
			var resp SearchResponse
			if json.Unmarshal(storiesData, &resp) == nil {
				stories = resp.Issues
			}
		}
	}

	// 3. Build prompt and call Claude
	prompt := buildAdvicePrompt(ticket, stories)
	advice, err := callClaude(cfg.AnthropicKey, prompt)
	if err != nil {
		writeError(w, err, http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"advice": advice})
}

func buildAdvicePrompt(ticket JiraIssue, stories []JiraIssue) string {
	var sb strings.Builder

	sb.WriteString("You are a Jira linking advisor. Your only job is to decide which User Story a given ticket belongs to, so the developer knows which story to link it to.\n\n")

	sb.WriteString("## Ticket to match\n")
	sb.WriteString(fmt.Sprintf("Key: %s\n", ticket.Key))
	sb.WriteString(fmt.Sprintf("Title: %s\n", ticket.Fields.Summary))
	if desc := adfToText(ticket.Fields.Description); desc != "" {
		sb.WriteString(fmt.Sprintf("Description:\n%s\n", desc))
	} else {
		sb.WriteString("Description: (none)\n")
	}

	if len(stories) == 0 {
		sb.WriteString("\nNo User Stories were found under the parent. Cannot determine a match.")
		return sb.String()
	}

	sb.WriteString(fmt.Sprintf("\n## User Stories to match against (%d stories)\n", len(stories)))
	for i, s := range stories {
		sb.WriteString(fmt.Sprintf("\n### Story %d — [%s] %s\n", i+1, s.Key, s.Fields.Summary))
		if desc := adfToText(s.Fields.Description); desc != "" {
			sb.WriteString(desc + "\n")
		} else {
			sb.WriteString("(no description)\n")
		}
	}

	sb.WriteString(`
## Instructions
Compare the ticket title and description against each User Story title and description.
Always respond using this exact format — do not deviate:

**Best match:** [STORY-KEY] — [Story title]   ← use "NONE" if no story matches
**Confidence:** High / Medium / Low / None
**Reason:** One or two sentences explaining why this story matches (or why none do), referencing specific words or concepts from the ticket and the story.
**Runner-up:** [STORY-KEY] — brief reason, or "none" if not applicable`)

	return sb.String()
}

func callClaude(apiKey, prompt string) (string, error) {
	payload := map[string]interface{}{
		"model":      "claude-haiku-4-5-20251001",
		"max_tokens": 1024,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("Claude API error: %s", result.Error.Message)
	}
	if len(result.Content) == 0 {
		return "", fmt.Errorf("empty response from Claude")
	}
	return result.Content[0].Text, nil
}
