import { useEffect, useState } from 'react'
import { useLocation } from 'react-router-dom'
import {
  searchTickets,
  searchStories,
  getLinkTypes,
  createLink,
  getAdvice,
  getTicket,
} from '../api/client'
import { TicketCard } from '../components/TicketCard'
import type { JiraIssue, IssueLinkType } from '../types'

function useDebounce<T>(value: T, delay = 400): T {
  const [debounced, setDebounced] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setDebounced(value), delay)
    return () => clearTimeout(t)
  }, [value, delay])
  return debounced
}

// Parse the best-match story key from Claude's response.
// Returns null if Claude said NONE or couldn't find a match.
function parseBestMatchKey(advice: string): string | null {
  const match = advice.match(/\*\*Best match:\*\*\s+([A-Z]+-\d+|NONE)/i)
  if (!match) return null
  if (match[1].toUpperCase() === 'NONE') return null
  return match[1]
}

interface LocationState {
  ticket?: JiraIssue
}

export function LinkPage() {
  const location = useLocation()
  const preselected = (location.state as LocationState)?.ticket ?? null

  // Ticket side
  const [ticketQuery, setTicketQuery] = useState('')
  const [ticketResults, setTicketResults] = useState<JiraIssue[]>([])
  const [ticketLoading, setTicketLoading] = useState(false)
  const [selectedTicket, setSelectedTicket] = useState<JiraIssue | null>(preselected)

  // Story side
  const [storyQuery, setStoryQuery] = useState('')
  const [storyResults, setStoryResults] = useState<JiraIssue[]>([])
  const [storyLoading, setStoryLoading] = useState(false)
  const [selectedStory, setSelectedStory] = useState<JiraIssue | null>(null)

  // AI advice
  const [advice, setAdvice] = useState<string | null>(null)
  const [adviceLoading, setAdviceLoading] = useState(false)
  const [adviceError, setAdviceError] = useState<string | null>(null)
  const [suggestedKey, setSuggestedKey] = useState<string | null>(null)
  const [noMatch, setNoMatch] = useState(false)

  // Link
  const [linkTypes, setLinkTypes] = useState<IssueLinkType[]>([])
  const [selectedLinkType, setSelectedLinkType] = useState('Relates')
  const [linking, setLinking] = useState(false)
  const [result, setResult] = useState<{ type: 'success' | 'error'; text: string } | null>(null)

  const debouncedTicketQ = useDebounce(ticketQuery)
  const debouncedStoryQ = useDebounce(storyQuery)

  // Reset advice when ticket changes
  useEffect(() => {
    setAdvice(null)
    setAdviceError(null)
    setSuggestedKey(null)
    setNoMatch(false)
  }, [selectedTicket])

  // Load link types
  useEffect(() => {
    getLinkTypes()
      .then(res => {
        setLinkTypes(res.issueLinkTypes)
        const relates = res.issueLinkTypes.find(t => t.name === 'Relates')
        setSelectedLinkType(relates?.name ?? res.issueLinkTypes[0]?.name ?? 'Relates')
      })
      .catch(() => {})
  }, [])

  // Search tickets
  useEffect(() => {
    if (!debouncedTicketQ) { setTicketResults([]); return }
    setTicketLoading(true)
    searchTickets(debouncedTicketQ)
      .then(res => setTicketResults(res.issues))
      .catch(() => setTicketResults([]))
      .finally(() => setTicketLoading(false))
  }, [debouncedTicketQ])

  // Search stories
  useEffect(() => {
    setStoryLoading(true)
    searchStories(debouncedStoryQ)
      .then(res => setStoryResults(res.issues))
      .catch(() => setStoryResults([]))
      .finally(() => setStoryLoading(false))
  }, [debouncedStoryQ])

  const handleGetAdvice = async () => {
    if (!selectedTicket) return
    setAdvice(null)
    setAdviceError(null)
    setSuggestedKey(null)
    setNoMatch(false)
    setSelectedStory(null)
    setAdviceLoading(true)
    try {
      const res = await getAdvice(selectedTicket.key)
      setAdvice(res.advice)
      const key = parseBestMatchKey(res.advice)
      setSuggestedKey(key)

      if (key) {
        // Auto-fetch and select the suggested story
        const story = await getTicket(key)
        setSelectedStory(story)
        setStoryResults(prev =>
          prev.find(s => s.key === key) ? prev : [story, ...prev]
        )
      } else {
        setNoMatch(true)
      }
    } catch (err: unknown) {
      setAdviceError(err instanceof Error ? err.message : 'Failed to get advice')
    } finally {
      setAdviceLoading(false)
    }
  }

  const handleLink = async () => {
    if (!selectedTicket || !selectedStory) return
    setLinking(true)
    setResult(null)
    try {
      await createLink(selectedTicket.key, selectedStory.key, selectedLinkType)
      setResult({
        type: 'success',
        text: `${selectedTicket.key} linked to ${selectedStory.key} (${selectedLinkType}).`,
      })
    } catch (err: unknown) {
      setResult({
        type: 'error',
        text: err instanceof Error ? err.message : 'Failed to create link.',
      })
    } finally {
      setLinking(false)
    }
  }

  return (
    <div>
      <h1 className="text-2xl font-bold text-gray-900 mb-1">Link Ticket to Story</h1>
      <p className="text-sm text-gray-500 mb-6">
        Select a ticket, get an AI suggestion for which story to link it to, then confirm.
      </p>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
        {/* LEFT — Ticket */}
        <div>
          <h2 className="text-sm font-semibold text-gray-700 uppercase tracking-wide mb-3">
            1. Select Ticket
          </h2>
          <input
            className="input mb-3"
            placeholder="Search tickets by text…"
            value={ticketQuery}
            onChange={e => setTicketQuery(e.target.value)}
          />

          {selectedTicket && (
            <div className="mb-3">
              <p className="text-xs font-medium text-blue-600 mb-1">Selected:</p>
              <TicketCard
                ticket={selectedTicket}
                selected
                action={
                  <button
                    className="text-xs text-red-500 hover:text-red-700"
                    onClick={() => { setSelectedTicket(null) }}
                  >
                    Clear
                  </button>
                }
              />

              {/* AI Advice button — only shown when a ticket is selected */}
              <button
                className="mt-2 w-full btn bg-purple-50 text-purple-700 border border-purple-200 hover:bg-purple-100 text-sm"
                onClick={handleGetAdvice}
                disabled={adviceLoading}
              >
                {adviceLoading ? '⏳ Finding best story…' : '✨ Get AI Story Suggestion'}
              </button>

              {/* Advice result */}
              {adviceError && (
                <div className="mt-2 rounded-md bg-red-50 border border-red-200 px-3 py-2 text-xs text-red-700">
                  {adviceError}
                </div>
              )}
              {advice && (
                <div className={`mt-2 rounded-md border px-3 py-3 ${noMatch ? 'bg-yellow-50 border-yellow-200' : 'bg-purple-50 border-purple-200'}`}>
                  <p className={`text-xs font-semibold mb-1 ${noMatch ? 'text-yellow-600' : 'text-purple-600'}`}>
                    {noMatch ? '⚠️ No matching story found' : `✨ Auto-selected ${suggestedKey}`}
                  </p>
                  <p className="text-xs text-gray-700 whitespace-pre-wrap leading-relaxed">{advice}</p>
                  {noMatch && (
                    <p className="mt-2 text-xs text-yellow-700 font-medium">
                      Please select a story manually from the right panel.
                    </p>
                  )}
                </div>
              )}
            </div>
          )}

          {ticketLoading && <p className="text-xs text-gray-400 py-2">Searching…</p>}

          <div className="space-y-2 max-h-80 overflow-y-auto">
            {ticketResults
              .filter(t => t.id !== selectedTicket?.id)
              .map(ticket => (
                <TicketCard
                  key={ticket.id}
                  ticket={ticket}
                  onClick={() => setSelectedTicket(ticket)}
                />
              ))}
          </div>
        </div>

        {/* RIGHT — Story */}
        <div>
          <h2 className="text-sm font-semibold text-gray-700 uppercase tracking-wide mb-3">
            2. Select User Story
            {suggestedKey && (
              <span className="ml-2 text-purple-600 normal-case font-normal">
                (AI suggests <span className="font-mono font-semibold">{suggestedKey}</span>)
              </span>
            )}
          </h2>
          <input
            className="input mb-3"
            placeholder="Search stories by text…"
            value={storyQuery}
            onChange={e => setStoryQuery(e.target.value)}
          />

          {selectedStory && (
            <div className="mb-3">
              <p className="text-xs font-medium text-blue-600 mb-1">Selected:</p>
              <TicketCard
                ticket={selectedStory}
                selected
                action={
                  <button
                    className="text-xs text-red-500 hover:text-red-700"
                    onClick={() => setSelectedStory(null)}
                  >
                    Clear
                  </button>
                }
              />
            </div>
          )}

          {storyLoading && <p className="text-xs text-gray-400 py-2">Searching…</p>}

          <div className="space-y-2 max-h-96 overflow-y-auto">
            {storyResults
              .filter(s => s.id !== selectedStory?.id)
              .map(story => {
                const isSuggested = suggestedKey && story.key === suggestedKey
                return (
                  <div key={story.id} className={isSuggested ? 'ring-2 ring-purple-400 rounded-lg' : ''}>
                    {isSuggested && (
                      <p className="text-xs text-purple-600 font-semibold px-2 pt-1">✨ AI suggestion</p>
                    )}
                    <TicketCard
                      ticket={story}
                      selected={story.id === selectedStory?.id}
                      onClick={() => setSelectedStory(story)}
                    />
                  </div>
                )
              })}
          </div>
        </div>
      </div>

      {/* Link action bar */}
      <div className="card p-4 flex flex-col sm:flex-row items-start sm:items-center gap-4">
        <div className="flex-1">
          <label className="block text-sm font-medium text-gray-700 mb-1">
            3. Link Type
          </label>
          <select
            className="input w-auto"
            value={selectedLinkType}
            onChange={e => setSelectedLinkType(e.target.value)}
          >
            {linkTypes.length > 0
              ? linkTypes.map(lt => <option key={lt.id} value={lt.name}>{lt.name}</option>)
              : <option>Relates</option>
            }
          </select>
        </div>

        <div className="flex flex-col items-start sm:items-end gap-2">
          {selectedTicket && selectedStory && (
            <p className="text-xs text-gray-500">
              <span className="font-mono font-semibold">{selectedTicket.key}</span>
              {' → '}
              <span className="font-mono font-semibold">{selectedStory.key}</span>
            </p>
          )}
          <button
            className="btn-primary"
            disabled={!selectedTicket || !selectedStory || linking}
            onClick={handleLink}
          >
            {linking ? 'Creating link…' : 'Create Link in Jira'}
          </button>
        </div>
      </div>

      {result && (
        <div
          className={`mt-4 rounded-md px-4 py-3 text-sm font-medium border ${
            result.type === 'success'
              ? 'bg-green-50 text-green-800 border-green-200'
              : 'bg-red-50 text-red-800 border-red-200'
          }`}
        >
          {result.type === 'success' ? '✅ ' : '❌ '}
          {result.text}
        </div>
      )}
    </div>
  )
}
