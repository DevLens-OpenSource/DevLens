import { useMemo, useState } from 'react'
import type { InfraWiseReport, Optimization } from '../../types'

interface Props {
  report: InfraWiseReport
}

const CATEGORY_COLOR: Record<string, string> = {
  'over-provisioning': 'text-amber',
  'unused-resource': 'text-muted',
  'expensive-managed': 'text-red-400',
  'missing-autoscaling': 'text-teal',
  'inefficient-architecture': 'text-lilac',
};

export function OptimizationCenter({ report }: Props) {
  const opts = report.optimizations ?? []
  const [open, setOpen] = useState<string | null>(null)

  const sorted = useMemo(() => [...opts].sort((a, b) => a.priority - b.priority), [opts])

  if (sorted.length === 0) {
    return (
      <div className="flex h-full items-center justify-center p-6">
        <p className="max-w-md text-center text-sm text-muted">No optimization opportunities detected.</p>
      </div>
    )
  }

  return (
    <div className="h-full overflow-y-auto p-6">
      <div className="max-w-3xl">
        <div className="rounded-xl border border-lilac/30 bg-gradient-to-br from-ink-2 to-panel p-6">
          <h2 className="font-mono text-lg font-semibold text-lilac">Optimization center</h2>
          <p className="mt-1 text-xs text-muted">
            Evidence-based opportunities for cost and architecture improvements. Savings are only shown when
            they can be calculated from detected resources and pricing data.
          </p>
          <div className="mt-4 flex flex-wrap gap-2">
            <span className="rounded bg-ink-2 px-2 py-0.5 font-mono text-[10px] text-amber">over-provisioning</span>
            <span className="rounded bg-ink-2 px-2 py-0.5 font-mono text-[10px] text-muted">unused-resource</span>
            <span className="rounded bg-ink-2 px-2 py-0.5 font-mono text-[10px] text-red-400">expensive-managed</span>
            <span className="rounded bg-ink-2 px-2 py-0.5 font-mono text-[10px] text-teal">missing-autoscaling</span>
          </div>
        </div>

        {sorted.map((o) => (
          <OptCard key={o.id} o={o} expanded={open === o.id} onToggle={() => setOpen(open === o.id ? null : o.id)} />
        ))}
      </div>
    </div>
  )
}

function OptCard({ o, expanded, onToggle }: { o: Optimization; expanded: boolean; onToggle: () => void }) {
  const color = CATEGORY_COLOR[o.category] ?? 'text-muted'
  return (
    <div className="mt-4 rounded-lg border border-edge bg-panel">
      <button onClick={onToggle} className="flex w-full items-start justify-between gap-3 p-4 text-left">
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <span className={`font-mono text-[10px] uppercase tracking-wide ${color}`}>{o.category}</span>
            <span className="rounded bg-ink-2 px-2 py-0.5 font-mono text-[10px] text-muted">priority {o.priority}</span>
            <span className="rounded bg-ink-2 px-2 py-0.5 font-mono text-[10px] text-teal">{o.confidence}</span>
          </div>
          <h3 className="mt-2 font-mono text-sm text-code">{o.title}</h3>
          <p className="mt-1 text-xs text-muted">{o.detected}</p>
        </div>
        <span className="shrink-0 font-mono text-muted">{expanded ? '−' : '+'}</span>
      </button>
      {expanded && (
        <div className="border-t border-edge p-4">
          <p className="text-xs leading-relaxed text-muted">
            <span className="font-medium text-code">Why:</span> {o.whyProblematic}
          </p>
          {o.evidence && o.evidence.length > 0 && (
            <div className="mt-3">
              <h4 className="text-[10px] uppercase tracking-wide text-muted">Evidence</h4>
              <ul className="mt-1.5 space-y-1 font-mono text-[10px] text-muted">
                {o.evidence.slice(0, 5).map((e, i) => (
                  <li key={i}>
                    {e.file}:{e.lineStart}-{e.lineEnd} ({e.confidence})
                  </li>
                ))}
              </ul>
            </div>
          )}
          <div className="mt-3 rounded-md border border-edge bg-ink-2 p-3">
            <h4 className="text-[10px] uppercase tracking-wide text-teal">Suggestion</h4>
            <p className="mt-1 text-xs text-code">{o.suggestion}</p>
            <p className="mt-2 text-xs text-muted">Impact: {o.expectedImpact}</p>
            {o.potentialSavings != null && (
              <p className="mt-2 font-mono text-xs text-teal">Potential savings: ${o.potentialSavings.toFixed(2)}/mo</p>
            )}
          </div>
          {(o.tradeOffs?.length ?? 0) > 0 && (
            <div className="mt-3">
              <h4 className="text-[10px] uppercase tracking-wide text-amber">Trade-offs / risks</h4>
              <ul className="mt-1.5 space-y-1 text-xs text-muted">
                {o.tradeOffs!.map((t, i) => (
                  <li key={i}>- {t}</li>
                ))}
              </ul>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
