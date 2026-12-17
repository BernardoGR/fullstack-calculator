import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError, calculate, getOperations, TIMEOUT_MS } from './client'

const fetchMock = vi.fn<typeof fetch>()

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
  fetchMock.mockReset()
})

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
}

async function apiError(p: Promise<unknown>): Promise<ApiError> {
  const err = await p.then(
    () => undefined,
    (e: unknown) => e,
  )
  expect(err).toBeInstanceOf(ApiError)
  return err as ApiError
}

describe('calculate', () => {
  it('posts the operation with string operands and returns the result', async () => {
    fetchMock.mockResolvedValue(json(200, { result: '0.3' }))

    await expect(calculate('add', ['0.1', '0.2'])).resolves.toBe('0.3')

    const [url, init] = fetchMock.mock.calls[0]
    expect(url).toBe('/api/v1/calculate')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(init?.body as string)).toEqual({ op: 'add', operands: ['0.1', '0.2'] })
  })

  it('returns results in scientific notation unchanged', async () => {
    fetchMock.mockResolvedValue(json(200, { result: '1.23E+42' }))
    await expect(calculate('mul', ['1', '1'])).resolves.toBe('1.23E+42')
  })

  it("reports the API's error code and status", async () => {
    fetchMock.mockResolvedValue(json(422, { error: { code: 'division_by_zero', message: 'division by zero' } }))

    const err = await apiError(calculate('div', ['1', '0']))
    expect(err).toMatchObject({ code: 'division_by_zero', status: 422, message: 'division by zero' })
  })

  it.each([
    ['no result', {}],
    ['a numeric result', { result: 0.3 }],
    ['a result that is not a number', { result: 'NaN' }],
    ['not an object', ['0.3']],
  ])('rejects a 200 with %s', async (_, body) => {
    fetchMock.mockResolvedValue(json(200, body))
    expect((await apiError(calculate('add', ['1', '2']))).code).toBe('bad_response')
  })

  it('reports a failed request as a network error', async () => {
    fetchMock.mockRejectedValue(new TypeError('Failed to fetch'))
    expect((await apiError(calculate('add', ['1', '2']))).code).toBe('network')
  })

  it.each([
    ['an HTML gateway error', new Response('<h1>502 Bad Gateway</h1>', { status: 502 })],
    ['an empty error', new Response(null, { status: 500 })],
    ['JSON without the envelope', json(503, { status: 'down' })],
  ])('reports %s as a network error', async (_, res) => {
    fetchMock.mockResolvedValue(res)
    expect(await apiError(calculate('add', ['1', '2']))).toMatchObject({ code: 'network', status: res.status })
  })

  it('times out', async () => {
    vi.useFakeTimers()
    fetchMock.mockImplementation(hangUntilAborted)

    const p = apiError(calculate('add', ['1', '2']))
    await vi.advanceTimersByTimeAsync(TIMEOUT_MS)
    expect((await p).code).toBe('timeout')
  })

  it("stops when the caller's signal aborts", async () => {
    fetchMock.mockImplementation(hangUntilAborted)
    const ctrl = new AbortController()

    const p = apiError(calculate('add', ['1', '2'], ctrl.signal))
    ctrl.abort()
    expect((await p).code).toBe('aborted')
  })

  it('does not send when the signal is already aborted', async () => {
    fetchMock.mockImplementation(hangUntilAborted)
    expect((await apiError(calculate('add', ['1', '2'], AbortSignal.abort()))).code).toBe('aborted')
  })
})

describe('getOperations', () => {
  it('returns the list', async () => {
    const ops = [
      { op: 'add', arity: 2 },
      { op: 'sqrt', arity: 1 },
    ]
    fetchMock.mockResolvedValue(json(200, { operations: ops }))

    await expect(getOperations()).resolves.toEqual(ops)
    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/operations')
  })

  it.each([
    ['no list', {}],
    ['a malformed entry', { operations: [{ op: 'add' }] }],
  ])('rejects %s', async (_, body) => {
    fetchMock.mockResolvedValue(json(200, body))
    expect((await apiError(getOperations())).code).toBe('bad_response')
  })
})

// A fetch that never answers, and rejects like the real one when aborted.
function hangUntilAborted(_: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  return new Promise((_, reject) => {
    const signal = init?.signal
    const fail = () => reject(new DOMException('aborted', 'AbortError'))
    if (signal?.aborted) fail()
    signal?.addEventListener('abort', fail)
  })
}
