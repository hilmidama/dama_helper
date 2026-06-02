import { useEffect, useState } from 'react'
import { getConfig } from '../api/client'

// Module-level cache so the config is fetched once and shared across every
// TicketCard, regardless of which page mounts them.
let cached: string | null = null
let inflight: Promise<string> | null = null

function load(): Promise<string> {
  if (cached !== null) return Promise.resolve(cached)
  if (!inflight) {
    inflight = getConfig()
      .then(cfg => {
        cached = (cfg.jira_url ?? '').replace(/\/+$/, '')
        return cached
      })
      .catch(() => {
        cached = ''
        return ''
      })
  }
  return inflight
}

// Returns the Jira base URL (no trailing slash), or '' until loaded / if unset.
export function useJiraBaseUrl(): string {
  const [url, setUrl] = useState(cached ?? '')
  useEffect(() => {
    let active = true
    load().then(u => { if (active) setUrl(u) })
    return () => { active = false }
  }, [])
  return url
}

// Build the browse URL for an issue key, or null when no base URL is set.
export function jiraTicketUrl(baseUrl: string, key: string): string | null {
  if (!baseUrl) return null
  return `${baseUrl}/browse/${encodeURIComponent(key)}`
}
