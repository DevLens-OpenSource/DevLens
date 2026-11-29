import { useMemo } from 'react'
import type { Graph, Job } from '../api'
import type { InfraWiseReport, ShipCheckReport, ShipCategory } from '../types'

interface Props {
  graph: Graph | null
  job: Job | null
  infraReport: InfraWiseReport | null
  shipReport: ShipCheckReport | null
  aiEnabled: boolean
  aiDescription: string | null
  aiLoading: boolean
  onRequestAI: () => void
}

const CATEGORIES: { id: ShipCategory; label: string }[] = [
  { id: 'security', label: 'Security' },
  { id: 'reliability', label: 'Reliability' },
  { id: 'testing', label: 'Testing & CI' },
  { id: 'deployment', label: 'Deployment' },
  { id: 'operations', label: 'Operations' },
]

const STATUS_STYLE: Record<string, string> = {
  PASS: 'bg-teal/15 text-teal border-teal/30',
  FAIL: 'bg-red-400/15 text-red-400 border-red-400/30',
  UNKNOWN: 'bg-amber/15 text-amber border-amber/30',
  NOT_APPLICABLE: 'bg-muted/15 text-muted border-edge',
}

export function UnifiedReport({
  graph,
  job,
  infraReport,
  shipReport,
  aiEnabled,
  aiDescription,
  aiLoading,
  onRequestAI,
}: Props) {
  // A. Application overview (RepoMap)
  const repoNode = graph?.nodes.find((n) => n.type === 'repository')
  const repoURL = repoNode?.meta?.url ?? job?.source.url ?? ''
  const languages = useMemo(() => {
    if (!graph) return []
    const m = new Map<string, number>()
    for (const n of graph.nodes) {
      const lang = n.meta?.language
      if (lang) m.set(lang, (m.get(lang) ?? 0) + 1)
    }
    return Array.from(m.entries()).sort((a, b) => b[1] - a[1])
  }, [graph])

  // C/D. Infra + cost (InfraWise)
  const infraResources = infraReport?.resources ?? []
  const infraKinds = useMemo(() => {
    const m = new Map<string, number>()
    for (const r of infraResources) m.set(r.kind, (m.get(r.kind) ?? 0) + 1)
    return Array.from(m.entries()).sort((a, b) => b[1] - a[1])
  }, [infraResources])
  const infraCost = infraReport?.costEstimates?.[0]
  const infraOpts = infraReport?.optimizations ?? []

  // E-J. ShipCheck
  const shipAssessment = shipReport?.assessment
  const shipPct = shipAssessment ? Math.round(shipAssessment.overall * 100) : null

  const moduleStatus = (name: string) => {
    const mod = job?.modules?.find((m) => m.module === name)
    return mod?.status ?? 'skipped'
  }

  const statusBadge = (status: string, label: string) => (
    <span className={`rounded border px-2 py-0.5 font-mono text-[10px] ${STATUS_STYLE[status] ?? 'border-edge text-muted'}`}>
      {label}
    </span>
  )

  return (
    <div className="h-full overflow-y-auto bg-gradient-to-b from-ink to-ink-2 p-6">
      <div className="max-w-5xl">
        <div className="rounded-xl border border-teal/30 bg-gradient-to-br from-ink-2 to-panel p-6">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div>
              <h2 className="font-mono text-lg font-semibold tracking-tight text-teal">Unified Engineering Report</h2>
              <p className="font-mono text-xs text-muted">
                {repoNode?.label ?? 'Repository'} · {repoURL || 'no source'} ·{' '}
                {job?.mode ?? 'full'} analysis
              </p>
            </div>
            <div className="flex gap-2">
              {statusBadge(moduleStatus('repomap'), 'RepoMap')}
              {statusBadge(moduleStatus('infrawise'), 'InfraWise')}
              {statusBadge(moduleStatus('shipcheck'), 'ShipCheck')}
            </div>
          </div>

          <div className="mt-6 grid grid-cols-2 gap-3 sm:grid-cols-4">
            <Stat label="Components" value={graph?.nodes.length ?? 0} />
            <Stat label="Infra resources" value={infraResources.length} />
            <Stat label="Readiness" value={shipPct !== null ? `${shipPct}%` : '—'} />
            <Stat label="Critical blockers" value={shipAssessment?.criticalBlockers ?? 0} />
          </div>
        </div>

        {/* AI Assistant section (clearly optional and labelled) */}
        <div className="mt-5 rounded-xl border border-lilac/30 bg-gradient-to-br from-ink-2 to-panel p-5">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h3 className="font-mono text-sm text-lilac">AI Assistant</h3>
              <p className="mt-0.5 text-[10px] text-muted">
                Optional. Deterministic findings are authoritative; AI text is generated and presented separately.
              </p>
            </div>
            {aiEnabled && !aiDescription && !aiLoading && (
              <button
                onClick={onRequestAI}
                className="rounded-md bg-lilac/20 px-3 py-1.5 font-mono text-xs text-lilac transition hover:bg-lilac/30"
              >
                Generate executive summary
              </button>
            )}
          </div>

          {aiLoading && <p className="mt-3 text-xs text-muted">Generating…</p>}
          {aiDescription && (
            <div className="mt-3 rounded-md border border-lilac/20 bg-ink/40 p-3 text-sm leading-relaxed text-code">
              {aiDescription}
              <p className="mt-2 font-mono text-[10px] uppercase tracking-wide text-lilac">Generated by AI — not a verified finding</p>
            </div>
          )}
          {!aiEnabled && !aiDescription && (
            <p className="mt-3 text-xs text-muted">
              AI is disabled. Enable it in Settings → AI Providers to generate a labelled narrative summary.
            </p>
          )}
          {aiEnabled && (
            <p className="mt-3 text-xs text-muted">
              AI analysis sends repository metadata (component names, dependency graph, resource inventory) to your
              configured provider. This is not source code, and is sent only when you request an AI summary.
            </p>
          )}
        </div>

        {/* A. Application overview */}
        <Section title="A. Application Overview" accent="text-teal">
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
            <Stat label="Languages" value={languages.length} />
            <Stat label="Relationships" value={graph?.edges.length ?? 0} />
            <Stat label="API endpoints" value={graph?.nodes.filter((n) => n.type === 'endpoint').length ?? 0} />
            <Stat label="Databases" value={graph?.nodes.filter((n) => n.type === 'database').length ?? 0} />
          </div>
          {languages.length === 0 ? (
            <p className="mt-4 text-sm text-muted">No language metadata available.</p>
          ) : (
            <div className="mt-4 flex flex-wrap gap-2">
              {languages.map(([name, n]) => (
                <span key={name} className="rounded border border-edge bg-ink-2 px-2 py-1 font-mono text-xs text-code">
                  {name} · {n}
                </span>
              ))}
            </div>
          )}
        </Section>

        {/* B. Architecture analysis */}
        <Section title="B. Architecture Analysis" accent="text-teal">
          <p className="text-sm leading-relaxed text-muted">
            {graph
              ? `${graph.nodes.length} components and ${graph.edges.length} relationships mapped by RepoMap. Open the Graph / Components / API / Data views for interactive exploration.`
              : 'No RepoMap graph available for this analysis mode.'}
          </p>
        </Section>

        {/* C/D. Infra + cost */}
        <Section title="C. Infrastructure & D. Cloud Cost" accent="text-lilac">
          {infraReport ? (
            <>
              <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
                <Stat label="Resources" value={infraResources.length} />
                <Stat label="Kinds" value={infraKinds.length} />
                <Stat label="Optimizations" value={infraOpts.length} />
                <Stat label="Est. monthly" value={infraCost ? `${infraCost.currency} ${infraCost.monthlyTotal.toFixed(0)}` : '—'} />
              </div>
              {infraKinds.length > 0 && (
                <div className="mt-4 flex flex-wrap gap-2">
                  {infraKinds.map(([kind, n]) => (
                    <span key={kind} className="rounded border border-lilac/30 bg-lilac/10 px-2 py-1 font-mono text-xs text-lilac">
                      {kind} · {n}
                    </span>
                  ))}
                </div>
              )}
              {infraReport.warnings && infraReport.warnings.length > 0 && (
                <ul className="mt-4 space-y-1">
                  {infraReport.warnings.map((w, i) => (
                    <li key={i} className="text-xs text-amber">
                      ⚠ {w}
                    </li>
                  ))}
                </ul>
              )}
            </>
          ) : (
            <p className="text-sm text-muted">No infrastructure analysis available for this mode.</p>
          )}
        </Section>

        {/* E-J. ShipCheck sections */}
        {shipReport && shipAssessment ? (
          <>
            <Section title="E. Security · F. Reliability · G-H. Testing/Deployment · I. Operations" accent="text-amber">
              <div className="overflow-hidden rounded-lg border border-edge">
                <table className="w-full text-left text-sm">
                  <thead className="bg-ink-2 font-mono text-xs text-muted">
                    <tr>
                      <th className="px-3 py-2">Category</th>
                      <th className="px-3 py-2">PASS</th>
                      <th className="px-3 py-2">FAIL</th>
                      <th className="px-3 py-2">UNKNOWN</th>
                      <th className="px-3 py-2">Score</th>
                    </tr>
                  </thead>
                  <tbody>
                    {CATEGORIES.map((c) => {
                      const r = shipAssessment.categories.find((cc) => cc.category === c.id)
                      if (!r) return null
                      return (
                        <tr key={c.id} className="border-t border-edge">
                          <td className="px-3 py-2 text-code">{c.label}</td>
                          <td className="px-3 py-2 font-mono text-xs text-teal">{r.pass}</td>
                          <td className="px-3 py-2 font-mono text-xs text-red-400">{r.fail}</td>
                          <td className="px-3 py-2 font-mono text-xs text-amber">{r.unknown}</td>
                          <td className="px-3 py-2 font-mono text-xs text-code">{Math.round(r.score * 100)}%</td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
              <p className="mt-3 text-xs text-muted">
                Overall readiness: {shipPct}% · {shipAssessment.criticalBlockers} critical blockers ·{' '}
                {shipAssessment.highFindings} high findings. UNKNOWN checks never count as a pass.
              </p>
            </Section>
          </>
        ) : (
          <Section title="E-I. Production Readiness" accent="text-amber">
            <p className="text-sm text-muted">No ShipCheck assessment available for this mode.</p>
          </Section>
        )}

        {/* J. Overall engineering assessment */}
        <Section title="J. Overall Engineering Assessment" accent="text-code">
          <div className="space-y-2 text-sm leading-relaxed text-muted">
            <p>
              <strong className="text-code">Strengths</strong> — {graph ? `${graph.nodes.length} components mapped` : 'RepoMap not run'};{' '}
              {infraReport ? `${infraResources.length} infra resources inventoried` : 'infra not run'};{' '}
              {shipReport ? `${shipAssessment?.criticalBlockers ?? 0} critical blockers identified` : 'readiness not run'}.
            </p>
            <p>
              <strong className="text-code">Unknowns</strong> — missing evidence is reported as UNKNOWN / skipped, never as a pass.
            </p>
            <p>
              <strong className="text-code">No fabricated score</strong> — this report consolidates verified findings from each module;
              it does not invent an aggregate grade beyond the documented weighted readiness metric.
            </p>
          </div>
        </Section>
      </div>
    </div>
  )
}

function Section({ title, accent, children }: { title: string; accent: string; children: React.ReactNode }) {
  return (
    <div className="mt-5 rounded-lg border border-edge bg-panel p-5">
      <h3 className={`text-sm font-medium ${accent}`}>{title}</h3>
      <div className="mt-4">{children}</div>
    </div>
  )
}

function Stat({ label, value }: { label: string; value: string | number }) {
  return (
    <div className="rounded-md border border-edge bg-ink-2 p-3">
      <p className="font-mono text-2xl text-code">{value}</p>
      <p className="mt-1 text-[10px] uppercase tracking-wide text-muted">{label}</p>
    </div>
  )
}
