import { useMemo, useState } from 'react'
import type { Graph, GraphNode } from '../api'

interface Props {
  graph: Graph
  kind: 'component' | 'api' | 'data'
}

const KIND_TYPES: Record<Props['kind'], string[]> = {
  component: ['module', 'package', 'service', 'controller', 'entity', 'library'],
  api: ['endpoint', 'api'],
  data: ['database', 'queue', 'messaging', 'integration'],
}

const KIND_TITLES: Record<Props['kind'], string> = {
  component: 'Components',
  api: 'API Endpoints',
  data: 'Data & Integrations',
}

const KIND_EMPTY: Record<Props['kind'], string> = {
  component: 'No components were detected. The analyzer may not support this repository\'s languages yet.',
  api: 'No API endpoints were detected in this repository.',
  data: 'No database or messaging integrations were detected.',
}

export function NodeListView({ graph, kind }: Props) {
  const [query, setQuery] = useState('')
  const [selected, setSelected] = useState<GraphNode | null>(null)

  const types = KIND_TYPES[kind]
  const nodes = useMemo(() => {
    const q = query.trim().toLowerCase()
    return graph.nodes.filter((n) => {
      if (!types.includes(n.type)) return false
      if (!q) return true
      return (
        n.label.toLowerCase().includes(q) ||
        (n.meta?.path ?? '').toLowerCase().includes(q) ||
        (n.meta?.handler ?? '').toLowerCase().includes(q)
      )
    })
  }, [graph, types, query])

  return (
    <div className="flex h-full">
      <div className="flex min-w-0 flex-1 flex-col">
        <div className="flex items-center gap-3 border-b border-edge px-4 py-2">
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={`Search ${KIND_TITLES[kind].toLowerCase()}…`}
            className="w-64 rounded-md border border-edge bg-ink-2 px-3 py-1.5 font-mono text-xs text-code placeholder:text-muted focus:border-teal focus:outline-none"
          />
          <span className="ml-auto font-mono text-xs text-muted">
            {nodes.length} / {graph.nodes.filter((n) => types.includes(n.type)).length}
          </span>
        </div>

        <div className="min-h-0 flex-1 overflow-y-auto">
          {nodes.length === 0 ? (
            <div className="flex h-full items-center justify-center">
              <p className="max-w-sm px-6 text-center text-sm text-muted">{KIND_EMPTY[kind]}</p>
            </div>
          ) : (
            <table className="w-full border-collapse text-left">
              <thead className="sticky top-0 bg-panel-2 text-[10px] uppercase tracking-wide text-muted">
                <tr>
                  <th className="px-4 py-2 font-medium">Name</th>
                  <th className="px-4 py-2 font-medium">Type</th>
                  <th className="hidden px-4 py-2 font-medium md:table-cell">Source</th>
                </tr>
              </thead>
              <tbody className="font-mono text-xs">
                {nodes.map((n) => (
                  <tr
                    key={n.id}
                    onClick={() => setSelected(n)}
                    className={`cursor-pointer border-t border-edge transition hover:bg-panel ${
                      selected?.id === n.id ? 'bg-ink-2' : ''
                    }`}
                  >
                    <td className="px-4 py-2 text-code">{n.label}</td>
                    <td className="px-4 py-2 text-teal">{n.type}</td>
                    <td className="hidden truncate px-4 py-2 text-muted md:table-cell">
                      {n.meta?.path ?? n.meta?.handler ?? '—'}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>

      {selected && (
        <aside className="w-80 shrink-0 overflow-y-auto border-l border-edge p-4">
          <h3 className="font-mono text-sm text-code">{selected.label}</h3>
          <p className="mt-1 font-mono text-xs text-teal">{selected.type}</p>
          <dl className="mt-4 space-y-2 text-xs">
            {Object.entries(selected.meta ?? {}).map(([k, v]) => (
              <div key={k} className="flex justify-between gap-3">
                <dt className="text-muted">{k}</dt>
                <dd className="truncate text-right font-mono text-code">{v}</dd>
              </div>
            ))}
          </dl>
          <h4 className="mt-5 text-xs font-medium text-muted">Dependencies</h4>
          <ul className="mt-2 space-y-1 font-mono text-xs">
            {graph.edges
              .filter((e) => e.source === selected.id || e.target === selected.id)
              .map((e, i) => (
                <li key={i} className="flex justify-between gap-2 text-code">
                  <span className="truncate">{e.source === selected.id ? e.target : e.source}</span>
                  <span className="shrink-0 text-muted">{e.kind}</span>
                </li>
              ))}
          </ul>
          <button
            onClick={() => setSelected(null)}
            className="mt-6 w-full rounded-md border border-edge px-3 py-1.5 font-mono text-xs text-muted transition hover:border-teal hover:text-teal"
          >
            close
          </button>
        </aside>
      )}
    </div>
  )
}
