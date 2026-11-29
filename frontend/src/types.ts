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
  infraReportId?: string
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

// --- InfraWise types (mirror services/infrawise/domain) ---

export interface InfraEvidence {
  file: string
  lineStart: number
  lineEnd: number
  confidence: string
  method: string
}

export interface InfraResourceLimits {
  requestCpu?: string
  requestMemory?: string
  limitCpu?: string
  limitMemory?: string
}

export interface InfraConfig {
  image?: string
  replicas?: number
  cpu?: string
  memory?: string
  storage?: string
  ports?: string[]
  volumes?: string[]
  networks?: string[]
  envRefs?: string[]
  limits?: InfraResourceLimits
  storageClassName?: string
  serviceType?: string
}

export interface InfraRelationship {
  kind: string
  to: string
}

export interface InfraResource {
  id: string
  kind: string
  subtype?: string
  name?: string
  provider?: string
  region?: string
  namespace?: string
  config: InfraConfig
  relationships?: InfraRelationship[]
  pricingHint?: string
  sourceEvidence?: InfraEvidence[]
  confidence: string
  unsupportedNote?: string
}

export interface WorkloadAssumptions {
  expectedTraffic?: string
  concurrentUsers?: number
  region?: string
  availability?: string
  currency?: string
  set?: boolean
}

export interface CostItem {
  resourceId: string
  description: string
  quantity: number
  unit: string
  unitPrice: number
  monthlyCost: number
  isUsageBased: boolean
}

export interface CostEstimate {
  provider: string
  region?: string
  currency: string
  monthlyTotal: number
  items: CostItem[]
  source: string
  lastUpdated: string
  disclaimer: string
  uncertainty: string
}

export interface Recommendation {
  id: string
  title: string
  description: string
  archetype: string
  suitability: number
  advantages?: string[]
  disadvantages?: string[]
  estimatedCost?: CostEstimate
  tradeOffs?: string[]
  dependsOn?: string[]
  confidence: string
  evidence?: InfraEvidence[]
}

export interface Optimization {
  id: string
  title: string
  category: string
  detected: string
  whyProblematic: string
  evidence?: InfraEvidence[]
  suggestion: string
  expectedImpact: string
  potentialSavings?: number
  tradeOffs?: string[]
  confidence: string
  priority: number
}

export interface InfraWiseReport {
  reportId: string
  version: string
  jobId?: string
  irId: string
  generatedAt: string
  resources: InfraResource[]
  assumptions: WorkloadAssumptions
  recommendations?: Recommendation[]
  costEstimates?: CostEstimate[]
  optimizations?: Optimization[]
  unsupported?: { kind: string; note: string; path?: string; reason: string }[]
  warnings?: string[]
}

