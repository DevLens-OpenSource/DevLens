import { useMemo, useState } from 'react'
import type { InfraWiseReport, InfraResource } from '../../types'

interface Props {
  report: InfraWiseReport
}

export function InfraOverview({ report }: Props) {
  const { resources } = report
  const [selected, setSelected] = useState<InfraResource | null>(null)

  const stats = useMemo(() => {
    const kinds = new Map<string, number>()
    const providers = new Map<string, number>()
    for (const r of resources) {
      kinds.set(r.kind, (kinds.get(r.kind) ?? 0) + 1)
      const p = r.provider || 'unknown'
      providers.set(p, (providers.get(p) ?? 0) + 1)
    }
    return {
      total: resources.length,
      kinds: Array.from(kinds.entries()).sort((a, b) => b[1] - a[1]),
      providers: Array.from(providers.entries()).sort((a, b) => b[1] - a[1]),
      warnings: report.warnings ?? [],
    }
  }, [resources, report])

  return (
    <div className="h-full overflow-y-auto p-6">
      <div className="max-w-4xl">
        <div className="rounded-lg border border-edge bg-panel p-5">
          <div className="flex items-center gap-3">
            <div className="flex h-10 w-10 items-center justify-center rounded-md border border-edge bg-ink-2">
              <span className="font-mono text-lg text-teal">{'{ }'}</span>
            </div>
            <div>
              <h2 className="font-mono text-lg text-code">Infrastructure overview</h2>
              <p className="font-mono text-xs text-muted">
                {stats.total} resources detected · report {report.reportId.slice(0, 18)}
              </p>
            </div>
          </div>
          <div className="mt-5 grid grid-cols-2 gap-4 sm:grid-cols-4">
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

        <div className="mt-5 grid grid-cols-1 gap-4 md:grid-cols-2">
          <Panel title="By kind">
            {stats.kinds.length === 0 ? (
              <EmptyLine />
            ) : (
              stats.kinds.map(([k, n]) => (
                <Row key={k} label={k} value={n} />
              ))
            )}
          </Panel>
          <Panel title="By provider">
            {stats.providers.length === 0 ? (
              <EmptyLine />
            ) : (
              stats.providers.map(([k, n]) => (
                <Row key={k} label={k} value={n} />
              ))
            )}
          </Panel>
        </div>

        <div className="mt-5 rounded-lg border border-edge bg-panel p-5">
          <h3 className="text-sm font-medium text-code">Resource inventory</h3>
          <div className="mt-4 grid grid-cols-1 gap-3 md:grid-cols-2">
            {resources.slice(0, 24).map((r) => (
              <ResourceCard key={r.id} res={r} onSelect={() => setSelected(r)} selected={selected?.id === r.id} />
            ))}
          </div>
          {resources.length > 24 && (
            <p className="mt-4 font-mono text-xs text-muted">
              +{resources.length - 24} more resources…
            </p>
          )}
        </div>
      </div>

      {selected && <ResourceDetailPanel res={selected} onClose={() => setSelected(null)} />}
    </div>
  )
}

function ResourceCard({ res, onSelect, selected }: { res: InfraResource; onSelect: () => void; selected: boolean }) {
  return (
    <button
      onClick={onSelect}
      className={`rounded-md border p-3 text-left transition ${
        selected ? 'border-teal bg-ink-2' : 'border-edge bg-ink-2 hover:border-teal/50'
      }`}
    >
      <div className="flex items-center justify-between gap-2">
        <span className="truncate font-mono text-xs text-code">{res.name || res.id}</span>
        <span className="shrink-0 rounded bg-panel px-2 py-0.5 font-mono text-[10px] text-teal">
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
        className="max-h-[85vh] w-full max-w-lg overflow-y-auto rounded-lg border border-edge bg-panel p-5 shadow-xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between">
          <div>
            <h3 className="font-mono text-base text-code">{res.name || res.id}</h3>
            <span className="mt-1 inline-block rounded bg-ink-2 px-2 py-0.5 font-mono text-[10px] text-teal">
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

function Field({ label, value }: { label: string; value?: string }) {
  return (
    <div className="flex justify-between gap-3">
      <dt className="text-muted">{label}</dt>
      <dd className="truncate text-right font-mono text-code">{value || '—'}</dd>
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

function Panel({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="rounded-lg border border-edge bg-panel p-4">
      <h3 className="text-sm font-medium text-code">{title}</h3>
      <div className="mt-3 space-y-2">{children}</div>
    </div>
  )
}

function Row({ label, value }: { label: string; value: number }) {
  return (
    <div className="flex items-center justify-between font-mono text-xs">
      <span className="text-code">{label}</span>
      <span className="text-muted">{value}</span>
    </div>
  )
}

function EmptyLine() {
  return <p className="text-xs text-muted">None detected.</p>
}
