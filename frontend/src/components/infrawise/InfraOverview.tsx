import { useMemo, useState } from 'react'
import type { InfraWiseReport, InfraResource } from '../../types'

interface Props {
  report: InfraWiseReport
}

const KIND_ACCENT: Record<string, string> = {
  dockerfile: 'bg-teal/15 text-teal border-teal/30',
  compose: 'bg-lilac/15 text-lilac border-lilac/30',
  k8s: 'bg-amber/15 text-amber border-amber/30',
  helm: 'bg-teal/15 text-teal border-teal/30',
  terraform: 'bg-muted/15 text-code border-edge',
}

export function InfraOverview({ report }: Props) {
  const { resources } = report
  const [selected, setSelected] = useState<InfraResource | null>(null)

  const stats = useMemo(() => {
    const kinds = new Map<string, number>()
    const providers = new Map<string, number>()
    for (const r of resources) {
      kinds.set(r.kind, (kinds.get(r.kind) ?? 0) + 1)
      const p = r.provider || 'self-hosted'
      providers.set(p, (providers.get(p) ?? 0) + 1)
    }
    return {
      total: resources.length,
      kinds: Array.from(kinds.entries()).sort((a, b) => b[1] - a[1]),
      providers: Array.from(providers.entries()).sort((a, b) => b[1] - a[1]),
      warnings: report.warnings ?? [],
    }
  }, [resources, report])

  const maxKind = Math.max(1, ...stats.kinds.map(([, n]) => n))
  const maxProv = Math.max(1, ...stats.providers.map(([, n]) => n))

  return (
    <div className="h-full overflow-y-auto bg-gradient-to-b from-ink to-ink-2 p-6">
      <div className="max-w-5xl">
        {/* Distinct InfraWise masthead */}
        <div className="rounded-xl border border-lilac/30 bg-gradient-to-br from-ink-2 to-panel p-6">
          <div className="flex flex-wrap items-center gap-4">
            <div className="flex h-12 w-12 items-center justify-center rounded-lg border border-lilac/40 bg-lilac/10">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#a78bfa" strokeWidth="1.8">
                <rect x="3" y="3" width="8" height="8" rx="1.5" />
                <rect x="13" y="3" width="8" height="8" rx="1.5" />
                <rect x="3" y="13" width="8" height="8" rx="1.5" />
                <rect x="13" y="13" width="8" height="8" rx="1.5" />
              </svg>
            </div>
            <div>
              <h2 className="font-mono text-lg font-semibold tracking-tight text-lilac">InfraWise</h2>
              <p className="font-mono text-xs text-muted">
                Infrastructure intelligence · {stats.total} resources · report {report.reportId.slice(0, 18)}
              </p>
            </div>
          </div>

          <div className="mt-6 grid grid-cols-2 gap-3 sm:grid-cols-4">
            <Stat label="Resources" value={stats.total} />
            <Stat label="Kinds" value={stats.kinds.length} />
            <Stat label="Providers" value={stats.providers.length} />
            <Stat label="Optimizations" value={report.optimizations?.length ?? 0} />
          </div>
        </div>

        {stats.warnings.length > 0 && (
          <div className="mt-4 rounded-lg border border-amber/30 bg-amber/5 p-4">
            <h3 className="font-mono text-xs font-medium text-amber">Warnings</h3>
            <ul className="mt-2 space-y-1 text-xs text-muted">
              {stats.warnings.map((w, i) => (
                <li key={i} className="flex gap-2">
                  <span className="text-amber">⚠</span>
                  <span>{w}</span>
                </li>
              ))}
            </ul>
          </div>
        )}

        <div className="mt-5 grid grid-cols-1 gap-4 lg:grid-cols-2">
          {/* Kind distribution */}
          <div className="rounded-xl border border-edge bg-panel p-5">
            <h3 className="text-sm font-medium text-code">Resource kinds</h3>
            {stats.kinds.length === 0 ? (
              <p className="mt-3 text-xs text-muted">None detected.</p>
            ) : (
              <div className="mt-4 space-y-3">
                {stats.kinds.map(([k, n]) => (
                  <div key={k}>
                    <div className="flex justify-between font-mono text-xs">
                      <span className="text-code">{k}</span>
                      <span className="text-muted">{n}</span>
                    </div>
                    <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-panel-2">
                      <div
                        className="h-full rounded-full bg-gradient-to-r from-lilac to-teal"
                        style={{ width: `${(n / maxKind) * 100}%` }}
                      />
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>

          {/* Provider distribution */}
          <div className="rounded-xl border border-edge bg-panel p-5">
            <h3 className="text-sm font-medium text-code">Providers</h3>
            {stats.providers.length === 0 ? (
              <p className="mt-3 text-xs text-muted">None detected.</p>
            ) : (
              <div className="mt-4 space-y-3">
                {stats.providers.map(([k, n]) => (
                  <div key={k}>
                    <div className="flex justify-between font-mono text-xs">
                      <span className="text-code">{k}</span>
                      <span className="text-muted">{n}</span>
                    </div>
                    <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-panel-2">
                      <div
                        className="h-full rounded-full bg-gradient-to-r from-amber to-lilac"
                        style={{ width: `${(n / maxProv) * 100}%` }}
                      />
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>

        {/* Resource inventory */}
        <div className="mt-5 rounded-xl border border-edge bg-panel p-5">
          <div className="flex items-center justify-between">
            <h3 className="text-sm font-medium text-code">Resource inventory</h3>
            <span className="font-mono text-xs text-muted">{stats.total} total</span>
          </div>
          <div className="mt-4 grid grid-cols-1 gap-3 md:grid-cols-2">
            {resources.slice(0, 24).map((r) => (
              <ResourceCard key={r.id} res={r} onSelect={() => setSelected(r)} selected={selected?.id === r.id} />
            ))}
          </div>
          {resources.length > 24 && (
            <p className="mt-4 font-mono text-xs text-muted">+{resources.length - 24} more resources…</p>
          )}
        </div>
      </div>

      {selected && <ResourceDetailPanel res={selected} onClose={() => setSelected(null)} />}
    </div>
  )
}

function ResourceCard({ res, onSelect, selected }: { res: InfraResource; onSelect: () => void; selected: boolean }) {
  const accent = KIND_ACCENT[res.kind] ?? 'bg-muted/15 text-muted border-edge'
  return (
    <button
      onClick={onSelect}
      className={`rounded-lg border p-3 text-left transition ${
        selected ? 'border-lilac bg-ink-2' : 'border-edge bg-ink-2 hover:border-lilac/50'
      }`}
    >
      <div className="flex items-center justify-between gap-2">
        <span className="truncate font-mono text-xs text-code">{res.name || res.id}</span>
        <span className={`shrink-0 rounded-md border px-2 py-0.5 font-mono text-[10px] ${accent}`}>
          {res.subtype || res.kind}
        </span>
      </div>
      <div className="mt-2 flex flex-wrap items-center gap-2 font-mono text-[10px] text-muted">
        {res.provider && <span className="rounded bg-panel px-1.5 py-0.5">{res.provider}</span>}
        {res.config.image && <span className="truncate">{res.config.image}</span>}
        {res.config.replicas != null && <span>replicas: {res.config.replicas}</span>}
        {res.config.cpu && <span>cpu: {res.config.cpu}</span>}
        {res.config.memory && <span>mem: {res.config.memory}</span>}
      </div>
      {res.config.ports && res.config.ports.length > 0 && (
        <div className="mt-1.5 font-mono text-[10px] text-muted">ports: {res.config.ports.join(', ')}</div>
      )}
    </button>
  )
}

function ResourceDetailPanel({ res, onClose }: { res: InfraResource; onClose: () => void }) {
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4" onClick={onClose}>
      <div
        className="max-h-[85vh] w-full max-w-lg overflow-y-auto rounded-xl border border-lilac/30 bg-panel p-5 shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between">
          <div>
            <h3 className="font-mono text-base text-code">{res.name || res.id}</h3>
            <span className="mt-1 inline-block rounded-md border border-lilac/30 bg-lilac/10 px-2 py-0.5 font-mono text-[10px] text-lilac">
              {res.subtype || res.kind} · {res.provider || 'no provider'} · {res.confidence}
            </span>
          </div>
          <button onClick={onClose} className="font-mono text-xs text-muted hover:text-code">✕</button>
        </div>

        <dl className="mt-4 space-y-2 text-xs">
          <Field label="Kind" value={res.kind} />
          <Field label="Subtype" value={res.subtype} />
          <Field label="Name" value={res.name} />
          <Field label="Provider" value={res.provider} />
          <Field label="Region" value={res.region} />
          <Field label="Namespace" value={res.namespace} />
          <Field label="Image" value={res.config.image} />
          <Field label="Replicas" value={res.config.replicas != null ? String(res.config.replicas) : undefined} />
          <Field label="CPU" value={res.config.cpu} />
          <Field label="Memory" value={res.config.memory} />
          <Field label="Storage" value={res.config.storage} />
          <Field label="Ports" value={res.config.ports?.join(', ')} />
          <Field label="Volumes" value={res.config.volumes?.join(', ')} />
          <Field label="Networks" value={res.config.networks?.join(', ')} />
          <Field label="Env refs" value={res.config.envRefs?.join(', ')} />
          <Field label="Limits" value={res.config.limits ? `${res.config.limits.limitCpu || '?'} cpu / ${res.config.limits.limitMemory || '?'} mem` : undefined} />
        </dl>

        {res.relationships && res.relationships.length > 0 && (
          <div className="mt-4">
            <h4 className="text-[10px] uppercase tracking-wide text-muted">Relationships</h4>
            <ul className="mt-1.5 space-y-1 font-mono text-[10px] text-muted">
              {res.relationships.map((rel, i) => (
                <li key={i}>{rel.kind} → {rel.to}</li>
              ))}
            </ul>
          </div>
        )}

        {res.sourceEvidence && res.sourceEvidence.length > 0 && (
          <div className="mt-4">
            <h4 className="text-[10px] uppercase tracking-wide text-muted">Source evidence</h4>
            <ul className="mt-1.5 space-y-1 font-mono text-[10px] text-muted">
              {res.sourceEvidence.map((e, i) => (
                <li key={i}>{e.file}:{e.lineStart}-{e.lineEnd} ({e.method || e.confidence})</li>
              ))}
            </ul>
          </div>
        )}
      </div>
    </div>
  )
}

function Stat({ label, value }: { label: string; value: number | string }) {
  return (
    <div className="rounded-lg border border-lilac/20 bg-ink-2 p-3">
      <p className="font-mono text-2xl text-code">{value}</p>
      <p className="mt-0.5 text-[10px] uppercase tracking-wide text-muted">{label}</p>
    </div>
  )
}

function Field({ label, value }: { label: string; value?: string }) {
  return (
    <div className="flex justify-between gap-3">
      <dt className="text-muted">{label}</dt>
      <dd className="truncate text-right font-mono text-code">{value || '—'}</dd>
    </div>
  )
}
