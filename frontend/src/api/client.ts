// The only module that talks HTTP. Components and the calculator state never
// call fetch; they go through calculate and getOperations, so tests can mock
// this module as a whole.

export interface OperationInfo {
  op: string
  arity: number
}

/**
 * A failed API call. `code` is the server's stable error code
 * (`division_by_zero`, `invalid_number`, ...) or one of the client's own:
 *
 * - `network`: no usable response (the request failed, or a proxy answered
 *   with something that is not the API's JSON envelope)
 * - `timeout`: no response within {@link TIMEOUT_MS}
 * - `aborted`: the caller's signal aborted the request
 * - `bad_response`: a 2xx response with an unexpected body
 *
 * `message` is for logs only; the UI picks its wording from `code`.
 */
export class ApiError extends Error {
  readonly code: string
  readonly status: number | undefined

  constructor(code: string, message: string, status?: number) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
  }
}

export const TIMEOUT_MS = 10_000

// A number as the API formats it: plain or scientific notation.
const NUMBER = /^-?\d+(\.\d+)?(E[+-]\d+)?$/

/** Evaluates one operation on the server and returns the result. */
export async function calculate(op: string, operands: string[], signal?: AbortSignal): Promise<string> {
  const body = await send(
    '/api/v1/calculate',
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ op, operands }),
    },
    signal,
  )
  if (!isObject(body) || typeof body.result !== 'string' || !NUMBER.test(body.result)) {
    throw new ApiError('bad_response', 'response has no numeric "result"')
  }
  return body.result
}

/** Lists the operations the server supports. */
export async function getOperations(signal?: AbortSignal): Promise<OperationInfo[]> {
  const body = await send('/api/v1/operations', { method: 'GET' }, signal)
  if (!isObject(body) || !Array.isArray(body.operations) || !body.operations.every(isOperationInfo)) {
    throw new ApiError('bad_response', 'response has no "operations" list')
  }
  return body.operations
}

async function send(path: string, init: RequestInit, signal?: AbortSignal): Promise<unknown> {
  // One controller for both the caller's signal and the timeout, so a
  // request can never hang the UI.
  const ctrl = new AbortController()
  let timedOut = false
  const timer = setTimeout(() => {
    timedOut = true
    ctrl.abort()
  }, TIMEOUT_MS)
  const forwardAbort = () => ctrl.abort()
  signal?.addEventListener('abort', forwardAbort)
  if (signal?.aborted) ctrl.abort()

  let res: Response | undefined
  let body: unknown
  try {
    res = await fetch(path, { ...init, signal: ctrl.signal })
    body = await res.json().catch(() => undefined)
  } catch {
    // fetch rejected: network failure or abort, told apart below.
  } finally {
    clearTimeout(timer)
    signal?.removeEventListener('abort', forwardAbort)
  }

  if (signal?.aborted) throw new ApiError('aborted', 'request aborted')
  if (timedOut) throw new ApiError('timeout', `no response within ${TIMEOUT_MS} ms`)
  if (!res) throw new ApiError('network', 'request failed')
  if (res.ok) return body

  const error = isObject(body) && isObject(body.error) ? body.error : undefined
  if (typeof error?.code !== 'string') {
    // Not the API's envelope: a proxy or gateway answered instead.
    throw new ApiError('network', `HTTP ${res.status} without an API error body`, res.status)
  }
  throw new ApiError(error.code, typeof error.message === 'string' ? error.message : error.code, res.status)
}

function isObject(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v)
}

function isOperationInfo(v: unknown): v is OperationInfo {
  return isObject(v) && typeof v.op === 'string' && typeof v.arity === 'number'
}
