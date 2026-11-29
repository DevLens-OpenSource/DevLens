import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { CostExplorer } from './CostExplorer'
import type { InfraWiseReport } from '../../types'

const report: InfraWiseReport = {
  reportId: 'infra-1',
  version: '1.0.0',
  irId: 'ir-1',
  generatedAt: '2026-01-01T00:00:00Z',
  resources: [],
  assumptions: { set: false, currency: 'USD' },
  costEstimates: [
    {
      provider: 'aws',
      region: 'us-east-1',
      currency: 'USD',
      monthlyTotal: 45.6,
      items: [
        { resourceId: 'r1', description: 'NAT gateway', quantity: 1, unit: 'gw/month', unitPrice: 32, monthlyCost: 32, isUsageBased: false },
        { resourceId: 'r2', description: 'Elastic IP', quantity: 1, unit: 'eip/month', unitPrice: 3.6, monthlyCost: 3.6, isUsageBased: false },
      ],
      source: 'sample catalog',
      lastUpdated: '2026-01-15',
      disclaimer: 'Sample rates.',
      uncertainty: 'medium',
    },
  ],
}

describe('CostExplorer', () => {
  it('renders itemized cost breakdown', () => {
    render(<CostExplorer report={report} />)
    expect(screen.getAllByText('$45.60').length).toBeGreaterThanOrEqual(1)
    expect(screen.getByText('NAT gateway')).toBeTruthy()
    expect(screen.getByText('Elastic IP')).toBeTruthy()
    expect(screen.getByText(/Disclaimer:/)).toBeTruthy()
  })

  it('shows empty state when no estimate', () => {
    const empty: InfraWiseReport = { ...report, costEstimates: [] }
    render(<CostExplorer report={empty} />)
    expect(screen.getByText('No cost estimate')).toBeTruthy()
  })
})
