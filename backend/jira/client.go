package jira

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Client struct {
	BaseURL string
	Email   string
	Token   string
}

func NewClient(baseURL, email, token string) *Client {
	return &Client{BaseURL: baseURL, Email: email, Token: token}
}

func (c *Client) authHeader() string {
	raw := c.Email + ":" + c.Token
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(raw))
}

func (c *Client) do(method, path string, body interface{}) ([]byte, int, error) {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, reqBody)
	if err != nil {
		return nil, 0, err
	}

	req.Header.Set("Authorization", c.authHeader())
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	return data, resp.StatusCode, err
}

// SearchIssuesPaged is like SearchIssues but supports pagination via startAt.
// SearchIssuesCursor uses cursor-based pagination (nextPageToken) as required
// by the POST /rest/api/3/search/jql endpoint. Pass empty string on first call.
func (c *Client) SearchIssuesCursor(jql string, fields []string, maxResults int, nextPageToken string) ([]byte, error) {
	if maxResults == 0 {
		maxResults = 100
	}
	fieldList := []string{"summary", "status", "issuetype", "assignee", "priority", "parent", "issuelinks", "description"}
	fieldList = append(fieldList, fields...)

	payload := map[string]interface{}{
		"jql":        jql,
		"fields":     fieldList,
		"maxResults": maxResults,
	}
	if nextPageToken != "" {
		payload["nextPageToken"] = nextPageToken
	}

	data, status, err := c.do("POST", "/rest/api/3/search/jql", payload)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("jira returned %d: %s", status, string(data))
	}
	return data, nil
}

// SearchIssues runs a JQL search using the v3 /search/jql endpoint.
func (c *Client) SearchIssues(jql string, fields []string, maxResults int) ([]byte, error) {
	if maxResults == 0 {
		maxResults = 50
	}
	fieldList := []string{"summary", "status", "issuetype", "assignee", "priority", "parent", "issuelinks", "description"}
	fieldList = append(fieldList, fields...)

	payload := map[string]interface{}{
		"jql":        jql,
		"fields":     fieldList,
		"maxResults": maxResults,
	}

	data, status, err := c.do("POST", "/rest/api/3/search/jql", payload)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("jira returned %d: %s", status, string(data))
	}
	return data, nil
}

// GetIssue fetches a single issue by key.
func (c *Client) GetIssue(key string) ([]byte, error) {
	data, status, err := c.do("GET", "/rest/api/3/issue/"+key+"?fields=summary,status,issuetype,assignee,priority,parent,issuelinks,description", nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("jira returned %d: %s", status, string(data))
	}
	return data, nil
}

// GetIssueLinkTypes returns available link type definitions.
func (c *Client) GetIssueLinkTypes() ([]byte, error) {
	data, status, err := c.do("GET", "/rest/api/3/issueLinkType", nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("jira returned %d: %s", status, string(data))
	}
	return data, nil
}

// CreateIssueLink links two issues.
func (c *Client) CreateIssueLink(linkTypeName, inwardKey, outwardKey string) error {
	payload := map[string]interface{}{
		"type":         map[string]string{"name": linkTypeName},
		"inwardIssue":  map[string]string{"key": inwardKey},
		"outwardIssue": map[string]string{"key": outwardKey},
	}
	_, status, err := c.do("POST", "/rest/api/3/issueLink", payload)
	if err != nil {
		return err
	}
	if status >= 400 {
		return fmt.Errorf("jira returned %d", status)
	}
	return nil
}

// GetBoardFilterJQL returns the JQL filter query configured for the board.
// GetBoardIssues fetches issues directly from board 278 using the Agile API.
// Uses GET /rest/agile/1.0/board/{boardID}/issue with offset pagination.
func (c *Client) GetBoardIssues(boardID, maxResults, startAt int, fields []string) ([]byte, error) {
	if maxResults == 0 {
		maxResults = 100
	}
	fieldList := []string{"summary", "status", "issuetype", "assignee", "description", "comment", "resolutiondate", "created"}
	fieldList = append(fieldList, fields...)

	path := fmt.Sprintf("/rest/agile/1.0/board/%d/issue?maxResults=%d&startAt=%d&fields=%s",
		boardID, maxResults, startAt, strings.Join(fieldList, ","))

	data, status, err := c.do("GET", path, nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("jira returned %d: %s", status, string(data))
	}
	return data, nil
}

// GetCurrentUser returns the authenticated user.
func (c *Client) GetCurrentUser() ([]byte, error) {
	data, status, err := c.do("GET", "/rest/api/3/myself", nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("jira returned %d: %s", status, string(data))
	}
	return data, nil
}
