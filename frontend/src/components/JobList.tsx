import { useCallback, useEffect, useState } from 'react'
import { api } from '../api'
import type { Job } from '../types'

interface Props {
  activeJobId?: string
  onSelect: (job: Job) => void
}

export function JobList({ activeJobId, onSelect }: Props) {
  const [jobs, setJobs] = useState<Job[]>([])
  const [open, setOpen] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const refresh = useCallback(async () => {
    try {
      const list = await api.listJobs()
      setJobs(list)
      setError(null)
    } catch {
      setError('Could not load job history')
    }
  }, [])

  useEffect(() => {
    refresh()
  }, [refresh])

  const statusColor = (s: string) =>
    s === 'completed' ? 'text-teal' : s === 'failed' ? 'text-red-400' : s === 'pending' ? 'text-amber' : 'text-muted'

  return (
    <div className="mt-6">
      <button
        onClick={() => setOpen((v) => !v)}
        className="flex w-full items-center justify-between text-xs font-medium text-muted transition hover:text-code"
      >
        <span>Analysis history</span>
        <span className="font-mono">{open ? '−' : '+'}</span>
      </button>

      {open && (
        <div className="mt-2 space-y-1.5">
          {error && <p className="text-xs text-red-400">{error}</p>}
          {!error && jobs.length === 0 && <p className="text-xs text-muted">No analyses yet.</p>}
          {jobs.map((j) => (
            <button
              key={j.jobId}
              onClick={() => onSelect(j)}
              className={`w-full rounded-md border p-2 text-left transition ${
                j.jobId === activeJobId
                  ? 'border-teal bg-ink-2'
                  : 'border-edge bg-panel hover:border-teal/50'
              }`}
            >
              <div className="flex items-center justify-between">
                <span className="truncate font-mono text-[10px] text-code">{j.source.url || j.source.localPath}</span>
                <span className={`shrink-0 font-mono text-[9px] uppercase ${statusColor(j.status)}`}>{j.status}</span>
              </div>
              <div className="mt-0.5 flex items-center justify-between font-mono text-[9px] text-muted">
                <span>{new Date(j.createdAt).toLocaleString()}</span>
                <span>{Math.round(j.progress * 100)}%</span>
              </div>
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
