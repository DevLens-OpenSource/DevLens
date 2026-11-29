import { useMemo } from 'react'
import type { CostEstimate, InfraWiseReport } from '../../types'

interface Props {
  report: InfraWiseReport
}

export function CostExplorer({ report }: Props) {
  const estimates = report.costEstimates ?? []

  const total = useMemo(() => estimates.reduce((s, e) => s + e.monthlyTotal, 0), [estimates])

  if (estimates.length === 0) {
    return (
      <div className="flex h-full items-center justify-center p-6">
        <div className="max-w-md text-center">
          <p className="font-mono text-sm text-amber">No cost estimate</p>
          <p className="mt-2 text-sm text-muted">
            No priced resources were detected, or the provider/region was not recognized.
            Cost estimates require identifiable cloud resources and a region.
          </p>
          {(report.warnings ?? []).length > 0 && (
            <ul className="mt-4 space-y-1 text-left text-xs text-muted">
              {report.warnings!.map((w, i) => (
                <li key={i} className="flex gap-2">
                  <span className="text-amber">⚠</span>
                  <span>{w}</span>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    )
  }

  return (
    <div className="h-full overflow-y-auto p-6">
      <div className="max-w-4xl">
        <div className="rounded-xl border border-lilac/30 bg-gradient-to-br from-ink-2 to-panel p-6">
          <div className="flex items-end justify-between">
            <div>
              <h2 className="font-mono text-lg font-semibold text-lilac">Estimated monthly cost</h2>
              <p className="mt-1 font-mono text-xs text-muted">Itemized estimate — not an invoice.</p>
            </div>
            <p className="font-mono text-3xl text-lilac">${total.toFixed(2)}</p>
          </div>
          <div className="mt-4 rounded-md border border-amber/30 bg-amber/5 p-3 text-xs text-muted">
            <span className="font-medium text-amber">Disclaimer:</span> {estimates[0].disclaimer} Prices are
            sample reference rates from a versioned catalog (last updated {estimates[0].lastUpdated}).
          </div>
        </div>

        {estimates.map((est) => (
          <EstimateCard key={est.provider} est={est} />
        ))}

        <div className="mt-5 rounded-lg border border-edge bg-panel p-4">
          <h3 className="text-sm font-medium text-code">Capability & uncertainty</h3>
          <p className="mt-2 text-xs leading-relaxed text-muted">
            Estimates separate fixed charges (always-on instances, load balancers) from usage-based charges
            (storage, serverless invocations). Missing inputs lower confidence. This tool is for planning,
            not billing. Reference official provider pricing APIs for production decisions.
          </p>
        </div>
      </div>
    </div>
  )
}

function EstimateCard({ est }: { est: CostEstimate }) {
  const fixed = est.items.filter((i) => !i.isUsageBased).reduce((s, i) => s + i.monthlyCost, 0)
  const usage = est.items.filter((i) => i.isUsageBased).reduce((s, i) => s + i.monthlyCost, 0)

  return (
    <div className="mt-5 rounded-lg border border-edge bg-panel p-5">
      <div className="flex items-center justify-between">
        <h3 className="font-mono text-sm text-code">{est.provider} · {est.region || 'default region'}</h3>
        <span className="rounded bg-ink-2 px-2 py-0.5 font-mono text-[10px] text-teal">
          uncertainty: {est.uncertainty}
        </span>
      </div>

      <div className="mt-4 grid grid-cols-3 gap-3 text-center">
        <MiniStat label="Fixed / mo" value={`$${fixed.toFixed(2)}`} />
        <MiniStat label="Usage / mo" value={`$${usage.toFixed(2)}`} />
        <MiniStat label="Total / mo" value={`$${est.monthlyTotal.toFixed(2)}`} />
      </div>

      <div className="mt-4 overflow-x-auto">
        <table className="w-full min-w-[480px] border-collapse text-left font-mono text-xs">
          <thead className="text-[10px] uppercase tracking-wide text-muted">
            <tr>
              <th className="px-3 py-2 font-medium">Resource</th>
              <th className="px-3 py-2 font-medium">Qty</th>
              <th className="px-3 py-2 font-medium">Unit price</th>
              <th className="px-3 py-2 font-medium">Monthly</th>
              <th className="px-3 py-2 font-medium">Type</th>
            </tr>
          </thead>
          <tbody>
            {est.items.map((it, i) => (
              <tr key={i} className="border-t border-edge">
                <td className="px-3 py-2 text-code">{it.description}</td>
                <td className="px-3 py-2 text-muted">{it.quantity}</td>
                <td className="px-3 py-2 text-muted">${it.unitPrice.toFixed(2)} / {it.unit}</td>
                <td className="px-3 py-2 text-code">${it.monthlyCost.toFixed(2)}</td>
                <td className="px-3 py-2 text-muted">{it.isUsageBased ? 'usage' : 'fixed'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}

function MiniStat({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-md border border-edge bg-ink-2 p-3">
      <p className="font-mono text-lg text-code">{value}</p>
      <p className="mt-0.5 text-[10px] uppercase tracking-wide text-muted">{label}</p>
    </div>
  )
}
