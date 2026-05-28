import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { getMyTickets } from '../api/client'
import { TicketCard } from '../components/TicketCard'
import type { JiraIssue } from '../types'

function defaultDateRange() {
  const now = new Date()
  const from = new Date(now)
  from.setMonth(from.getMonth() - 5)
  const to = new Date(now)
  to.setMonth(to.getMonth() + 2)
  const fmt = (d: Date) => d.toISOString().split('T')[0]
  return { from: fmt(from), to: fmt(to) }
}

export function Dashboard() {
  const { from: defaultFrom, to: defaultTo } = defaultDateRange()
  const [from, setFrom] = useState(defaultFrom)
  const [to, setTo] = useState(defaultTo)

  const [tickets, setTickets] = useState<JiraIssue[]>([])
  const [total, setTotal] = useState(0)
  const [totalFound, setTotalFound] = useState(0)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const navigate = useNavigate()

  const fetchTickets = () => {
    setLoading(true)
    setError(null)
    getMyTickets(from, to)
      .then(res => {
        setTickets(res.issues ?? [])
        setTotal(res.total)
        setTotalFound(res.total_found)
      })
      .catch(err => setError(err.message))
      .finally(() => setLoading(false))
  }

  useEffect(() => { fetchTickets() }, []) // eslint-disable-line react-hooks/exhaustive-deps

  return (
    <div>
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-6">
        <div>
          <div className="flex items-center gap-3">
            <h1 className="text-2xl font-bold text-gray-900">Unlinked Tickets</h1>
            {!loading && !error && (
              <span className="badge bg-blue-100 text-blue-700 text-sm px-3 py-1">
                {total} unlinked
              </span>
            )}
            {!loading && !error && totalFound > total && (
              <span className="text-xs text-gray-400">
                ({totalFound - total} already linked, hidden)
              </span>
            )}
          </div>
          <p className="text-sm text-gray-500 mt-0.5">
            Task / Bug / Fast Track tickets with no Story linked yet
          </p>
        </div>
        <button className="btn-primary shrink-0" onClick={() => navigate('/link')}>
          + Link to Story
        </button>
      </div>

      {/* Date filter */}
      <div className="card px-4 py-3 flex flex-wrap items-center gap-3 mb-6">
        <span className="text-sm font-medium text-gray-600">Created between</span>
        <input type="date" className="input w-auto" value={from} onChange={e => setFrom(e.target.value)} />
        <span className="text-sm text-gray-400">→</span>
        <input type="date" className="input w-auto" value={to} onChange={e => setTo(e.target.value)} />
        <button className="btn-secondary" onClick={fetchTickets} disabled={loading}>
          {loading ? 'Loading…' : 'Apply'}
        </button>
      </div>

      {/* Error */}
      {error && (
        <div className="rounded-md bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700 mb-4">
          <strong>Error:</strong> {error}
          {error.includes('configured') && (
            <> — <button className="underline" onClick={() => navigate('/settings')}>go to Settings</button></>
          )}
        </div>
      )}

      {/* Loading skeleton */}
      {loading && (
        <div className="space-y-3">
          {[1, 2, 3].map(i => (
            <div key={i} className="card p-4 animate-pulse">
              <div className="h-4 bg-gray-100 rounded w-1/4 mb-2" />
              <div className="h-4 bg-gray-100 rounded w-3/4" />
            </div>
          ))}
        </div>
      )}

      {/* Empty state */}
      {!loading && !error && tickets.length === 0 && (
        <div className="card p-12 text-center text-gray-400">
          <p className="text-3xl mb-2">🎉</p>
          <p className="font-medium">All caught up — no unlinked tickets in this date range.</p>
        </div>
      )}

      {/* Ticket list */}
      {!loading && (
        <div className="space-y-3">
          {tickets.map(ticket => (
            <TicketCard
              key={ticket.id}
              ticket={ticket}
              action={
                <button
                  className="btn-secondary text-xs"
                  onClick={() => navigate('/link', { state: { ticket } })}
                >
                  Link to Story
                </button>
              }
            />
          ))}
        </div>
      )}
    </div>
  )
}
