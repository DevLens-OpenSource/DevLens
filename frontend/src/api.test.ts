import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { api } from './api'

function mockFetch(status: number, body: unknown) {
  const res = {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
    blob: async () => new Blob(['data']),
    headers: new Headers({ 'content-type': 'application/json' }),
  }
  vi.stubGlobal('fetch', vi.fn(async () => res))
}

describe('api client', () => {
  beforeEach(() => {
    mockFetch(200, { data: { ok: true } })
  })
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('returns data from envelope', async () => {
    const result = await api.createJob({ type: 'github', url: 'https://github.com/x/y' })
    expect(result).toEqual({ ok: true })
  })

  it('throws ApiError with code on error envelope', async () => {
    mockFetch(400, { error: { code: 'BAD_REQUEST', message: 'source.url is required' } })
    await expect(api.createJob({ type: 'github', url: '' })).rejects.toMatchObject({
      name: 'ApiError',
      code: 'BAD_REQUEST',
    })
  })

  it('throws ApiError on network failure', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => {
      throw new Error('offline')
    }))
    await expect(api.getJob('job-1')).rejects.toMatchObject({
      code: 'NETWORK',
    })
  })
})

  it('aiTest posts provider config', async () => {
    mockFetch(200, { data: { ok: true } })
    const result = await api.aiTest({ provider: 'openai', model: 'gpt-4o', apiKey: 'k' })
    expect(result).toEqual({ ok: true })
  })

  it('aiModels returns list', async () => {
    mockFetch(200, { data: { models: ['llama3', 'mistral'] } })
    const result = await api.aiModels('ollama')
    expect(result.models).toContain('llama3')
  })
