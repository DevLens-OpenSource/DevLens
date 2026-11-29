import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { RepoOverview } from './RepoOverview'
import type { Graph, Job } from '../api'

const graph: Graph = {
  graphId: 'g1',
  nodes: [
    { id: 'root:repo', type: 'repository', label: 'flask', meta: { url: 'https://github.com/pallets/flask' } },
    { id: 'py:app', type: 'module', label: 'app.py', meta: { language: 'Python', path: 'src/app.py' } },
    { id: 'py:app:class:Flask', type: 'package', label: 'Flask', meta: { language: 'Python', path: 'src/app.py' } },
  ],
  edges: [],
}

const job: Job = {
  jobId: 'job-1',
  status: 'completed',
  progress: 1,
  source: { type: 'github', url: 'https://github.com/pallets/flask' },
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
  steps: [],
  result: { graphId: 'g1', reportId: 'r1', sourceId: 's1' },
}

describe('RepoOverview', () => {
  it('renders repository name, url, and stats', () => {
    render(<RepoOverview graph={graph} job={job} />)
    expect(screen.getByText('flask')).toBeTruthy()
    expect(screen.getByText('https://github.com/pallets/flask')).toBeTruthy()
    expect(screen.getByText('3')).toBeTruthy() // nodes
    expect(screen.getByText('Python')).toBeTruthy() // language
  })
})
