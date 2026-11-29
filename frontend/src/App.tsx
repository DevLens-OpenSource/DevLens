import { useCallback, useEffect, useState } from 'react'
import { api, ApiError } from './api'
import type { Job, Graph } from './api'
import { GraphView } from './components/GraphView'

const POLL_MS = 1500

function App() {
  const [url, setUrl] = useState('')
  const [job, setJob] = useState<Job | null>(null)
  const [graph, setGraph] = useState<Graph | null>(null)
  const [startError, setStartError] = useState<string | null>(null)
  const [pollError, setPollError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [aiEnabled, setAiEnabled] = useState(false)

  useEffect(() => {
    api.aiStatus().then((s) => setAiEnabled(s.enabled)).catch(() => {})
  }, [])

  const submit = useCallback(async () => {
    const clean = url.trim()
    if (!clean) {
      setStartError('Enter a GitHub repository URL to analyse.')
      return
    }
    // Light validation for the common case.
    if (!/^https?:\/\//.test(clean)) {
      setStartError('Please use a full URL, for example https://github.com/owner/repo')
      return
    }
    setSubmitting(true)
    setStartError(null)
    setGraph(null)
    setPollError(null)
    try {
      const created = await api.createJob({ type: 'github', url: clean })
      setJob(created)
    } catch (e) {
      setStartError(e instanceof ApiError ? e.message : 'Failed to start analysis.')
    } finally {
      setSubmitting(false)
    }
  }, [url])

  // Poll while active.
  useEffect(() => {
    if (!job) return
    const isTerminal = job.status === 'completed' || job.status === 'failed' || job.status === 'cancelled'
    if (isTerminal) return

    const timer = window.setInterval(async () => {
      try {
        const updated = await api.getJob(job.jobId)
        setJob(updated)
        setPollError(null)
        if (updated.status === 'completed' && updated.result?.graphId) {
          const g = await api.getGraph(updated.result.graphId)
          setGraph(g)
        }
        if (updated.status === 'failed') {
          const msg = updated.errors?.[0]?.message ?? 'Analysis failed.'
          setPollError(msg)
        }
      } catch (e) {
        setPollError(e instanceof ApiError ? e.message : 'Polling failed.')
      }
    }, POLL_MS)
    return () => window.clearInterval(timer)
  }, [job])

  const terminal = job?.status === 'completed' || job?.status === 'failed' || job?.status === 'cancelled'

  return (
    <div className="flex h-full flex-col">
      <header className="flex items-center justify-between border-b border-edge px-6 py-3">
        <div className="flex items-baseline gap-3">
          <span className="font-mono text-lg font-semibold tracking-tight text-teal">DevLens</span>
          <span className="font-mono text-xs text-muted">RepoMap / 1.0</span>
        </div>
        <div className="flex items-center gap-3">
          <span className="font-mono text-xs text-muted">
            AI {aiEnabled ? 'enabled' : 'disabled'}
          </span>
          <span className="h-2 w-2 rounded-full bg-teal" title="gateway connected" />
        </div>
      </header>

      <div className="flex min-h-0 flex-1">
        <aside className="w-80 shrink-0 overflow-y-auto border-r border-edge p-5">
          <h2 className="text-sm font-medium text-code">Analyse a repository</h2>
          <p className="mt-1 text-xs leading-relaxed text-muted">
            Paste a public GitHub URL to map its structure, languages, components and dependencies.
          </p>
          <form
            className="mt-4 space-y-3"
            onSubmit={(e) => {
              e.preventDefault()
              submit()
            }}
          >
            <label className="block text-xs text-muted" htmlFor="repo-url">
              Repository URL
            </label>
            <input
              id="repo-url"
              value={url}
              onChange={(e) => setUrl(e.target.value)}
              placeholder="https://github.com/owner/repo"
              className="w-full rounded-md border border-edge bg-ink-2 px-3 py-2 font-mono text-sm text-code placeholder:text-muted focus:border-teal focus:outline-none"
              spellCheck={false}
            />
            {startError && <p className="text-xs text-red-400">{startError}</p>}
            <button
              type="submit"
              disabled={submitting || !url.trim()}
              className="w-full rounded-md bg-teal px-4 py-2 text-sm font-medium text-ink transition hover:bg-teal/90 disabled:cursor-not-allowed disabled:opacity-40"
            >
              {submitting ? 'Starting…' : 'Start analysis'}
            </button>
          </form>

          {job && (
            <div className="mt-6">
              <h3 className="text-xs font-medium text-muted">Job status</h3>
              <div className="mt-3 space-y-2">
                {job.steps?.map((step) => (
                  <div key={step.name} className="flex items-center gap-2 text-xs">
                    <StepDot status={step.status} />
                    <span className="capitalize text-code">{step.name}</span>
                    {step.status === 'running' && <span className="text-muted">…</span>}
                    {step.status === 'done' && <span className="ml-auto truncate text-muted">{step.detail}</span>}
                  </div>
                ))}
                {job.status === 'acquiring' && (
                  <div className="flex items-center gap-2 text-xs text-muted">
                    <StepDot status="running" />
                    <span className="capitalize">acquiring</span>
                  </div>
                )}
              </div>
              <div className="mt-4 h-1.5 overflow-hidden rounded-full bg-panel-2">
                <div
                  className="h-full bg-amber transition-all duration-300"
                  style={{ width: `${Math.round(job.progress * 100)}%` }}
                />
              </div>
              <p className="mt-1 text-right font-mono text-xs text-muted">
                {Math.round(job.progress * 100)}%
              </p>
              {pollError && <p className="mt-3 text-xs text-red-400">{pollError}</p>}
            </div>
          )}
        </aside>

        <main className="grid-backdrop min-w-0 flex-1">
          {graph ? (
            <GraphView graph={graph} job={job} />
          ) : (
            <EmptyState analyzing={!terminal && !!job && job.status !== 'pending'} />
          )}
        </main>
      </div>
    </div>
  )
}

function StepDot({ status }: { status: string }) {
  const color =
    status === 'done'
      ? 'bg-teal'
      : status === 'failed'
        ? 'bg-red-400'
        : status === 'running'
          ? 'bg-amber animate-pulse'
          : 'bg-muted/50'
  return <span className={`h-2 w-2 rounded-full ${color}`} />
}

function EmptyState({ analyzing }: { analyzing: boolean }) {
  return (
    <div className="flex h-full items-center justify-center">
      <div className="max-w-md px-6 text-center">
        {analyzing ? (
          <>
            <p className="font-mono text-sm text-amber">analysing</p>
            <p className="mt-2 text-sm text-muted">Building the architecture graph…</p>
          </>
        ) : (
          <>
            <div className="mx-auto flex h-14 w-14 items-center justify-center rounded-md border border-edge bg-panel">
              <span className="font-mono text-2xl text-teal">{'{ }'}</span>
            </div>
            <h2 className="mt-4 text-lg font-medium text-code">No graph yet</h2>
            <p className="mt-2 text-sm leading-relaxed text-muted">
              Start an analysis to map the repository. The graph will appear here.
            </p>
          </>
        )}
      </div>
    </div>
  )
}

export default App
