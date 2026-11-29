import { describe, it, expect } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { NodeListView } from './NodeListView'
import type { Graph } from '../api'

const graph: Graph = {
  graphId: 'g1',
  nodes: [
    { id: 'py:app', type: 'module', label: 'app.py', meta: { language: 'Python', path: 'src/app.py' } },
    { id: 'py:app:class:Flask', type: 'package', label: 'Flask', meta: { language: 'Python', path: 'src/app.py' } },
    { id: 'py:app:route:/', type: 'endpoint', label: 'GET /', meta: { handler: 'src/app.py' } },
    { id: 'root:repo', type: 'repository', label: 'repo', meta: {} },
  ],
  edges: [],
}

describe('NodeListView component', () => {
  it('filters to component types', () => {
    render(<NodeListView graph={graph} kind="component" />)
    expect(screen.getByText('app.py')).toBeTruthy()
    expect(screen.getByText('Flask')).toBeTruthy()
    // endpoint should not appear in component list
    expect(screen.queryByText('GET /')).toBeNull()
  })

  it('filters to api types', () => {
    render(<NodeListView graph={graph} kind="api" />)
    expect(screen.getByText('GET /')).toBeTruthy()
    expect(screen.queryByText('app.py')).toBeNull()
  })

  it('shows empty state when nothing matches', () => {
    render(<NodeListView graph={graph} kind="data" />)
    expect(screen.getByText(/No database or messaging integrations/)).toBeTruthy()
  })

  it('searches by label', () => {
    render(<NodeListView graph={graph} kind="component" />)
    const input = screen.getByPlaceholderText('Search components…')
    fireEvent.change(input, { target: { value: 'flask' } })
    expect(screen.getByText('Flask')).toBeTruthy()
    expect(screen.queryByText('app.py')).toBeNull()
  })
})
