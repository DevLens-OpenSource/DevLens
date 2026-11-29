import { useMemo } from 'react'
import type { Graph, Job } from '../api'

interface Props {
  graph: Graph
  job: Job
}

const TYPE_META: Record<string, { label: string; color: string }> = {
  module: { label: 'Modules', color: 'bg-lilac' },
  package: { label: 'Packages / Classes', color: 'bg-amber' },
  endpoint: { label: 'API endpoints', color: 'bg-teal' },
  service: { label: 'Services', color: 'bg-teal' },
  database: { label: 'Databases', color: 'bg-amber' },
  'deployment-unit': { label: 'Deployments', color: 'bg-lilac' },
}

export function RepoOverview({ graph, job }: Props) {
  const repoNode = graph.nodes.find((n) => n.type === 'repository')
  const url = repoNode?.meta?.url ?? job.source.url

  const counts = useMemo(() => {
    const m = new Map<string, number>()
    for (const n of graph.nodes) {
      m.set(n.type, (m.get(n.type) ?? 0) + 1)
    }
    return Array.from(m.entries())
      .filter(([t]) => TYPE_META[t])
      .sort((a, b) => b[1] - a[1])
  }, [graph])

  const languages = useMemo(() => {
    const m = new Map<string, number>()
    for (const n of graph.nodes) {
      const lang = n.meta?.language
      if (lang) m.set(lang, (m.get(lang) ?? 0) + 1)
    }
    const total = Array.from(m.values()).reduce((a, b) => a + b, 0)
    return Array.from(m.entries())
      .map(([name, n]) => ({ name, n, pct: total ? (n / total) * 100 : 0 }))
      .sort((a, b) => b.n - a.n)
  }, [graph])

  const totalEdges = graph.edges.length
  const totalNodes = graph.nodes.length

  return (
    <div className="h-full overflow-y-auto p-6">
      <div className="max-w-3xl">
        {/* Repository card */}
        <div className="rounded-lg border border-edge bg-panel p-5">
          <div className="flex items-center gap-3">
            <div className="flex h-10 w-10 items-center justify-center rounded-md border border-edge bg-ink-2">
              <span className="font-mono text-lg text-teal">{'{ }'}</span>
            </div>
            <div className="min-w-0">
              <h2 className="truncate font-mono text-lg text-code">{repoNode?.label ?? 'Repository'}</h2>
              <p className="truncate font-mono text-xs text-muted">{url}</p>
            </div>
          </div>
          <div className="mt-5 grid grid-cols-2 gap-4 sm:grid-cols-4">
            <Stat label="Nodes" value={totalNodes} />
            <Stat label="Relationships" value={totalEdges} />
            <Stat label="Components" value={counts.reduce((a, [, n]) => a + n, 0)} />
            <Stat label="Languages" value={languages.length} />
          </div>
        </div>

        {/* Language distribution */}
        <div className="mt-5 rounded-lg border border-edge bg-panel p-5">
          <h3 className="text-sm font-medium text-code">Languages</h3>
          {languages.length === 0 ? (
            <p className="mt-3 text-sm text-muted">No language metadata available.</p>
          ) : (
            <div className="mt-4 space-y-3">
              {languages.map((l) => (
                <div key={l.name}>
                  <div className="flex justify-between font-mono text-xs">
                    <span className="text-code">{l.name}</span>
                    <span className="text-muted">{l.n} files · {l.pct.toFixed(0)}%</span>
                  </div>
                  <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-panel-2">
                    <div
                      className="h-full bg-gradient-to-r from-teal to-lilac"
                      style={{ width: `${Math.max(l.pct, 2)}%` }}
                    />
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Type breakdown */}
        <div className="mt-5 rounded-lg border border-edge bg-panel p-5">
          <h3 className="text-sm font-medium text-code">What was found</h3>
          {counts.length === 0 ? (
            <p className="mt-3 text-sm text-muted">No structural metadata was extracted.</p>
          ) : (
            <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3">
              {counts.map(([type, n]) => (
                <div key={type} className="rounded-md border border-edge bg-ink-2 p-3">
                  <div className={`h-2 w-2 rounded-full ${TYPE_META[type]?.color}`} />
                  <p className="mt-2 font-mono text-xl text-code">{n}</p>
                  <p className="mt-0.5 text-[10px] uppercase tracking-wide text-muted">
                    {TYPE_META[type]?.label ?? type}
                  </p>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

function Stat({ label, value }: { label: string; value: number | string }) {
  return (
    <div>
      <p className="font-mono text-2xl text-code">{value}</p>
      <p className="mt-0.5 text-[10px] uppercase tracking-wide text-muted">{label}</p>
    </div>
  )
}
