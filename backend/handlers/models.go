package handlers

import (
	"encoding/json"
	"strings"
)

// --- Jira API types ---

type SearchResponse struct {
	Total         int         `json:"total"`          // present for regular searches
	Issues        []JiraIssue `json:"issues"`
	NextPageToken string      `json:"nextPageToken"`  // cursor for next page; empty = last page
}

type JiraIssue struct {
	ID     string      `json:"id"`
	Key    string      `json:"key"`
	Fields IssueFields `json:"fields"`
}

type IssueFields struct {
	Summary        string          `json:"summary"`
	Status         IssueStatus     `json:"status"`
	IssueType      IssueType       `json:"issuetype"`
	Assignee       *JiraUser       `json:"assignee"`
	Priority       *IssuePriority  `json:"priority"`
	Parent         *ParentIssue    `json:"parent"`
	IssueLinks     []IssueLink     `json:"issuelinks"`
	Description    json.RawMessage `json:"description"`
	Comment        *CommentField   `json:"comment"`
	ResolutionDate *string         `json:"resolutiondate"`
	Created        string          `json:"created"`
}

type CommentField struct {
	Comments []JiraComment `json:"comments"`
	Total    int           `json:"total"`
}

type JiraComment struct {
	ID      string          `json:"id"`
	Author  JiraUser        `json:"author"`
	Body    json.RawMessage `json:"body"`
	Created string          `json:"created"`
}

// bestComment picks the longest, most meaningful comment (likely the resolution note).
func bestComment(comments []JiraComment) string {
	best := ""
	for _, c := range comments {
		text := strings.TrimSpace(adfToText(c.Body))
		if len(text) > len(best) {
			best = text
		}
	}
	return best
}

type IssueStatus struct {
	Name           string         `json:"name"`
	StatusCategory StatusCategory `json:"statusCategory"`
}

type StatusCategory struct {
	ColorName string `json:"colorName"`
	Name      string `json:"name"`
}

type IssueType struct {
	Name    string `json:"name"`
	IconURL string `json:"iconUrl"`
}

type JiraUser struct {
	DisplayName  string            `json:"displayName"`
	EmailAddress string            `json:"emailAddress"`
	AvatarURLs   map[string]string `json:"avatarUrls"`
}

type IssuePriority struct {
	Name    string `json:"name"`
	IconURL string `json:"iconUrl"`
}

type ParentIssue struct {
	ID     string `json:"id"`
	Key    string `json:"key"`
	Fields struct {
		Summary   string      `json:"summary"`
		Status    IssueStatus `json:"status"`
		IssueType IssueType   `json:"issuetype"`
	} `json:"fields"`
}

type IssueLink struct {
	ID           string       `json:"id"`
	Type         LinkType     `json:"type"`
	InwardIssue  *LinkedIssue `json:"inwardIssue"`
	OutwardIssue *LinkedIssue `json:"outwardIssue"`
}

type LinkType struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Inward  string `json:"inward"`
	Outward string `json:"outward"`
}

type LinkedIssue struct {
	ID     string `json:"id"`
	Key    string `json:"key"`
	Fields struct {
		Summary   string      `json:"summary"`
		Status    IssueStatus `json:"status"`
		IssueType IssueType   `json:"issuetype"`
	} `json:"fields"`
}

// hasStoryLink returns true if the issue already has a Story linked —
// either as a direct parent or via an explicit issue link.
func hasStoryLink(issue JiraIssue) bool {
	if issue.Fields.Parent != nil && issue.Fields.Parent.Fields.IssueType.Name == "Story" {
		return true
	}
	for _, link := range issue.Fields.IssueLinks {
		if link.InwardIssue != nil && link.InwardIssue.Fields.IssueType.Name == "Story" {
			return true
		}
		if link.OutwardIssue != nil && link.OutwardIssue.Fields.IssueType.Name == "Story" {
			return true
		}
	}
	return false
}

// adfToText converts Atlassian Document Format (ADF) JSON to plain text.
func adfToText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	// Agile API returns bodies as plain JSON strings; handle that first.
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return strings.TrimSpace(s)
	}
	// Otherwise expect ADF object.
	var doc map[string]interface{}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return ""
	}
	return strings.TrimSpace(extractADFNode(doc))
}

func extractADFNode(node map[string]interface{}) string {
	var sb strings.Builder
	if t, ok := node["text"].(string); ok {
		sb.WriteString(t)
	}
	if content, ok := node["content"].([]interface{}); ok {
		for _, child := range content {
			childMap, ok := child.(map[string]interface{})
			if !ok {
				continue
			}
			sb.WriteString(extractADFNode(childMap))
			if nodeType, ok := childMap["type"].(string); ok {
				switch nodeType {
				case "paragraph", "heading", "listItem", "blockquote", "rule":
					sb.WriteString("\n")
				}
			}
		}
	}
	return sb.String()
}
