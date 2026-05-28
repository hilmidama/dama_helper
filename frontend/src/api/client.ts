import type {
  JiraConfig,
  SearchResult,
  UnlinkedResult,
  JiraIssue,
  LinkTypesResult,
} from '../types'

const BASE = '/api'

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(BASE + path, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })
  const data = await res.json()
  if (!res.ok) {
    throw new Error(data.error ?? `Request failed: ${res.status}`)
  }
  return data as T
}

// Config
export const getConfig = () => request<JiraConfig>('/config')
export const saveConfig = (cfg: JiraConfig) =>
  request<{ status: string }>('/config', {
    method: 'POST',
    body: JSON.stringify(cfg),
  })

// Unlinked tickets (no Story linked yet)
export const getMyTickets = (from?: string, to?: string) => {
  const params = new URLSearchParams()
  if (from) params.set('from', from)
  if (to) params.set('to', to)
  return request<UnlinkedResult>(`/jira/my-tickets?${params}`)
}

// AI advice for a ticket
export const getAdvice = (key: string) =>
  request<{ advice: string }>(`/jira/advice?key=${encodeURIComponent(key)}`)

// Search tickets (any type)
export const searchTickets = (q: string, type?: string) => {
  const params = new URLSearchParams()
  if (q) params.set('q', q)
  if (type) params.set('type', type)
  return request<SearchResult>(`/jira/search?${params}`)
}

// Search Stories
export const searchStories = (q: string) => {
  const params = new URLSearchParams()
  if (q) params.set('q', q)
  return request<SearchResult>(`/jira/stories?${params}`)
}

// Get single ticket
export const getTicket = (key: string) =>
  request<JiraIssue>(`/jira/ticket/${key}`)

// Get link types
export const getLinkTypes = () =>
  request<LinkTypesResult>('/jira/link-types')

// Create link between ticket and story
export const createLink = (
  ticketKey: string,
  storyKey: string,
  linkType: string = 'Relates'
) =>
  request<{ status: string }>('/jira/link', {
    method: 'POST',
    body: JSON.stringify({
      ticket_key: ticketKey,
      story_key: storyKey,
      link_type: linkType,
    }),
  })
