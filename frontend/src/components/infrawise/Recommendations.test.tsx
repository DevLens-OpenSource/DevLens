import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { Recommendations } from './Recommendations'
import { OptimizationCenter } from './OptimizationCenter'
import type { InfraWiseReport } from '../../types'

const report: InfraWiseReport = {
  reportId: 'infra-1',
  version: '1.0.0',
  irId: 'ir-1',
  generatedAt: '2026-01-01T00:00:00Z',
  resources: [],
  assumptions: { set: false },
  recommendations: [
    {
      id: 'alt-vm',
      title: 'Single VM or managed container service',
      description: 'Run on one VM.',
      archetype: 'vm',
      suitability: 70,
      advantages: ['Low complexity'],
      disadvantages: ['Single point of failure'],
      confidence: 'high',
    },
  ],
  optimizations: [
    {
      id: 'opt-1',
      title: 'Resource may be over-provisioned',
      category: 'over-provisioning',
      detected: 'Large CPU allocation.',
      whyProblematic: 'Paying for unused capacity.',
      suggestion: 'Right-size the instance.',
      expectedImpact: 'Lower compute cost.',
      confidence: 'medium',
      priority: 1,
    },
  ],
}

describe('Recommendations', () => {
  it('renders recommendation titles and archetypes', () => {
    render(<Recommendations report={report} />)
    expect(screen.getByText('Single VM or managed container service')).toBeTruthy()
    expect(screen.getAllByText(/managed service/).length).toBeGreaterThanOrEqual(1)
  })
})

describe('OptimizationCenter', () => {
  it('renders optimization titles', () => {
    render(<OptimizationCenter report={report} />)
    expect(screen.getByText('Resource may be over-provisioned')).toBeTruthy()
  })

  it('shows empty state when no optimizations', () => {
    const empty: InfraWiseReport = { ...report, optimizations: [] }
    render(<OptimizationCenter report={empty} />)
    expect(screen.getByText('No optimization opportunities detected.')).toBeTruthy()
  })
})
