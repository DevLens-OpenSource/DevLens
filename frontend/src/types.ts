export type JobStatus =
  | 'pending'
  | 'acquiring'
  | 'analysing'
  | 'assembling'
  | 'completed'
  | 'failed'
  | 'cancelled'

export interface SourceRef {
  type: string
  url: string
  localPath?: string
}

export interface JobStep {
  name: string
  status: string
  detail?: string
}

export interface JobError {
  code: string
  message: string
}

export interface JobResult {
  graphId?: string
  reportId?: string
  sourceId?: string
}

export interface Job {
  jobId: string
  status: JobStatus
  progress: number
  source: SourceRef
  createdAt: string
  updatedAt: string
  steps: JobStep[]
  errors?: JobError[]
  result?: JobResult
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
  detail?: Record<string, string>
}

export interface Graph {
  graphId: string
  nodes: GraphNode[]
  edges: GraphEdge[]
}

export interface ApiEnvelope<T> {
  data: T
  meta?: { correlationId?: string; pagination?: { limit: number; count: number; total?: number } }
}

export interface ApiErrorBody {
  code: string
  message: string
  details?: unknown
}

export interface ApiError {
  error: ApiErrorBody
}

export interface Report {
  reportId: string
  format: string
  content: string
}
