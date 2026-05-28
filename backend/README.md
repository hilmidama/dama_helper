# Dama Helper — Backend

Go REST API that proxies Jira Cloud requests and manages local configuration.

## Requirements

- Go 1.21+

## Getting Started

```bash
go run .
```

Server starts on `http://localhost:8080`.

## Configuration

Credentials are stored in `config.json` (auto-created on first save). The file is written with `0600` permissions and never committed.

```json
{
  "jira_url": "https://yourcompany.atlassian.net",
  "email": "you@company.com",
  "api_token": "your-jira-api-token",
  "project": "PROJ"
}
```

Generate an API token at `id.atlassian.com/manage-profile/security/api-tokens`.

## API Endpoints

### Config

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/config` | Get current config (token is masked) |
| `POST` | `/api/config` | Save config |

### Jira

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/jira/my-tickets` | Issues assigned to the authenticated user |
| `GET` | `/api/jira/search?q=text&type=Bug` | Search issues by text and/or type |
| `GET` | `/api/jira/stories?q=text` | Search Story-type issues |
| `GET` | `/api/jira/link-types` | Available Jira issue link types |
| `POST` | `/api/jira/link` | Create a link between two issues |
| `GET` | `/api/jira/ticket/{key}` | Get a single issue by key |

#### POST `/api/jira/link` body

```json
{
  "ticket_key": "PROJ-123",
  "story_key": "PROJ-456",
  "link_type": "Relates"
}
```

`link_type` defaults to `"Relates"` if omitted.

## Project Structure

```
backend/
├── main.go              # Entry point, router, CORS middleware
├── go.mod
├── config.json          # Runtime config (gitignored)
├── handlers/
│   ├── config.go        # Config read/write handlers
│   └── jira.go          # Jira proxy handlers
└── jira/
    └── client.go        # Jira Cloud API client
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Port the server listens on |
