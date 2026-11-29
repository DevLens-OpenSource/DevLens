import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { AISettings } from './AISettings'

vi.mock('../api', () => ({
  api: {
    aiStatus: vi.fn(),
    aiConfigure: vi.fn(),
    aiTest: vi.fn(),
    aiModels: vi.fn(),
  },
  ApiError: class ApiError extends Error {
    constructor(public code: string, message: string) {
      super(message)
    }
  },
}))

import { api } from '../api'

const providerInfo = [
  { name: 'openai', label: 'OpenAI', requiresKey: true, supportsDiscovery: false, requiresBaseUrl: false, modelPlaceholder: 'gpt-4o' },
  { name: 'ollama', label: 'Ollama (local)', requiresKey: false, supportsDiscovery: true, requiresBaseUrl: true, defaultBaseUrl: 'http://localhost:11434', modelPlaceholder: 'llama3' },
  { name: 'azureopenai', label: 'Azure OpenAI', requiresKey: true, supportsDiscovery: false, requiresBaseUrl: true, modelPlaceholder: 'gpt-4o' },
]

async function renderDialog() {
  render(<AISettings open onClose={() => {}} onSaved={() => {}} />)
  // Wait for the async provider list to load.
  await waitFor(() => {
    expect(api.aiStatus).toHaveBeenCalled()
  })
}

beforeEach(() => {
  vi.mocked(api.aiStatus).mockReset()
  vi.mocked(api.aiStatus).mockResolvedValue({
    enabled: false,
    providerInfo,
  } as any)
  vi.mocked(api.aiConfigure).mockResolvedValue({ ok: true } as any)
})

describe('AISettings', () => {
  it('shows all providers with labels', async () => {
    await renderDialog()
    fireEvent.click(screen.getByText('Enable AI integration'))
    const select = screen.getByLabelText('Provider') as HTMLSelectElement
    expect(select.options.length).toBe(4) // placeholder + 3 providers
    expect(select.options[1].textContent).toBe('OpenAI')
    expect(select.options[2].textContent).toBe('Ollama (local)')
    expect(select.options[3].textContent).toBe('Azure OpenAI')
  })

  it('shows base URL field for ollama with default', async () => {
    await renderDialog()
    fireEvent.click(screen.getByText('Enable AI integration'))
    fireEvent.change(screen.getByLabelText('Provider'), { target: { value: 'ollama' } })
    const urlInput = screen.getByLabelText('Base URL (local endpoint)') as HTMLInputElement
    expect(urlInput.value).toBe('http://localhost:11434')
    // No key field for ollama.
    expect(screen.queryByLabelText('API key')).toBeNull()
  })

  it('shows deployment and api version for azure', async () => {
    await renderDialog()
    fireEvent.click(screen.getByText('Enable AI integration'))
    fireEvent.change(screen.getByLabelText('Provider'), { target: { value: 'azureopenai' } })
    expect(screen.getByLabelText('Deployment name')).toBeTruthy()
    expect(screen.getByLabelText('API version')).toBeTruthy()
    expect(screen.getByLabelText('API key')).toBeTruthy()
  })

  it('requires a key for openai before save', async () => {
    await renderDialog()
    fireEvent.click(screen.getByText('Enable AI integration'))
    fireEvent.change(screen.getByLabelText('Provider'), { target: { value: 'openai' } })
    const save = screen.getByText('save') as HTMLButtonElement
    expect(save.disabled).toBe(true)
    fireEvent.change(screen.getByLabelText('API key'), { target: { value: 'sk-test' } })
    expect(screen.getByText('save').hasAttribute('disabled')).toBe(false)
  })
})
