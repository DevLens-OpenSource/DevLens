import { useEffect, useState } from 'react'
import { api, ApiError } from '../api'
import type { ProviderInfo } from '../types'

interface Props {
  open: boolean
  onClose: () => void
  onSaved: (enabled: boolean) => void
}

interface ProviderState {
  enabled: boolean
  provider: string
  model: string
  apiKey: string
  baseUrl: string
  deployment: string
  apiVersion: string
}

const EMPTY: ProviderState = {
  enabled: false,
  provider: '',
  model: '',
  apiKey: '',
  baseUrl: '',
  deployment: '',
  apiVersion: '',
}

export function AISettings({ open, onClose, onSaved }: Props) {
  const [state, setState] = useState<ProviderState>(EMPTY)
  const [providerInfo, setProviderInfo] = useState<ProviderInfo[]>([])
  const [saving, setSaving] = useState(false)
  const [testing, setTesting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [saved, setSaved] = useState(false)
  const [discovered, setDiscovered] = useState<string[]>([])
  const [hasStoredKey, setHasStoredKey] = useState(false)

  const currentInfo = providerInfo.find((p) => p.name === state.provider)

  useEffect(() => {
    if (!open) return
    setError(null)
    setSaved(false)
    setDiscovered([])
    setHasStoredKey(false)
    api
      .aiStatus()
      .then((s) => {
        setProviderInfo(s.providerInfo ?? [])
        setState({
          enabled: s.enabled,
          provider: s.provider ?? '',
          model: s.model ?? '',
          apiKey: '',
          baseUrl: '',
          deployment: '',
          apiVersion: '',
        })
        // If AI is already enabled, a key is configured server-side. We never
        // fetch it; we just mark it so the UI can say a key is stored.
        setHasStoredKey(s.enabled)
      })
      .catch(() => {})
  }, [open])

  if (!open) return null

  const set = <K extends keyof ProviderState>(key: K, value: ProviderState[K]) => {
    setState((s) => ({ ...s, [key]: value }))
    setError(null)
    setSaved(false)
  }

  const handleProviderChange = (name: string) => {
    const info = providerInfo.find((p) => p.name === name)
    setState((s) => ({
      ...s,
      provider: name,
      baseUrl: info?.defaultBaseUrl ?? '',
      model: '',
      deployment: '',
      apiVersion: '',
    }))
    setDiscovered([])
    setError(null)
  }

  const handleTest = async () => {
    setTesting(true)
    setError(null)
    try {
      await api.aiTest({
        provider: state.provider,
        model: state.model,
        apiKey: state.apiKey || undefined,
        baseUrl: state.baseUrl || undefined,
        deployment: state.deployment || undefined,
        apiVersion: state.apiVersion || undefined,
      })
      setError('Connection OK.')
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'Connection test failed.')
    } finally {
      setTesting(false)
    }
  }

  const handleDiscoverModels = async () => {
    setError(null)
    try {
      const res = await api.aiModels(state.provider)
      setDiscovered(res.models ?? [])
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'Model discovery failed.')
    }
  }

  const handleSave = async () => {
    setSaving(true)
    setError(null)
    setSaved(false)
    try {
      // Only send apiKey if the user typed a new one; otherwise the server
      // keeps the stored key. Sending an empty string would clear it.
      const key = state.enabled ? state.apiKey : ''
      await api.aiConfigure({
        enabled: state.enabled,
        provider: state.enabled ? state.provider : '',
        model: state.enabled ? state.model : '',
        apiKey: key,
        baseUrl: state.enabled ? state.baseUrl : '',
        deployment: state.enabled ? state.deployment : '',
        apiVersion: state.enabled ? state.apiVersion : '',
      })
      setSaved(true)
      setHasStoredKey(state.enabled)
      setState((s) => ({ ...s, apiKey: '' }))
      onSaved(state.enabled)
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'Failed to save AI settings.')
    } finally {
      setSaving(false)
    }
  }

  const canSave =
    !state.enabled ||
    (state.provider !== '' &&
      (!currentInfo?.requiresKey || (hasStoredKey || state.apiKey !== '')) &&
      (!currentInfo?.requiresBaseUrl || state.baseUrl !== ''))

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4" onClick={onClose}>
      <div
        className="w-full max-w-lg rounded-lg border border-edge bg-panel p-5 shadow-xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between">
          <h2 className="font-mono text-sm text-code">AI providers</h2>
          <button onClick={onClose} className="font-mono text-xs text-muted hover:text-code">
            ✕
          </button>
        </div>

        <p className="mt-1 text-xs leading-relaxed text-muted">
          AI is optional. Bring your own provider key, model and endpoint. Keys are
          encrypted at rest, never logged, and never returned to the browser.
        </p>

        <label className="mt-4 flex items-center gap-2 text-xs text-muted">
          <input
            type="checkbox"
            checked={state.enabled}
            onChange={(e) => set('enabled', e.target.checked)}
            className="h-4 w-4 accent-teal"
          />
          Enable AI integration
        </label>

        {state.enabled && (
          <div className="mt-4 space-y-3">
            <div>
              <label className="block text-xs text-muted" htmlFor="ai-provider">
                Provider
              </label>
              <select
                id="ai-provider"
                value={state.provider}
                onChange={(e) => handleProviderChange(e.target.value)}
                className="mt-1 w-full rounded-md border border-edge bg-ink-2 px-3 py-2 font-mono text-sm text-code focus:border-teal focus:outline-none"
              >
                <option value="">Select provider</option>
                {providerInfo.map((p) => (
                  <option key={p.name} value={p.name}>
                    {p.label}
                  </option>
                ))}
              </select>
            </div>

            {currentInfo && (
              <>
                {currentInfo.requiresBaseUrl && (
                  <div>
                    <label className="block text-xs text-muted" htmlFor="ai-base-url">
                      Base URL {currentInfo.name === 'ollama' ? '(local endpoint)' : ''}
                    </label>
                    <input
                      id="ai-base-url"
                      value={state.baseUrl}
                      onChange={(e) => set('baseUrl', e.target.value)}
                      placeholder={currentInfo.defaultBaseUrl ?? 'https://example.com/v1'}
                      className="mt-1 w-full rounded-md border border-edge bg-ink-2 px-3 py-2 font-mono text-sm text-code placeholder:text-muted focus:border-teal focus:outline-none"
                    />
                  </div>
                )}

                {currentInfo.name === 'azureopenai' && (
                  <>
                    <div>
                      <label className="block text-xs text-muted" htmlFor="ai-deployment">
                        Deployment name
                      </label>
                      <input
                        id="ai-deployment"
                        value={state.deployment}
                        onChange={(e) => set('deployment', e.target.value)}
                        placeholder="my-gpt4o-deployment"
                        className="mt-1 w-full rounded-md border border-edge bg-ink-2 px-3 py-2 font-mono text-sm text-code placeholder:text-muted focus:border-teal focus:outline-none"
                      />
                    </div>
                    <div>
                      <label className="block text-xs text-muted" htmlFor="ai-api-version">
                        API version
                      </label>
                      <input
                        id="ai-api-version"
                        value={state.apiVersion}
                        onChange={(e) => set('apiVersion', e.target.value)}
                        placeholder="2024-06-01"
                        className="mt-1 w-full rounded-md border border-edge bg-ink-2 px-3 py-2 font-mono text-sm text-code placeholder:text-muted focus:border-teal focus:outline-none"
                      />
                    </div>
                  </>
                )}

                <div>
                  <label className="block text-xs text-muted" htmlFor="ai-model">
                    Model
                  </label>
                  <div className="flex gap-2">
                    <input
                      id="ai-model"
                      value={state.model}
                      onChange={(e) => set('model', e.target.value)}
                      placeholder={currentInfo.modelPlaceholder ?? 'model-identifier'}
                      list="ai-model-list"
                      className="mt-1 w-full rounded-md border border-edge bg-ink-2 px-3 py-2 font-mono text-sm text-code placeholder:text-muted focus:border-teal focus:outline-none"
                    />
                    {currentInfo.supportsDiscovery && (
                      <button
                        type="button"
                        onClick={handleDiscoverModels}
                        className="mt-1 shrink-0 rounded-md border border-edge px-3 py-1 font-mono text-xs text-muted hover:border-teal hover:text-teal"
                      >
                        discover
                      </button>
                    )}
                  </div>
                  {discovered.length > 0 && (
                    <datalist id="ai-model-list">
                      {discovered.map((m) => (
                        <option key={m} value={m} />
                      ))}
                    </datalist>
                  )}
                  {currentInfo.supportsDiscovery && discovered.length === 0 && (
                    <p className="mt-1 text-[10px] text-muted">
                      Click “discover” to list models from this endpoint; or type a
                      model identifier manually.
                    </p>
                  )}
                  {!currentInfo.supportsDiscovery && (
                    <p className="mt-1 text-[10px] text-muted">
                      This provider does not support model discovery; enter a model
                      identifier manually.
                    </p>
                  )}
                </div>

                {currentInfo.requiresKey && (
                  <div>
                    <label className="block text-xs text-muted" htmlFor="ai-key">
                      API key
                    </label>
                    <input
                      id="ai-key"
                      type="password"
                      value={state.apiKey}
                      onChange={(e) => set('apiKey', e.target.value)}
                      placeholder={hasStoredKey ? '•••••••• (stored — leave blank to keep)' : 'sk-…'}
                      autoComplete="off"
                      className="mt-1 w-full rounded-md border border-edge bg-ink-2 px-3 py-2 font-mono text-sm text-code placeholder:text-muted focus:border-teal focus:outline-none"
                    />
                    <p className="mt-1 text-[10px] text-muted">
                      {hasStoredKey
                        ? 'A key is already configured on the server. Enter a new one only to rotate it.'
                        : 'The key is sent once to your own server, encrypted at rest, and never returned.'}
                    </p>
                  </div>
                )}
              </>
            )}

            <div className="flex flex-wrap gap-2">
              <button
                type="button"
                onClick={handleTest}
                disabled={testing || !state.provider}
                className="rounded-md border border-edge px-3 py-1.5 font-mono text-xs text-muted transition hover:border-teal hover:text-teal disabled:cursor-not-allowed disabled:opacity-40"
              >
                {testing ? 'testing…' : 'Test connection'}
              </button>
            </div>
          </div>
        )}

        {error && (
          <p className={`mt-3 text-xs ${error === 'Connection OK.' ? 'text-teal' : 'text-red-400'}`}>
            {error}
          </p>
        )}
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
            disabled={saving || !canSave}
            className="rounded-md bg-teal px-4 py-1.5 font-mono text-xs font-medium text-ink transition hover:bg-teal/90 disabled:cursor-not-allowed disabled:opacity-40"
          >
            {saving ? 'saving…' : 'save'}
          </button>
        </div>
      </div>
    </div>
  )
}
