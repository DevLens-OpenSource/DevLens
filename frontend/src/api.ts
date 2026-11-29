// Typed client for the DevLens Gateway API.

import type { InfraWiseReport, ShipCheckReport, ShipAssessment, ShipFinding, Job, Graph, GraphNode, GraphEdge, ProviderInfo } from './types'

const BASE = import.meta.env.VITE_API_BASE ?? '/api/v1'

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
  createJob(source: { type: string; url: string; localPath?: string }, mode?: string) {
    return request<Job>('/jobs', {
      method: 'POST',
      body: JSON.stringify({ source, ...(mode ? { mode } : {}) }),
    })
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
    return request<{ enabled: boolean; provider?: string; model?: string; providerInfo: ProviderInfo[] }>('/ai/status')
  },
  aiConfigure(cfg: {
    enabled: boolean
    provider?: string
    model?: string
    apiKey?: string
    baseUrl?: string
    deployment?: string
    apiVersion?: string
  }) {
    return request<{ ok: boolean }>('/ai/configure', {
      method: 'POST',
      body: JSON.stringify(cfg),
    })
  },
  aiTest(cfg: {
    provider: string
    model?: string
    apiKey?: string
    baseUrl?: string
    deployment?: string
    apiVersion?: string
  }) {
    return request<{ ok: boolean }>('/ai/test', {
      method: 'POST',
      body: JSON.stringify(cfg),
    })
  },
  aiModels(provider: string) {
    return request<{ models: string[] }>(`/ai/models?provider=${encodeURIComponent(provider)}`)
  },
  aiDescribe(ir: unknown) {
    return request<{ description: string; origin: string }>('/ai/describe', {
      method: 'POST',
      body: JSON.stringify({ ir }),
    })
  },
  getInfraReport(reportId: string) {
    return request<InfraWiseReport>(`/infrawise/${encodeURIComponent(reportId)}`)
  },
  getShipCheckReport(reportId: string) {
    return request<ShipCheckReport>(`/shipcheck/${encodeURIComponent(reportId)}`)
  },
  getShipFindings(reportId: string, severity?: string) {
    const q = severity ? `?severity=${encodeURIComponent(severity)}` : ''
    return request<ShipFinding[]>(`/shipcheck/${encodeURIComponent(reportId)}/findings${q}`)
  },
  getShipAssessment(reportId: string) {
    return request<ShipAssessment>(`/shipcheck/${encodeURIComponent(reportId)}/assessment`)
  },
  exportShipCheck(reportId: string, format: 'json' | 'markdown' | 'sarif') {
    return fetch(`${BASE}/shipcheck/${encodeURIComponent(reportId)}/export?format=${format}`)
  },
  suppressShipFinding(reportId: string, findingId: string, suppressed: boolean) {
    return request<{ ok: boolean }>(`/shipcheck/${encodeURIComponent(reportId)}/suppress`, {
      method: 'POST',
      body: JSON.stringify({ findingId, suppressed }),
    })
  },
}

// Re-export canonical types from ./types for API consumers.
export type { Job, Graph, GraphNode, GraphEdge }
