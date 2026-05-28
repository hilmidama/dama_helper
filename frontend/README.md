# Dama Helper — Frontend

React + Vite + TypeScript + Tailwind CSS interface for managing Jira ticket links.

## Requirements

- Node.js 18+
- npm 9+

## Getting Started

```bash
npm install
npm run dev
```

App runs at `http://localhost:5173`. Requests to `/api/*` are proxied to the backend at `http://localhost:8080`.

> Start the backend first before using the app.

## Pages

| Route | Page | Description |
|-------|------|-------------|
| `/` | Dashboard | Jira issues assigned to you with quick "Link to Story" action |
| `/link` | Link Ticket | Search any ticket + search a Story → create a Jira link |
| `/settings` | Settings | Configure Jira URL, email, API token, and project key |

## Project Structure

```
frontend/
├── index.html
├── vite.config.ts       # Vite config + /api proxy to backend
├── tailwind.config.js
├── postcss.config.js
├── tsconfig.json
└── src/
    ├── main.tsx         # React entry point
    ├── App.tsx          # Router setup
    ├── index.css        # Tailwind directives + component classes
    ├── api/
    │   └── client.ts    # Typed fetch wrappers for all backend endpoints
    ├── types/
    │   └── index.ts     # Shared TypeScript interfaces (Jira types)
    ├── components/
    │   ├── Navbar.tsx   # Top navigation bar
    │   └── TicketCard.tsx  # Reusable Jira issue card
    └── pages/
        ├── Dashboard.tsx   # My tickets list
        ├── LinkPage.tsx    # Ticket → Story linking UI
        └── Settings.tsx    # Jira credentials form
```

## Available Scripts

| Script | Description |
|--------|-------------|
| `npm run dev` | Start dev server with hot reload |
| `npm run build` | Type-check and build for production |
| `npm run preview` | Preview the production build locally |
