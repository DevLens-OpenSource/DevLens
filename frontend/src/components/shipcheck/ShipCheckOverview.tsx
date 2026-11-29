import { useMemo } from 'react'
import type { ShipCheckReport, ShipCategory } from '../../types'

interface Props {
  report: ShipCheckReport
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

export function ShipCheckOverview({ report }: Props) {
  const { assessment, warnings } = report
  const pct = Math.round(assessment.overall * 100)

  const catMap = useMemo(() => {
    const m = new Map<ShipCategory, (typeof assessment.categories)[number]>()
    for (const c of assessment.categories) m.set(c.category, c)
    return m
  }, [assessment])

  return (
    <div className="h-full overflow-y-auto bg-gradient-to-b from-ink to-ink-2 p-6">
      <div className="max-w-4xl">
        {/* Masthead */}
        <div className="rounded-xl border border-amber/30 bg-gradient-to-br from-ink-2 to-panel p-6">
          <div className="flex flex-wrap items-center gap-4">
            <div className="flex h-12 w-12 items-center justify-center rounded-lg border border-amber/40 bg-amber/10">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#f5a524" strokeWidth="1.8">
                <path d="M12 3v4M12 17v4M5.6 6.6l2.8 2.8M15.6 14.6l2.8 2.8M3 12h4M17 12h4" />
                <circle cx="12" cy="12" r="3" />
              </svg>
            </div>
            <div>
              <h2 className="font-mono text-lg font-semibold text-amber">ShipCheck</h2>
              <p className="font-mono text-xs text-muted">
                Production readiness · {assessment.criticalBlockers} critical blockers ·{' '}
                {assessment.highFindings} high findings
              </p>
            </div>
          </div>

          <div className="mt-6 flex flex-wrap items-end justify-between gap-4">
            <div>
              <p className="text-[10px] uppercase tracking-wide text-muted">Overall readiness</p>
              <p className="font-mono text-4xl text-amber">{pct}%</p>
            </div>
            <div className="h-3 w-64 overflow-hidden rounded-full bg-panel-2">
              <div className="h-full rounded-full bg-gradient-to-r from-amber to-teal" style={{ width: `${pct}%` }} />
            </div>
          </div>
          <p className="mt-3 text-[10px] leading-relaxed text-muted">
            {assessment.methodology} · UNKNOWN checks never improve the score · this is a planning heuristic, not a
            guarantee of production safety.
          </p>
        </div>

        {/* Category cards */}
        <div className="mt-5 grid grid-cols-1 gap-3 md:grid-cols-2 lg:grid-cols-3">
          {CATEGORIES.map((c) => {
            const r = catMap.get(c.id)
            if (!r) return null
            const status = r.fail > 0 ? 'FAIL' : r.unknown > 0 && r.pass === 0 ? 'UNKNOWN' : r.pass > 0 || r.fail > 0 ? 'PASS' : 'UNKNOWN'
            return (
              <div key={c.id} className="rounded-xl border border-edge bg-panel p-4">
                <div className="flex items-center justify-between">
                  <h3 className="font-mono text-sm text-code">{c.label}</h3>
                  <span className={`rounded-md border px-2 py-0.5 font-mono text-[10px] ${STATUS_STYLE[status]}`}>
                    {status}
                  </span>
                </div>
                <div className="mt-3 grid grid-cols-4 gap-1 text-center">
                  <Mini label="PASS" value={r.pass} tone="text-teal" />
                  <Mini label="FAIL" value={r.fail} tone="text-red-400" />
                  <Mini label="UNK" value={r.unknown} tone="text-amber" />
                  <Mini label="N/A" value={r.notApplicable} tone="text-muted" />
                </div>
                <div className="mt-3 h-1.5 overflow-hidden rounded-full bg-panel-2">
                  <div className="h-full bg-amber" style={{ width: `${Math.round(r.score * 100)}%` }} />
                </div>
                <p className="mt-2 font-mono text-[10px] text-muted">score {Math.round(r.score * 100)}%</p>
              </div>
            )
          })}
        </div>

        {/* Warnings */}
        {warnings && warnings.length > 0 && (
          <div className="mt-5 rounded-lg border border-amber/30 bg-amber/5 p-4">
            <h3 className="font-mono text-xs font-medium text-amber">Warnings</h3>
            <ul className="mt-2 space-y-1 text-xs text-muted">
              {warnings.map((w, i) => (
                <li key={i} className="flex gap-2"><span className="text-amber">⚠</span><span>{w}</span></li>
              ))}
            </ul>
          </div>
        )}
      </div>
    </div>
  )
}

function Mini({ label, value, tone }: { label: string; value: number; tone: string }) {
  return (
    <div>
      <p className={`font-mono text-lg ${tone}`}>{value}</p>
      <p className="text-[9px] uppercase tracking-wide text-muted">{label}</p>
    </div>
  )
}
