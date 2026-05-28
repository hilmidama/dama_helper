import { useEffect, useRef, useState } from 'react'

const BASE = '/api'

interface SyncStatus {
  id: number
  status: 'never' | 'running' | 'done' | 'failed'
  tickets_synced: number
  total_tickets: number
  started_at: string
  finished_at: string
  error: string
}

interface OnCallTicket {
  key: string
  summary: string
  status: string
  issue_type: string
  assignee: string
  created_at: string
  resolved_at: string
  resolution_comment: string
  all_comments: string
}

async function api<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(BASE + path, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.error ?? `Error ${res.status}`)
  return data as T
}

function CommentList({ raw }: { raw: string }) {
  if (!raw) return null
  try {
    const comments: { author: string; body: string; created: string }[] = JSON.parse(raw)
    if (!comments.length) return null
    return (
      <div className="mt-2 space-y-2">
        {comments.map((c, i) => (
          <div key={i} className="bg-white rounded border border-gray-100 px-3 py-2">
            <p className="text-xs font-semibold text-gray-500 mb-0.5">{c.author} · {c.created.slice(0, 10)}</p>
            <p className="text-xs text-gray-700 whitespace-pre-wrap leading-relaxed">{c.body}</p>
          </div>
        ))}
      </div>
    )
  } catch {
    return null
  }
}

function TicketResult({ ticket }: { ticket: OnCallTicket }) {
  const [expanded, setExpanded] = useState(false)
  return (
    <div className="card">
      <div className="p-4">
        <div className="flex items-start justify-between gap-3">
          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-2 flex-wrap mb-1">
              <span className="text-xs font-mono font-bold text-gray-500">{ticket.key}</span>
              <span className="badge bg-green-100 text-green-700">{ticket.status}</span>
              <span className="badge bg-gray-100 text-gray-600">{ticket.issue_type}</span>
            </div>
            <p className="text-sm font-medium text-gray-900">{ticket.summary}</p>
            <div className="flex items-center gap-3 mt-1 text-xs text-gray-400">
              {ticket.assignee && <span>👤 {ticket.assignee}</span>}
              {ticket.resolved_at && <span>✅ Resolved {ticket.resolved_at.slice(0, 10)}</span>}
            </div>
            {ticket.resolution_comment && (
              <p className="mt-2 text-xs text-gray-600 bg-gray-50 rounded px-2 py-1.5 line-clamp-2">
                "{ticket.resolution_comment}"
              </p>
            )}
          </div>
          <button
            className="text-xs text-gray-400 hover:text-gray-700 shrink-0"
            onClick={() => setExpanded(v => !v)}
          >
            {expanded ? '▲ less' : '▼ all comments'}
          </button>
        </div>
      </div>
      {expanded && ticket.all_comments && (
        <div className="border-t border-gray-100 px-4 py-3 bg-gray-50 rounded-b-lg">
          <p className="text-xs font-semibold text-gray-500 uppercase tracking-wide mb-2">Comments</p>
          <CommentList raw={ticket.all_comments} />
        </div>
      )}
    </div>
  )
}

export function OnCall() {
  const [syncStatus, setSyncStatus] = useState<SyncStatus | null>(null)
  const [syncing, setSyncing] = useState(false)
  const pollRef = useRef<ReturnType<typeof setInterval> | null>(null)

  const [query, setQuery] = useState('')
  const [results, setResults] = useState<OnCallTicket[]>([])
  const [searching, setSearching] = useState(false)
  const [searchError, setSearchError] = useState<string | null>(null)

  const [explanation, setExplanation] = useState<string | null>(null)
  const [explaining, setExplaining] = useState(false)
  const [explainError, setExplainError] = useState<string | null>(null)

  // Load last sync status on mount
  useEffect(() => {
    api<SyncStatus>('/oncall/sync/status').then(setSyncStatus).catch(() => {})
  }, [])

  // Poll while syncing
  useEffect(() => {
    if (syncing) {
      pollRef.current = setInterval(async () => {
        try {
          const s = await api<SyncStatus>('/oncall/sync/status')
          setSyncStatus(s)
          if (s.status !== 'running') {
            setSyncing(false)
            clearInterval(pollRef.current!)
          }
        } catch { /* ignore */ }
      }, 2000)
    }
    return () => { if (pollRef.current) clearInterval(pollRef.current) }
  }, [syncing])

  const handleSync = async () => {
    try {
      await api('/oncall/sync', { method: 'POST' })
      setSyncing(true)
    } catch (err: unknown) {
      alert(err instanceof Error ? err.message : 'Sync failed')
    }
  }

  const handleSearch = async () => {
    if (!query.trim()) return
    setSearching(true)
    setSearchError(null)
    setResults([])
    setExplanation(null)
    try {
      const res = await api<{ tickets: OnCallTicket[]; total: number }>(
        `/oncall/search?q=${encodeURIComponent(query)}`
      )
      setResults(res.tickets)
      if (res.tickets.length === 0) setSearchError('No similar tickets found in the database.')
    } catch (err: unknown) {
      setSearchError(err instanceof Error ? err.message : 'Search failed')
    } finally {
      setSearching(false)
    }
  }

  const handleExplain = async () => {
    setExplaining(true)
    setExplainError(null)
    setExplanation(null)
    try {
      const res = await api<{ explanation: string }>('/oncall/explain', {
        method: 'POST',
        body: JSON.stringify({ query, tickets: results.slice(0, 3) }),
      })
      setExplanation(res.explanation)
    } catch (err: unknown) {
      setExplainError(err instanceof Error ? err.message : 'Explain failed')
    } finally {
      setExplaining(false)
    }
  }

  const syncPercent =
    syncStatus && syncStatus.total_tickets > 0
      ? Math.round((syncStatus.tickets_synced / syncStatus.total_tickets) * 100)
      : 0

  return (
    <div className="max-w-4xl">
      <div className="flex items-center justify-between mb-1">
        <h1 className="text-2xl font-bold text-gray-900">On-Call Helper</h1>
      </div>
      <p className="text-sm text-gray-500 mb-6">
        Find how similar past issues were resolved. Paste a description or ticket key to search.
      </p>

      {/* Sync card */}
      <div className="card px-4 py-3 mb-6">
        <div className="flex items-center justify-between gap-4">
          <div className="text-sm">
            {!syncStatus || syncStatus.status === 'never' ? (
              <span className="text-gray-400">No sync yet — run your first sync to populate the database.</span>
            ) : syncStatus.status === 'running' ? (
              <span className="text-blue-600 font-medium">
                Syncing… {syncStatus.tickets_synced}
                {syncStatus.total_tickets > 0 ? ` / ${syncStatus.total_tickets}` : ''} tickets
              </span>
            ) : syncStatus.status === 'done' ? (
              <span className="text-gray-600">
                <span className="font-semibold text-green-700">{syncStatus.tickets_synced} tickets</span> in DB
                {syncStatus.finished_at && (
                  <span className="text-gray-400 ml-2">· last sync {syncStatus.finished_at.slice(0, 10)}</span>
                )}
              </span>
            ) : (
              <span className="text-red-600">Sync failed: {syncStatus.error}</span>
            )}
          </div>
          <button
            className="btn-secondary text-sm shrink-0"
            onClick={handleSync}
            disabled={syncing}
          >
            {syncing ? '⏳ Syncing…' : syncStatus?.status === 'done' ? '↻ Re-sync' : 'Sync Now'}
          </button>
        </div>

        {/* Progress bar */}
        {syncing && (
          <div className="mt-2 h-1 bg-gray-100 rounded-full overflow-hidden">
            {syncStatus && syncStatus.total_tickets > 0 ? (
              <div
                className="h-full bg-blue-400 rounded-full transition-all duration-500"
                style={{ width: `${syncPercent}%` }}
              />
            ) : (
              <div className="h-full bg-blue-400 rounded-full animate-pulse w-full" />
            )}
          </div>
        )}
      </div>

      {/* Search */}
      <div className="mb-4">
        <label className="block text-sm font-medium text-gray-700 mb-1">
          Describe the issue or paste a ticket key
        </label>
        <textarea
          className="input resize-none"
          rows={4}
          placeholder="e.g. Media preview not loading on template detail page after latest deploy…"
          value={query}
          onChange={e => setQuery(e.target.value)}
          onKeyDown={e => { if (e.key === 'Enter' && e.metaKey) handleSearch() }}
        />
        <div className="flex items-center justify-between mt-2">
          <span className="text-xs text-gray-400">⌘↵ to search</span>
          <button
            className="btn-primary"
            onClick={handleSearch}
            disabled={searching || !query.trim()}
          >
            {searching ? 'Searching…' : 'Find Similar'}
          </button>
        </div>
      </div>

      {searchError && (
        <div className="rounded-md bg-yellow-50 border border-yellow-200 px-4 py-3 text-sm text-yellow-800 mb-4">
          {searchError}
        </div>
      )}

      {/* Results */}
      {results.length > 0 && (
        <div className="space-y-3 mb-6">
          <div className="flex items-center justify-between">
            <p className="text-sm font-semibold text-gray-700">
              {results.length} similar resolved ticket{results.length !== 1 ? 's' : ''}
            </p>
            <button
              className="btn bg-purple-50 text-purple-700 border border-purple-200 hover:bg-purple-100 text-sm"
              onClick={handleExplain}
              disabled={explaining}
            >
              {explaining ? '⏳ Analysing…' : '✨ Explain Fix (AI)'}
            </button>
          </div>

          {results.map(t => <TicketResult key={t.key} ticket={t} />)}
        </div>
      )}

      {/* AI explanation */}
      {explainError && (
        <div className="rounded-md bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700 mb-4">
          {explainError}
        </div>
      )}
      {explanation && (
        <div className="card border-purple-200 bg-purple-50 px-5 py-4 mb-6">
          <p className="text-xs font-semibold text-purple-600 uppercase tracking-wide mb-2">✨ AI Fix Explanation</p>
          <div className="text-sm text-gray-800 whitespace-pre-wrap leading-relaxed">{explanation}</div>
        </div>
      )}
    </div>
  )
}
