import { useEffect, useState } from 'react'
import { getConfig, saveConfig } from '../api/client'
import type { JiraConfig } from '../types'

export function Settings() {
  const [form, setForm] = useState<JiraConfig>({
    jira_url: '',
    email: '',
    api_token: '',
    project: '',
    anthropic_key: '',
  })
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [message, setMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null)

  useEffect(() => {
    getConfig()
      .then(setForm)
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setSaving(true)
    setMessage(null)
    try {
      await saveConfig(form)
      setMessage({ type: 'success', text: 'Settings saved successfully.' })
    } catch (err: unknown) {
      setMessage({ type: 'error', text: err instanceof Error ? err.message : 'Failed to save.' })
    } finally {
      setSaving(false)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-48 text-gray-400">
        Loading…
      </div>
    )
  }

  return (
    <div className="max-w-xl">
      <h1 className="text-2xl font-bold text-gray-900 mb-1">Settings</h1>
      <p className="text-sm text-gray-500 mb-6">
        Configure your Jira Cloud credentials to get started.
      </p>

      <form onSubmit={handleSubmit} className="card p-6 space-y-5">
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Jira URL
          </label>
          <input
            className="input"
            type="url"
            placeholder="https://yourcompany.atlassian.net"
            value={form.jira_url}
            onChange={e => setForm(f => ({ ...f, jira_url: e.target.value }))}
            required
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Email
          </label>
          <input
            className="input"
            type="email"
            placeholder="you@company.com"
            value={form.email}
            onChange={e => setForm(f => ({ ...f, email: e.target.value }))}
            required
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            API Token
          </label>
          <input
            className="input"
            type="password"
            placeholder="Your Jira API token"
            value={form.api_token}
            onChange={e => setForm(f => ({ ...f, api_token: e.target.value }))}
          />
          <p className="text-xs text-gray-400 mt-1">
            Generate at{' '}
            <span className="font-mono">
              id.atlassian.com/manage-profile/security/api-tokens
            </span>
          </p>
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Project Key{' '}
            <span className="text-gray-400 font-normal">(optional)</span>
          </label>
          <input
            className="input"
            type="text"
            placeholder="e.g. PROJ"
            value={form.project}
            onChange={e =>
              setForm(f => ({ ...f, project: e.target.value.toUpperCase() }))
            }
          />
          <p className="text-xs text-gray-400 mt-1">
            Scopes searches to this project.
          </p>
        </div>

        <hr className="border-gray-200" />

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Anthropic API Key{' '}
            <span className="text-gray-400 font-normal">(for AI Advice)</span>
          </label>
          <input
            className="input"
            type="password"
            placeholder="sk-ant-..."
            value={form.anthropic_key}
            onChange={e => setForm(f => ({ ...f, anthropic_key: e.target.value }))}
          />
          <p className="text-xs text-gray-400 mt-1">
            Used to generate AI advice on the Dashboard. Get yours at{' '}
            <span className="font-mono">console.anthropic.com/settings/keys</span>
          </p>
        </div>

        {message && (
          <div
            className={`rounded-md px-4 py-3 text-sm font-medium ${
              message.type === 'success'
                ? 'bg-green-50 text-green-800'
                : 'bg-red-50 text-red-800'
            }`}
          >
            {message.text}
          </div>
        )}

        <button type="submit" className="btn-primary w-full" disabled={saving}>
          {saving ? 'Saving…' : 'Save Settings'}
        </button>
      </form>
    </div>
  )
}
