import { useEffect, useState } from 'react'
import { api, ApiError } from '../api'

interface Props {
  open: boolean
  onClose: () => void
  onSaved: (enabled: boolean) => void
}

export function AISettings({ open, onClose, onSaved }: Props) {
  const [enabled, setEnabled] = useState(false)
  const [providers, setProviders] = useState<string[]>([])
  const [provider, setProvider] = useState('')
  const [model, setModel] = useState('')
  const [apiKey, setApiKey] = useState('')
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    if (!open) return
    setError(null)
    setSaved(false)
    api
      .aiStatus()
      .then((s) => {
        setEnabled(s.enabled)
        setProvider(s.provider ?? '')
        setModel(s.model ?? '')
        setProviders(s.providers ?? [])
      })
      .catch(() => {})
  }, [open])

  if (!open) return null

  const handleSave = async () => {
    setSaving(true)
    setError(null)
    setSaved(false)
    try {
      await api.aiConfigure({
        enabled,
        provider: enabled ? provider : '',
        model: enabled ? model : '',
        apiKey: enabled ? apiKey : '',
      })
      setSaved(true)
      onSaved(enabled)
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'Failed to save AI settings.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4" onClick={onClose}>
      <div
        className="w-full max-w-md rounded-lg border border-edge bg-panel p-5 shadow-xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between">
          <h2 className="font-mono text-sm text-code">AI settings</h2>
          <button onClick={onClose} className="font-mono text-xs text-muted hover:text-code">
            ✕
          </button>
        </div>

        <p className="mt-1 text-xs leading-relaxed text-muted">
          AI is optional. Configure your own provider key and model. Keys stay on your
          infrastructure and are never logged or committed.
        </p>

        <label className="mt-4 flex items-center gap-2 text-xs text-muted">
          <input
            type="checkbox"
            checked={enabled}
            onChange={(e) => setEnabled(e.target.checked)}
            className="h-4 w-4 accent-teal"
          />
          Enable AI integration
        </label>

        {enabled && (
          <div className="mt-4 space-y-3">
            <div>
              <label className="block text-xs text-muted" htmlFor="ai-provider">
                Provider
              </label>
              <select
                id="ai-provider"
                value={provider}
                onChange={(e) => setProvider(e.target.value)}
                className="mt-1 w-full rounded-md border border-edge bg-ink-2 px-3 py-2 font-mono text-sm text-code focus:border-teal focus:outline-none"
              >
                <option value="">Select provider</option>
                {providers.map((p) => (
                  <option key={p} value={p}>
                    {p}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className="block text-xs text-muted" htmlFor="ai-model">
                Model
              </label>
              <input
                id="ai-model"
                value={model}
                onChange={(e) => setModel(e.target.value)}
                placeholder="e.g. gpt-4o, claude-sonnet-4-5, gemini-1.5-pro"
                className="mt-1 w-full rounded-md border border-edge bg-ink-2 px-3 py-2 font-mono text-sm text-code placeholder:text-muted focus:border-teal focus:outline-none"
              />
            </div>

            <div>
              <label className="block text-xs text-muted" htmlFor="ai-key">
                API key
              </label>
              <input
                id="ai-key"
                type="password"
                value={apiKey}
                onChange={(e) => setApiKey(e.target.value)}
                placeholder="sk-…"
                autoComplete="off"
                className="mt-1 w-full rounded-md border border-edge bg-ink-2 px-3 py-2 font-mono text-sm text-code placeholder:text-muted focus:border-teal focus:outline-none"
              />
            </div>
          </div>
        )}

        {error && <p className="mt-3 text-xs text-red-400">{error}</p>}
        {saved && <p className="mt-3 text-xs text-teal">Settings saved.</p>}

        <div className="mt-5 flex justify-end gap-2">
          <button
            onClick={onClose}
            className="rounded-md border border-edge px-3 py-1.5 font-mono text-xs text-muted transition hover:border-teal hover:text-teal"
          >
            close
          </button>
          <button
            onClick={handleSave}
            disabled={saving || (enabled && (!provider || !apiKey))}
            className="rounded-md bg-teal px-4 py-1.5 font-mono text-xs font-medium text-ink transition hover:bg-teal/90 disabled:cursor-not-allowed disabled:opacity-40"
          >
            {saving ? 'saving…' : 'save'}
          </button>
        </div>
      </div>
    </div>
  )
}
