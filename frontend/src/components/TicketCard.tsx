import { useState } from 'react'
import type { JiraIssue } from '../types'
import { adfToText } from '../utils/adf'
import { useJiraBaseUrl, jiraTicketUrl } from '../hooks/useJiraBaseUrl'

interface Props {
  ticket: JiraIssue
  selected?: boolean
  onClick?: () => void
  action?: React.ReactNode
}

const STATUS_COLORS: Record<string, string> = {
  'To Do': 'bg-gray-100 text-gray-700',
  'In Progress': 'bg-blue-100 text-blue-700',
  'Done': 'bg-green-100 text-green-700',
  'In Review': 'bg-yellow-100 text-yellow-700',
}

const TYPE_EMOJI: Record<string, string> = {
  Story: '📖',
  Bug: '🐛',
  Task: '✅',
  'Sub-task': '↳',
  Epic: '⚡',
  'Fast Track': '🚀',
}

export function TicketCard({ ticket, selected, onClick, action }: Props) {
  const [expanded, setExpanded] = useState(false)
  const { fields, key } = ticket
  const statusColor = STATUS_COLORS[fields.status.name] ?? 'bg-purple-100 text-purple-700'
  const typeEmoji = TYPE_EMOJI[fields.issuetype.name] ?? '🎫'
  const description = adfToText(fields.description).trim()
  const ticketUrl = jiraTicketUrl(useJiraBaseUrl(), key)

  return (
    <div
      className={`card transition-all ${
        onClick ? 'cursor-pointer hover:border-blue-400' : ''
      } ${selected ? 'border-blue-500 ring-2 ring-blue-200' : ''}`}
    >
      {/* Main row */}
      <div className="p-4" onClick={onClick}>
        <div className="flex items-start justify-between gap-3">
          <div className="flex-1 min-w-0">
            {/* Header: type, key, status, priority */}
            <div className="flex items-center gap-2 mb-1 flex-wrap">
              <span title={fields.issuetype.name}>{typeEmoji}</span>
              {ticketUrl ? (
                <a
                  href={ticketUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  onClick={e => e.stopPropagation()}
                  title={`Open ${key} in Jira (new tab)`}
                  className="text-xs font-mono font-semibold text-blue-600 hover:text-blue-800 hover:underline shrink-0 inline-flex items-center gap-0.5"
                >
                  {key}
                  <svg className="w-3 h-3" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                    <path d="M11 3a1 1 0 100 2h2.586l-6.293 6.293a1 1 0 101.414 1.414L15 6.414V9a1 1 0 102 0V4a1 1 0 00-1-1h-5z" />
                    <path d="M5 5a2 2 0 00-2 2v8a2 2 0 002 2h8a2 2 0 002-2v-3a1 1 0 10-2 0v3H5V7h3a1 1 0 000-2H5z" />
                  </svg>
                </a>
              ) : (
                <span className="text-xs font-mono font-semibold text-gray-500 shrink-0">{key}</span>
              )}
              <span className={`badge ${statusColor}`}>{fields.status.name}</span>
              {fields.priority && (
                <img
                  src={fields.priority.iconUrl}
                  alt={fields.priority.name}
                  className="w-4 h-4"
                  title={fields.priority.name}
                />
              )}
            </div>

            {/* Summary */}
            <p className="text-sm font-medium text-gray-900">{fields.summary}</p>

            {/* Assignee */}
            {fields.assignee && (
              <div className="flex items-center gap-1 mt-1.5">
                <img
                  src={fields.assignee.avatarUrls['48x48']}
                  alt={fields.assignee.displayName}
                  className="w-5 h-5 rounded-full"
                />
                <span className="text-xs text-gray-500">{fields.assignee.displayName}</span>
              </div>
            )}

            {/* Parent */}
            {fields.parent && (
              <p className="text-xs text-gray-400 mt-1">
                <span className="font-mono">{fields.parent.key}</span>
                {' — '}
                {fields.parent.fields.summary}
              </p>
            )}
          </div>

          {/* Actions */}
          <div className="flex flex-col items-end gap-2 shrink-0" onClick={e => e.stopPropagation()}>
            {action}
            {/* Expand toggle */}
            <button
              className="text-xs text-gray-400 hover:text-gray-700 transition-colors"
              onClick={() => setExpanded(v => !v)}
              title={expanded ? 'Collapse' : 'Expand details'}
            >
              {expanded ? '▲ less' : '▼ details'}
            </button>
          </div>
        </div>
      </div>

      {/* Expanded details */}
      {expanded && (
        <div className="border-t border-gray-100 px-4 py-3 bg-gray-50 rounded-b-lg space-y-3">
          {/* Description */}
          <div>
            <p className="text-xs font-semibold text-gray-500 uppercase tracking-wide mb-1">Description</p>
            {description ? (
              <p className="text-xs text-gray-700 whitespace-pre-wrap leading-relaxed">{description}</p>
            ) : (
              <p className="text-xs text-gray-400 italic">No description.</p>
            )}
          </div>

          {/* Issue links */}
          {fields.issuelinks && fields.issuelinks.length > 0 && (
            <div>
              <p className="text-xs font-semibold text-gray-500 uppercase tracking-wide mb-1">Linked Issues</p>
              <ul className="space-y-1">
                {fields.issuelinks.map(link => {
                  const linked = link.inwardIssue ?? link.outwardIssue
                  const rel = link.inwardIssue ? link.type.inward : link.type.outward
                  if (!linked) return null
                  return (
                    <li key={link.id} className="text-xs text-gray-600">
                      <span className="text-gray-400">{rel}</span>{' '}
                      <span className="font-mono font-semibold">{linked.key}</span>
                      {' — '}
                      {linked.fields.summary}
                    </li>
                  )
                })}
              </ul>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
