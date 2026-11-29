import { useCallback, useEffect, useState } from 'react'
import { api, ApiError } from './api'
import type { Job, Graph } from './api'
import { GraphView } from './components/GraphView'
import { RepoOverview } from './components/RepoOverview'
import { NodeListView } from './components/NodeListView'
import { AISettings } from './components/AISettings'
import { JobList } from './components/JobList'
import { InfraOverview } from './components/infrawise/InfraOverview'
import { CostExplorer } from './components/infrawise/CostExplorer'
import { Recommendations } from './components/infrawise/Recommendations'
import { OptimizationCenter } from './components/infrawise/OptimizationCenter'
import type { InfraWiseReport, ShipCheckReport, ShipFinding, AnalyzeMode } from './types'
import { ShipCheckOverview } from './components/shipcheck/ShipCheckOverview'
import { ShipCheckFindings } from './components/shipcheck/ShipCheckFindings'
import { UnifiedReport } from './components/UnifiedReport'

const POLL_MS = 1500

type View = 'overview' | 'graph' | 'components' | 'api' | 'data'
type InfraView = 'infra-overview' | 'infra-recommendations' | 'infra-cost' | 'infra-optimizations'
type ShipView = 'ship-overview' | 'ship-security' | 'ship-reliability' | 'ship-testing' | 'ship-deployment' | 'ship-operations'
type Mode = 'repomap' | 'infrawise' | 'shipcheck' | 'unified'

const VIEWS: { id: View; label: string }[] = [
  { id: 'overview', label: 'Overview' },
  { id: 'graph', label: 'Graph' },
  { id: 'components', label: 'Components' },
  { id: 'api', label: 'API' },
  { id: 'data', label: 'Data' },
]

const INFRA_VIEWS: { id: InfraView; label: string }[] = [
  { id: 'infra-overview', label: 'Overview' },
  { id: 'infra-recommendations', label: 'Recommendations' },
  { id: 'infra-cost', label: 'Cost' },
  { id: 'infra-optimizations', label: 'Optimizations' },
]

const SHIP_VIEWS: { id: ShipView; label: string; category?: ShipFinding['category'] }[] = [
  { id: 'ship-overview', label: 'Overview' },
  { id: 'ship-security', label: 'Security', category: 'security' },
  { id: 'ship-reliability', label: 'Reliability', category: 'reliability' },
  { id: 'ship-testing', label: 'Testing & CI', category: 'testing' },
  { id: 'ship-deployment', label: 'Deployment', category: 'deployment' },
  { id: 'ship-operations', label: 'Operations', category: 'operations' },
]

function App() {
  const [url, setUrl] = useState('')
  const [inputMode, setInputMode] = useState<'url' | 'local'>('url')
  const [localPath, setLocalPath] = useState('')
  const [job, setJob] = useState<Job | null>(null)
  const [graph, setGraph] = useState<Graph | null>(null)
  const [infraReport, setInfraReport] = useState<InfraWiseReport | null>(null)
  const [shipReport, setShipReport] = useState<ShipCheckReport | null>(null)
  const [mode, setMode] = useState<Mode>('repomap')
  const [view, setView] = useState<View>('overview')
  const [infraView, setInfraView] = useState<InfraView>('infra-overview')
  const [shipView, setShipView] = useState<ShipView>('ship-overview')
  const [startError, setStartError] = useState<string | null>(null)
  const [pollError, setPollError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [aiEnabled, setAiEnabled] = useState(false)
  const [downloading, setDownloading] = useState(false)
  const [aiSettingsOpen, setAiSettingsOpen] = useState(false)
  const [analyzeMode, setAnalyzeMode] = useState<AnalyzeMode>('full')
  const [aiDescription, setAiDescription] = useState<string | null>(null)
  const [aiLoading, setAiLoading] = useState(false)

  useEffect(() => {
    api.aiStatus().then((s) => setAiEnabled(s.enabled)).catch(() => {})
  }, [])

  const submit = useCallback(async () => {
    const clean = url.trim()
    if (inputMode === 'url') {
      if (!clean) {
        setStartError('Enter a GitHub repository URL to analyse.')
        return
      }
      if (!/^https?:\/\//.test(clean)) {
        setStartError('Please use a full URL, for example https://github.com/owner/repo')
        return
      }
    } else {
      const lp = localPath.trim()
      if (!lp) {
        setStartError('Enter a local directory path to analyse.')
        return
      }
    }
    setSubmitting(true)
    setStartError(null)
    setGraph(null)
    setInfraReport(null)
    setShipReport(null)
    setPollError(null)
    setAiDescription(null)
    setView('overview')
    setInfraView('infra-overview')
    setShipView('ship-overview')
    setMode('repomap')
    try {
      const created =
        inputMode === 'url'
          ? await api.createJob({ type: 'github', url: clean }, analyzeMode)
          : await api.createJob({ type: 'local', url: '', localPath: localPath.trim() }, analyzeMode)
      setJob(created)
      localStorage.setItem('devlens.activeJob', JSON.stringify(created))
    } catch (e) {
      setStartError(e instanceof ApiError ? e.message : 'Failed to start analysis.')
    } finally {
      setSubmitting(false)
    }
  }, [url, localPath, inputMode, analyzeMode])

  useEffect(() => {
    if (!job) return
    const isTerminal = job.status === 'completed' || job.status === 'failed' || job.status === 'cancelled'
    if (isTerminal) return

    const timer = window.setInterval(async () => {
      try {
        const updated = await api.getJob(job.jobId)
        setJob(updated)
        setPollError(null)
        if (updated.status === 'completed') {
          if (updated.result?.graphId) {
            const g = await api.getGraph(updated.result.graphId)
            setGraph(g)
          }
          if (updated.result?.infraReportId) {
            const ir = await api.getInfraReport(updated.result.infraReportId)
            setInfraReport(ir)
          }
          if (updated.result?.shipCheckReportId) {
            const sc = await api.getShipCheckReport(updated.result.shipCheckReportId)
            setShipReport(sc)
          }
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

  const downloadReport = useCallback(async () => {
    if (!graph || !job?.result?.reportId || downloading) return
    setDownloading(true)
    try {
      const res = await api.downloadReport(job.result.reportId)
      if (!res.ok) throw new Error('download failed')
      const blob = await res.blob()
      const a = document.createElement('a')
      const objectUrl = URL.createObjectURL(blob)
      a.href = objectUrl
      const isMarkdown = (res.headers.get('content-type') ?? '').includes('markdown')
      a.download = `devlens-report.${isMarkdown ? 'md' : 'json'}`
      document.body.appendChild(a)
      a.click()
      a.remove()
      URL.revokeObjectURL(objectUrl)
    } catch (e) {
      setPollError(e instanceof ApiError ? e.message : 'Failed to download report.')
    } finally {
      setDownloading(false)
    }
  }, [graph, job, downloading])

  const requestAI = useCallback(async () => {
    if (!graph || aiLoading) return
    setAiLoading(true)
    // Build a minimal IR from the graph for the AI describe endpoint.
    const ir = {
      schemaVersion: '1.1.0',
      irId: job?.result?.sourceId ?? 'ir-view',
      source: { type: job?.source.type ?? 'github', location: job?.source.url ?? '' },
      repository: {
        name: graph.nodes.find((n) => n.type === 'repository')?.label ?? 'Repository',
        url: job?.source.url ?? '',
      },
      components: graph.nodes
        .filter((n) => n.type !== 'repository')
        .map((n) => ({ id: n.id, name: n.label, type: n.type, confidence: 'high' })),
      dependencies: graph.edges.map((e) => ({
        id: e.id,
        kind: e.kind,
        from: e.source,
        to: e.target,
        confidence: 'high',
      })),
    }
    try {
      const res = await api.aiDescribe(ir)
      setAiDescription(res.description)
    } catch (e) {
      setPollError(e instanceof ApiError ? e.message : 'AI summary failed.')
    } finally {
      setAiLoading(false)
    }
  }, [graph, job, aiLoading])

  const loadJob = useCallback(async (target: Job) => {
    setJob(target)
    setStartError(null)
    setPollError(null)
    // Always re-fetch the live job so the restored view reflects current state
    // (the cached snapshot may be stale mid-pipeline or lack report IDs).
    let live = target
    try {
      live = await api.getJob(target.jobId)
      setJob(live)
    } catch {
      // fall back to the cached snapshot if the backend is unreachable
    }
    if (live.status === 'completed') {
      if (live.result?.graphId) {
        try {
          const g = await api.getGraph(live.result.graphId)
          setGraph(g)
        } catch {}
      }
      if (live.result?.infraReportId) {
        try {
          const ir = await api.getInfraReport(live.result.infraReportId)
          setInfraReport(ir)
        } catch {}
      }
      if (live.result?.shipCheckReportId) {
        try {
          const sc = await api.getShipCheckReport(live.result.shipCheckReportId)
          setShipReport(sc)
        } catch {}
      }
    }
  }, [])

  // Restore the last active job on reload.
  useEffect(() => {
    const saved = localStorage.getItem('devlens.activeJob')
    if (!saved) return
    try {
      const parsed = JSON.parse(saved) as Job
      loadJob(parsed)
    } catch {
      localStorage.removeItem('devlens.activeJob')
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const terminal = job?.status === 'completed' || job?.status === 'failed' || job?.status === 'cancelled'

  return (
    <div className="flex h-full flex-col">
      <header className="flex items-center justify-between border-b border-edge px-6 py-3">
        <div className="flex items-baseline gap-3">
          <span className="font-mono text-lg font-semibold tracking-tight text-teal">DevLens</span>
          <div className="flex rounded-md border border-edge p-0.5">
            <button
              onClick={() => setMode('repomap')}
              className={`rounded px-3 py-0.5 font-mono text-xs transition ${
                mode === 'repomap' ? 'bg-teal text-ink' : 'text-muted hover:text-code'
              }`}
            >
              RepoMap
            </button>
            <button
              onClick={() => setMode('infrawise')}
              disabled={!infraReport}
              className={`rounded px-3 py-0.5 font-mono text-xs transition disabled:cursor-not-allowed disabled:opacity-40 ${
                mode === 'infrawise' ? 'bg-teal text-ink' : 'text-muted hover:text-code'
              }`}
              title={infraReport ? 'Open InfraWise' : 'Run an analysis to generate infra reports'}
            >
              InfraWise
            </button>
            <button
              onClick={() => setMode('shipcheck')}
              disabled={!shipReport}
              className={`rounded px-3 py-0.5 font-mono text-xs transition disabled:cursor-not-allowed disabled:opacity-40 ${
                mode === 'shipcheck' ? 'bg-amber text-ink' : 'text-muted hover:text-code'
              }`}
              title={shipReport ? 'Open ShipCheck' : 'Run an analysis to generate readiness reports'}
            >
              ShipCheck
            </button>
            <button
              onClick={() => setMode('unified')}
              disabled={!graph && !infraReport && !shipReport}
              className={`rounded px-3 py-0.5 font-mono text-xs transition disabled:cursor-not-allowed disabled:opacity-40 ${
                mode === 'unified' ? 'bg-teal text-ink' : 'text-muted hover:text-code'
              }`}
              title="Open the unified engineering report"
            >
              Unified
            </button>
          </div>
        </div>
        <div className="flex items-center gap-3">
          <button
            onClick={() => setAiSettingsOpen(true)}
            className="font-mono text-xs text-muted transition hover:text-teal"
            title="AI settings"
            aria-label="Configure AI settings"
          >
            AI {aiEnabled ? 'enabled' : 'disabled'}
          </button>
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
            <div className="flex rounded-md border border-edge p-0.5">
              <button
                type="button"
                onClick={() => setInputMode('url')}
                className={`flex-1 rounded px-3 py-1 font-mono text-xs transition ${
                  inputMode === 'url' ? 'bg-teal text-ink' : 'text-muted hover:text-code'
                }`}
              >
                GitHub URL
              </button>
              <button
                type="button"
                onClick={() => setInputMode('local')}
                className={`flex-1 rounded px-3 py-1 font-mono text-xs transition ${
                  inputMode === 'local' ? 'bg-teal text-ink' : 'text-muted hover:text-code'
                }`}
              >
                Local path
              </button>
            </div>
            {inputMode === 'url' ? (
              <>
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
              </>
            ) : (
              <>
                <label className="block text-xs text-muted" htmlFor="local-path">
                  Local directory path
                </label>
                <input
                  id="local-path"
                  value={localPath}
                  onChange={(e) => setLocalPath(e.target.value)}
                  placeholder="/path/to/repo"
                  className="w-full rounded-md border border-edge bg-ink-2 px-3 py-2 font-mono text-sm text-code placeholder:text-muted focus:border-teal focus:outline-none"
                  spellCheck={false}
                />
                <p className="text-[10px] leading-relaxed text-muted">
                  Requires the repository service to allow local paths (REPOSITORY_ALLOW_LOCAL=true).
                </p>
              </>
            )}
            {startError && <p className="text-xs text-red-400">{startError}</p>}
            <div>
              <span className="block text-xs text-muted">Analyze</span>
              <div className="mt-1 flex flex-wrap gap-1">
                {([
                  ['full', 'Full'],
                  ['repomap', 'RepoMap'],
                  ['infrawise', 'InfraWise'],
                  ['shipcheck', 'ShipCheck'],
                ] as [AnalyzeMode, string][]).map(([id, label]) => (
                  <button
                    key={id}
                    type="button"
                    onClick={() => setAnalyzeMode(id)}
                    className={`rounded px-2 py-0.5 font-mono text-[10px] transition ${
                      analyzeMode === id
                        ? 'bg-teal text-ink'
                        : 'text-muted hover:text-code border border-edge'
                    }`}
                  >
                    {label}
                  </button>
                ))}
              </div>
              <p className="mt-1 text-[10px] text-muted">
                {analyzeMode === 'full'
                  ? 'RepoMap + InfraWise + ShipCheck'
                  : analyzeMode === 'repomap'
                    ? 'Architecture mapping only'
                    : analyzeMode === 'infrawise'
                      ? 'Infrastructure + cost analysis only'
                      : 'Production-readiness checks only'}
              </p>
            </div>
            <button
              type="submit"
              disabled={
                submitting ||
                (inputMode === 'url' ? !url.trim() : !localPath.trim())
              }
              className="w-full rounded-md bg-teal px-4 py-2 text-sm font-medium text-ink transition hover:bg-teal/90 disabled:cursor-not-allowed disabled:opacity-40"
            >
              {submitting ? 'Starting…' : 'Start analysis'}
            </button>
          </form>

          {job && (
            <div className="mt-6">
              <h3 className="text-xs font-medium text-muted">Job status</h3>
              {job.modules && job.modules.length > 0 && (
                <div className="mt-2 grid grid-cols-3 gap-1">
                  {job.modules.map((mod) => (
                    <div
                      key={mod.module}
                      className={`rounded border px-1.5 py-1 text-center font-mono text-[10px] ${
                        mod.status === 'completed'
                          ? 'border-teal/40 text-teal'
                          : mod.status === 'failed'
                            ? 'border-red-400/40 text-red-400'
                            : 'border-edge text-muted'
                      }`}
                      title={mod.error ?? ''}
                    >
                      {mod.module}
                      <span className="block opacity-70">{mod.status}</span>
                    </div>
                  ))}
                </div>
              )}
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

          <JobList
            activeJobId={job?.jobId}
            onSelect={(j) => {
              localStorage.setItem('devlens.activeJob', JSON.stringify(j))
              loadJob(j)
            }}
          />
        </aside>

        <main className="min-w-0 flex-1">
          {mode === 'unified' ? (
            <UnifiedReport
              graph={graph}
              job={job}
              infraReport={infraReport}
              shipReport={shipReport}
              aiEnabled={aiEnabled}
              aiDescription={aiDescription}
              aiLoading={aiLoading}
              onRequestAI={requestAI}
            />
          ) : mode === 'shipcheck' && shipReport ? (
            <div className="flex h-full flex-col">
              <div className="flex items-center gap-1 border-b border-edge px-4 pt-2">
                {SHIP_VIEWS.map((v) => (
                  <button
                    key={v.id}
                    onClick={() => setShipView(v.id)}
                    className={`rounded-t-md px-4 py-2 font-mono text-xs transition ${
                      shipView === v.id
                        ? 'border border-b-0 border-edge bg-panel text-amber'
                        : 'text-muted hover:text-code'
                    }`}
                  >
                    {v.label}
                  </button>
                ))}
              </div>
              <div className="min-h-0 flex-1">
                {shipView === 'ship-overview' && <ShipCheckOverview report={shipReport} />}
                {shipView !== 'ship-overview' && (
                  <ShipCheckFindings
                    report={shipReport}
                    category={SHIP_VIEWS.find((v) => v.id === shipView)?.category}
                    title={SHIP_VIEWS.find((v) => v.id === shipView)?.label ?? ''}
                  />
                )}
              </div>
            </div>
          ) : mode === 'infrawise' && infraReport ? (
            <div className="flex h-full flex-col">
              <div className="flex items-center gap-1 border-b border-edge px-4 pt-2">
                {INFRA_VIEWS.map((v) => (
                  <button
                    key={v.id}
                    onClick={() => setInfraView(v.id)}
                    className={`rounded-t-md px-4 py-2 font-mono text-xs transition ${
                      infraView === v.id
                        ? 'border border-b-0 border-edge bg-panel text-teal'
                        : 'text-muted hover:text-code'
                    }`}
                  >
                    {v.label}
                  </button>
                ))}
              </div>
              <div className="min-h-0 flex-1">
                {infraView === 'infra-overview' && <InfraOverview report={infraReport} />}
                {infraView === 'infra-recommendations' && <Recommendations report={infraReport} />}
                {infraView === 'infra-cost' && <CostExplorer report={infraReport} />}
                {infraView === 'infra-optimizations' && <OptimizationCenter report={infraReport} />}
              </div>
            </div>
          ) : graph && job ? (
            <div className="flex h-full flex-col">
              <div className="flex items-center gap-1 border-b border-edge px-4 pt-2">
                {VIEWS.map((v) => (
                  <button
                    key={v.id}
                    onClick={() => setView(v.id)}
                    className={`rounded-t-md px-4 py-2 font-mono text-xs transition ${
                      view === v.id
                        ? 'border border-b-0 border-edge bg-panel text-teal'
                        : 'text-muted hover:text-code'
                    }`}
                  >
                    {v.label}
                  </button>
                ))}
                <div className="ml-auto pb-2">
                  <button
                    onClick={downloadReport}
                    disabled={downloading}
                    className="rounded-md border border-edge bg-ink-2 px-3 py-1.5 font-mono text-xs text-code transition hover:border-teal hover:text-teal disabled:cursor-not-allowed disabled:opacity-40"
                  >
                    {downloading ? 'downloading…' : 'download report ↓'}
                  </button>
                </div>
              </div>
              <div className="min-h-0 flex-1">
                {view === 'overview' && <RepoOverview graph={graph} job={job} />}
                {view === 'graph' && <GraphView graph={graph} job={job} onDownloadReport={downloadReport} />}
                {view === 'components' && <NodeListView graph={graph} kind="component" />}
                {view === 'api' && <NodeListView graph={graph} kind="api" />}
                {view === 'data' && <NodeListView graph={graph} kind="data" />}
              </div>
            </div>
          ) : (
            <div className="grid-backdrop h-full">
              <EmptyState analyzing={!terminal && !!job && job.status !== 'pending'} />
            </div>
          )}
        </main>
      </div>

      <AISettings
        open={aiSettingsOpen}
        onClose={() => setAiSettingsOpen(false)}
        onSaved={(enabled) => setAiEnabled(enabled)}
      />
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
