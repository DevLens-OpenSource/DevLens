import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  ReactFlow,
  Background,
  Controls,
  MiniMap,
  useNodesState,
  useEdgesState,
  Handle,
  Position,
  type Node,
  type Edge,
  type NodeProps,
} from '@xyflow/react'
import type { Graph, GraphNode, Job } from '../api'

const NODE_COLORS: Record<string, string> = {
  service: '#2dd4bf',
  module: '#a78bfa',
  package: '#f5a524',
  library: '#38bdf8',
  controller: '#f472b6',
  entity: '#34d399',
  endpoint: '#fbbf24',
  api: '#f9a8d4',
  'deployment-unit': '#60a5fa',
  repository: '#e2e8f0',
}

type GraphNodeData = { label: string; type: string; dimmed?: boolean } & Record<string, unknown>

type CustomGraphNode = Node<GraphNodeData>

function GraphNodeCard({ data }: NodeProps<CustomGraphNode>) {
  const color = NODE_COLORS[data.type] ?? '#94a3b8'
  return (
    <>
      <Handle type="target" position={Position.Top} />
      <div
        className={`rounded-md border bg-panel px-3 py-2 shadow-sm transition-all duration-200 ${
          data.dimmed ? 'opacity-25' : 'opacity-100'
        }`}
        style={{ borderColor: color }}
      >
        <div className="font-mono text-xs text-code">{data.label}</div>
        <div className="mt-0.5 font-mono text-[10px] uppercase tracking-wide" style={{ color }}>
          {data.type}
        </div>
      </div>
      <Handle type="source" position={Position.Bottom} />
    </>
  )
}

const nodeTypes = { graphNode: GraphNodeCard }

export function GraphView({ graph, job, onDownloadReport }: { graph: Graph; job: Job | null; onDownloadReport: () => void }) {
  const [query, setQuery] = useState('')
  const [filterType, setFilterType] = useState('')
  const [selected, setSelected] = useState<GraphNode | null>(null)

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return graph.nodes.filter((n) => {
      if (filterType && n.type !== filterType) return false
      if (q && !n.label.toLowerCase().includes(q) && !n.id.toLowerCase().includes(q)) return false
      return true
    })
  }, [graph, query, filterType])

  const filteredIds = useMemo(() => new Set(filtered.map((n) => n.id)), [filtered])

  const [nodes, setNodes, onNodesChange] = useNodesState<Node>([])
  const [edges, setEdges, onEdgesChange] = useEdgesState<Edge>([])

  const [focusId, setFocusId] = useState<string | null>(null)

  const focusNeighbors = useMemo(() => {
    if (!focusId) return new Set<string>()
    const ids = new Set<string>([focusId])
    for (const e of graph.edges) {
      if (e.source === focusId) ids.add(e.target)
      if (e.target === focusId) ids.add(e.source)
    }
    return ids
  }, [focusId, graph.edges])

  const visibleEdges = useMemo(
    () => graph.edges.filter((e) => filteredIds.has(e.source) && filteredIds.has(e.target)),
    [graph, filteredIds],
  )

  useEffect(() => {
    setNodes(
      filtered.map((n, i) => ({
        id: n.id,
        type: 'graphNode',
        position: { x: (i % 5) * 190 + 40, y: Math.floor(i / 5) * 120 + 40 },
        data: { label: n.label, type: n.type, dimmed: !!focusId && !focusNeighbors.has(n.id) },
      })),
    )
    setEdges(
      visibleEdges.map((e, i) => ({
        id: e.id || `e${i}`,
        source: e.source,
        target: e.target,
        label: e.kind,
        type: 'smoothstep',
      })),
    )
  }, [filtered, visibleEdges, focusId, focusNeighbors, setNodes, setEdges])

  const onNodeClick = useCallback(
    (_: React.MouseEvent, node: Node) => {
      const n = graph.nodes.find((x) => x.id === node.id) ?? null
      setSelected(n)
      setFocusId(n ? n.id : null)
    },
    [graph],
  )

  const onPaneClick = useCallback(() => {
    setSelected(null)
    setFocusId(null)
  }, [])

  const types = useMemo(() => Array.from(new Set(graph.nodes.map((n) => n.type))).sort(), [graph])

  return (
    <div className="flex h-full">
      <div className="h-full min-w-0 flex-1">
        <div className="flex items-center gap-3 border-b border-edge px-4 py-2">
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search components…"
            className="w-56 rounded-md border border-edge bg-ink-2 px-3 py-1.5 font-mono text-xs text-code placeholder:text-muted focus:border-teal focus:outline-none"
          />
          <select
            value={filterType}
            onChange={(e) => setFilterType(e.target.value)}
            className="rounded-md border border-edge bg-ink-2 px-3 py-1.5 font-mono text-xs text-code focus:border-teal focus:outline-none"
          >
            <option value="">All types</option>
            {types.map((t) => (
              <option key={t} value={t}>
                {t}
              </option>
            ))}
          </select>
          <button
            onClick={onDownloadReport}
            title="Download the architecture report"
            className="ml-auto rounded-md border border-edge bg-ink-2 px-3 py-1.5 font-mono text-xs text-code transition hover:border-teal hover:text-teal"
          >
            report ↓
          </button>
          <span className="font-mono text-xs text-muted">
            {filtered.length} / {graph.nodes.length} nodes
          </span>
        </div>

        <div className="h-[calc(100%-45px)]">
          <ReactFlow
            nodes={nodes}
            edges={edges}
            onNodesChange={onNodesChange}
            onEdgesChange={onEdgesChange}
            onNodeClick={onNodeClick}
            onPaneClick={onPaneClick}
            nodeTypes={nodeTypes}
            fitView
            minZoom={0.2}
            maxZoom={2}
          >
            <Background gap={28} />
            <Controls />
            <MiniMap nodeColor={(n) => NODE_COLORS[(n.data as { type: string }).type] ?? '#94a3b8'} />
          </ReactFlow>
        </div>
      </div>

      <aside className="w-80 shrink-0 overflow-y-auto border-l border-edge p-4">
        {selected ? (
          <>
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
            <h4 className="mt-5 text-xs font-medium text-muted">Relationships</h4>
            <ul className="mt-2 space-y-1 font-mono text-xs">
              {graph.edges
                .filter((e) => e.source === selected.id || e.target === selected.id)
                .map((e, i) => (
                  <li key={i} className="flex justify-between gap-2 text-code">
                    <span className="truncate">
                      {e.source === selected.id ? e.target : e.source}
                    </span>
                    <span className="shrink-0 text-muted">{e.kind}</span>
                  </li>
                ))}
            </ul>
          </>
        ) : (
          <p className="text-sm text-muted">Select a node to inspect its details.</p>
        )}
        {job && (
          <div className="mt-6 border-t border-edge pt-3">
            <p className="font-mono text-xs text-muted">
              job {job.jobId.slice(0, 12)}…
            </p>
          </div>
        )}
      </aside>
    </div>
  )
}
