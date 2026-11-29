import { useMemo, useState } from 'react'
import type { ShipCheckReport, ShipFinding, ShipSeverity } from '../../types'

interface Props {
  report: ShipCheckReport
  category?: ShipFinding['category']
  title: string
}

const SEV_STYLE: Record<string, string> = {
  critical: 'bg-red-400/15 text-red-400 border-red-400/40',
  high: 'bg-orange-400/15 text-orange-400 border-orange-400/40',
  medium: 'bg-amber/15 text-amber border-amber/30',
  low: 'bg-teal/15 text-teal border-teal/30',
  informational: 'bg-muted/15 text-muted border-edge',
}

const SEV_ORDER: ShipSeverity[] = ['critical', 'high', 'medium', 'low', 'informational']

export function ShipCheckFindings({ report, category, title }: Props) {
  const [sev, setSev] = useState<string>('')
  const [selected, setSelected] = useState<ShipFinding | null>(null)

  const findings = useMemo(() => {
    const all: ShipFinding[] = []
    for (const c of report.checks) {
      for (const f of c.findings ?? []) {
        if (category && f.category !== category) continue
        if (!f.suppressed) all.push(f)
      }
    }
    if (sev) return all.filter((f) => f.severity === sev)
    return all.sort((a, b) => SEV_ORDER.indexOf(a.severity) - SEV_ORDER.indexOf(b.severity))
  }, [report, category, sev])

  if (findings.length === 0) {
    return (
      <div className="flex h-full items-center justify-center p-6">
        <p className="max-w-md text-center text-sm text-muted">No findings in this view.</p>
      </div>
    )
  }

  return (
    <div className="flex h-full">
      <div className="flex min-w-0 flex-1 flex-col">
        <div className="flex items-center gap-2 border-b border-edge px-4 py-2">
          <h3 className="font-mono text-sm text-code">{title}</h3>
          <span className="ml-auto flex gap-1">
            {['', 'critical', 'high', 'medium', 'low', 'informational'].map((s) => (
              <button
                key={s}
                onClick={() => setSev(s)}
                className={`rounded px-2 py-1 font-mono text-[10px] transition ${
                  sev === s ? 'bg-amber text-ink' : 'text-muted hover:text-code'
                }`}
              >
                {s || 'all'}
              </button>
            ))}
          </span>
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto p-4">
          <div className="space-y-2">
            {findings.map((f) => (
              <button
                key={f.id}
                onClick={() => setSelected(f)}
                className="flex w-full items-start gap-3 rounded-lg border border-edge bg-panel p-3 text-left transition hover:border-amber/40"
              >
                <span className={`mt-0.5 shrink-0 rounded-md border px-2 py-0.5 font-mono text-[10px] ${SEV_STYLE[f.severity]}`}>
                  {f.severity}
                </span>
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2">
                    <span className="font-mono text-xs text-code">{f.title}</span>
                    <span className="rounded bg-ink-2 px-1.5 py-0.5 font-mono text-[9px] text-muted">{f.category}</span>
                  </div>
                  <p className="mt-1 truncate text-xs text-muted">{f.description}</p>
                  {f.file && (
                    <p className="mt-1 font-mono text-[10px] text-muted">
                      {f.file}:{f.lineStart || 1}-{f.lineEnd || 1}
                    </p>
                  )}
                </div>
              </button>
            ))}
          </div>
        </div>
      </div>

      {selected && <FindingDetail finding={selected} onClose={() => setSelected(null)} />}
    </div>
  )
}

function FindingDetail({ finding, onClose }: { finding: ShipFinding; onClose: () => void }) {
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4" onClick={onClose}>
      <div
        className="max-h-[85vh] w-full max-w-lg overflow-y-auto rounded-xl border border-amber/30 bg-panel p-5 shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between">
          <div>
            <h3 className="font-mono text-base text-code">{finding.title}</h3>
            <div className="mt-1 flex gap-2">
              <span className="rounded-md border border-red-400/30 bg-red-400/10 px-2 py-0.5 font-mono text-[10px] text-red-400">
                {finding.severity}
              </span>
              <span className="rounded-md border border-edge bg-ink-2 px-2 py-0.5 font-mono text-[10px] text-muted">
                {finding.confidence} · {finding.category}
              </span>
            </div>
          </div>
          <button onClick={onClose} className="font-mono text-xs text-muted hover:text-code">✕</button>
        </div>

        {finding.file && (
          <p className="mt-3 font-mono text-xs text-muted">
            {finding.file}:{finding.lineStart || 1}-{finding.lineEnd || 1}
          </p>
        )}
        <p className="mt-3 text-sm leading-relaxed text-muted">{finding.description}</p>

        <div className="mt-4 rounded-md border border-edge bg-ink-2 p-3">
          <h4 className="text-[10px] uppercase tracking-wide text-amber">Why it matters</h4>
          <p className="mt-1 text-xs text-code">{finding.whyMatters}</p>
        </div>

        <div className="mt-3 rounded-md border border-teal/30 bg-teal/5 p-3">
          <h4 className="text-[10px] uppercase tracking-wide text-teal">Remediation</h4>
          <p className="mt-1 text-xs text-code">{finding.remediation}</p>
        </div>

        {finding.evidence && finding.evidence.length > 0 && (
          <div className="mt-4">
            <h4 className="text-[10px] uppercase tracking-wide text-muted">Evidence</h4>
            <ul className="mt-1.5 space-y-1 font-mono text-[10px] text-muted">
              {finding.evidence.map((e, i) => (
                <li key={i}>{e.file}:{e.lineStart}-{e.lineEnd} ({e.confidence})</li>
              ))}
            </ul>
          </div>
        )}

        {finding.references && finding.references.length > 0 && (
          <div className="mt-4">
            <h4 className="text-[10px] uppercase tracking-wide text-muted">References</h4>
            <ul className="mt-1.5 space-y-1 text-xs text-teal">
              {finding.references.map((r, i) => (
                <li key={i} className="break-all">{r}</li>
              ))}
            </ul>
          </div>
        )}
      </div>
    </div>
  )
}
