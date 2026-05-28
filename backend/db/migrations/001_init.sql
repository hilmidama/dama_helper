-- On-Call Helper: ticket store + FTS index

CREATE TABLE IF NOT EXISTS tickets (
    key                TEXT PRIMARY KEY,
    summary            TEXT NOT NULL,
    description        TEXT,
    status             TEXT,
    issue_type         TEXT,
    assignee           TEXT,
    assignee_email     TEXT,
    created_at         TEXT,
    resolved_at        TEXT,
    resolution_comment TEXT,   -- best comment (longest non-trivial one)
    all_comments       TEXT,   -- JSON: [{author, body, created}]
    synced_at          TEXT NOT NULL DEFAULT (datetime('now'))
);

-- FTS5 index over the main table (content table mode)
-- After each sync, run: INSERT INTO tickets_fts(tickets_fts) VALUES('rebuild')
CREATE VIRTUAL TABLE IF NOT EXISTS tickets_fts USING fts5(
    summary,
    description,
    resolution_comment,
    content     = 'tickets',
    content_rowid = 'rowid',
    tokenize    = 'porter ascii'
);

CREATE TABLE IF NOT EXISTS sync_log (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    started_at      TEXT NOT NULL DEFAULT (datetime('now')),
    finished_at     TEXT,
    tickets_synced  INTEGER DEFAULT 0,
    total_tickets   INTEGER DEFAULT 0,
    status          TEXT DEFAULT 'running',  -- running | done | failed
    error           TEXT
);
