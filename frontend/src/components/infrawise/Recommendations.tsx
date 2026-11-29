import type { InfraWiseReport, Recommendation } from '../../types'

interface Props {
  report: InfraWiseReport
}

const ARCHETYPE_LABEL: Record<string, string> = {
  vm: 'VM / managed service',
  container: 'Managed container service',
  'managed-k8s': 'Kubernetes (managed)',
  serverless: 'Serverless',
};

export function Recommendations({ report }: Props) {
  const recs = report.recommendations ?? []

  if (recs.length === 0) {
    return (
      <div className="flex h-full items-center justify-center p-6">
        <p className="max-w-md text-center text-sm text-muted">
          No architecture recommendations could be generated from the detected infrastructure.
        </p>
      </div>
    )
  }

  return (
    <div className="h-full overflow-y-auto p-6">
      <div className="max-w-4xl">
        <div className="rounded-xl border border-lilac/30 bg-gradient-to-br from-ink-2 to-panel p-6">
          <h2 className="font-mono text-lg font-semibold text-lilac">Architecture recommendations</h2>
          <p className="mt-1 text-xs text-muted">
            Deterministic alternatives based on detected infrastructure and workload assumptions. These are
            recommendations for discussion — not automated provisioning.
          </p>
          <div className="mt-3 flex flex-wrap gap-2">
            {Object.entries(ARCHETYPE_LABEL).map(([k, v]) => (
              <span key={k} className="rounded bg-ink-2 px-2 py-0.5 font-mono text-[10px] text-muted">
                {v}
              </span>
            ))}
          </div>
        </div>

        {recs.map((r) => (
          <RecCard key={r.id} r={r} />
        ))}

        <div className="mt-5 rounded-lg border border-edge bg-panel p-4">
          <h3 className="text-sm font-medium text-code">Assumptions</h3>
          <p className="mt-2 text-xs text-muted">
            {report.assumptions.set
              ? `You provided workload assumptions (traffic ${report.assumptions.expectedTraffic || 'n/a'}, ` +
                `${report.assumptions.concurrentUsers || 0} concurrent users, region ${report.assumptions.region || 'n/a'}).`
              : 'No workload assumptions were provided. Cost and sizing estimates are limited and treat detected resources as-is.'}
          </p>
        </div>
      </div>
    </div>
  )
}

function RecCard({ r }: { r: Recommendation }) {
  const maxAdv = Math.max(r.advantages?.length ?? 0, r.disadvantages?.length ?? 0)
  return (
    <div className="mt-5 rounded-xl border border-lilac/20 bg-panel p-5">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h3 className="font-mono text-base text-code">{r.title}</h3>
          <span className="mt-1 inline-block rounded bg-ink-2 px-2 py-0.5 font-mono text-[10px] text-teal">
            {ARCHETYPE_LABEL[r.archetype] ?? r.archetype} · confidence {r.confidence}
          </span>
        </div>
        <div className="text-right">
          <p className="text-[10px] uppercase tracking-wide text-muted">Suitability</p>
          <div className="mt-1 h-2 w-24 overflow-hidden rounded-full bg-panel-2">
            <div className="h-full bg-teal" style={{ width: `${Math.max(r.suitability, 2)}%` }} />
          </div>
        </div>
      </div>

      <p className="mt-3 text-sm leading-relaxed text-muted">{r.description}</p>

      {r.estimatedCost && (
        <div className="mt-3 rounded-md border border-edge bg-ink-2 px-3 py-2 font-mono text-xs">
          <span className="text-muted">Est. monthly:</span>{' '}
          <span className="text-teal">${r.estimatedCost.monthlyTotal.toFixed(2)}</span>{' '}
          <span className="text-muted">({r.estimatedCost.provider}, {r.estimatedCost.currency})</span>
        </div>
      )}

      <div className={`mt-4 grid gap-4 ${maxAdv > 0 ? 'grid-cols-1 md:grid-cols-2' : ''}`}>
        {(r.advantages?.length ?? 0) > 0 && (
          <div>
            <h4 className="text-xs font-medium text-teal">Advantages</h4>
            <ul className="mt-2 space-y-1 text-xs text-muted">
              {r.advantages!.map((a, i) => (
                <li key={i} className="flex gap-2"><span className="text-teal">+</span>{a}</li>
              ))}
            </ul>
          </div>
        )}
        {(r.disadvantages?.length ?? 0) > 0 && (
          <div>
            <h4 className="text-xs font-medium text-red-400">Disadvantages</h4>
            <ul className="mt-2 space-y-1 text-xs text-muted">
              {r.disadvantages!.map((a, i) => (
                <li key={i} className="flex gap-2"><span className="text-red-400">–</span>{a}</li>
              ))}
            </ul>
          </div>
        )}
      </div>

      {(r.tradeOffs?.length ?? 0) > 0 && (
        <div className="mt-4 rounded-md border border-amber/30 bg-amber/5 p-3">
          <h4 className="text-xs font-medium text-amber">Trade-offs</h4>
          <ul className="mt-1.5 space-y-1 text-xs text-muted">
            {r.tradeOffs!.map((t, i) => (
              <li key={i} className="flex gap-2"><span className="text-amber">⚠</span>{t}</li>
            ))}
          </ul>
        </div>
      )}
    </div>
  )
}
