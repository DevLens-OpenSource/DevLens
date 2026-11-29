// Typed client for the DevLens Gateway API.

import type { InfraWiseReport } from './types'

const BASE = import.meta.env.VITE_API_BASE ?? '/api/v1'

export interface Job {
  jobId: string
  status: 'pending' | 'acquiring' | 'analysing' | 'assembling' | 'completed' | 'failed' | 'cancelled'
  progress: number
  source: { type: string; url?: string; localPath?: string }
  createdAt: string
  updatedAt: string
  steps?: { name: string; status: string; detail?: string }[]
  errors?: { code: string; message: string }[]
  result?: { graphId?: string; reportId?: string; sourceId?: string; infraReportId?: string }
}

export interface GraphNode {
  id: string
  type: string
  label: string
  meta?: Record<string, string>
}

export interface GraphEdge {
  id: string
  source: string
  target: string
  kind: string
  label?: string
}

export interface Graph {
  graphId: string
  nodes: GraphNode[]
  edges: GraphEdge[]
}

export interface Report {
  reportId: string
  format: string
  content: string
}

export class ApiError extends Error {
  constructor(public code: string, message: string) {
    super(message)
    this.name = 'ApiError'
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response
  try {
    res = await fetch(`${BASE}${path}`, {
      ...init,
      headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) },
    })
  } catch {
    throw new ApiError('NETWORK', 'Cannot reach DevLens backend. Is it running?')
  }

  if (!res.ok) {
    let code = 'HTTP_' + res.status
    let message = `Request failed (${res.status})`
    try {
      const body = await res.json()
      if (body?.error) {
        code = body.error.code
        message = body.error.message
      }
    } catch {
      // ignore non-JSON error body
    }
    throw new ApiError(code, message)
  }

  const envelope = (await res.json()) as { data: T }
  return envelope.data
}

export const api = {
  createJob(source: { type: string; url: string; localPath?: string }) {
    return request<Job>('/jobs', { method: 'POST', body: JSON.stringify({ source }) })
  },
  getJob(jobId: string) {
    return request<Job>(`/jobs/${encodeURIComponent(jobId)}`)
  },
  listJobs() {
    return request<Job[]>('/jobs')
  },
  getGraph(graphId: string) {
    return request<Graph>(`/graphs/${encodeURIComponent(graphId)}`)
  },
  getReport(reportId: string) {
    return request<Report>(`/reports/${encodeURIComponent(reportId)}`)
  },
  downloadReport(reportId: string) {
    return fetch(`${BASE}/reports/${encodeURIComponent(reportId)}/download`)
  },
  aiStatus() {
    return request<{ enabled: boolean; provider?: string; model?: string; providers: string[] }>('/ai/status')
  },
  aiConfigure(cfg: { enabled: boolean; provider?: string; model?: string; apiKey?: string }) {
    return request<{ ok: boolean }>('/ai/configure', {
      method: 'POST',
      body: JSON.stringify(cfg),
    })
  },
  getInfraReport(reportId: string) {
    return request<InfraWiseReport>(`/infrawise/${encodeURIComponent(reportId)}`)
  },
}
