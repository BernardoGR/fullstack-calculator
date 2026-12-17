import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError, calculate, getOperations } from './api/client'
import App from './App'

vi.mock('./api/client', async (importOriginal) => ({
  ...(await importOriginal<typeof import('./api/client')>()),
  calculate: vi.fn(),
  getOperations: vi.fn(),
}))

const calculateMock = vi.mocked(calculate)
const getOperationsMock = vi.mocked(getOperations)

const ALL = [
  { op: 'add', arity: 2 },
  { op: 'sub', arity: 2 },
  { op: 'mul', arity: 2 },
  { op: 'div', arity: 2 },
  { op: 'pow', arity: 2 },
  { op: 'percent', arity: 2 },
  { op: 'sqrt', arity: 1 },
]

// Small integer arithmetic standing in for the server.
async function fakeCalculate(op: string, operands: string[]): Promise<string> {
  const [a, b] = operands.map(Number)
  switch (op) {
    case 'add': return String(a + b)
    case 'sub': return String(a - b)
    case 'mul': return String(a * b)
    case 'div': return String(a / b)
    case 'percent': return String((a * b) / 100)
    case 'sqrt': return String(Math.sqrt(a))
  }
  throw new ApiError('unknown_operation', op, 400)
}

function deferred<T>() {
  let resolve!: (v: T) => void
  let reject!: (e: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

beforeEach(() => {
  calculateMock.mockReset().mockImplementation(fakeCalculate)
  getOperationsMock.mockReset().mockResolvedValue(ALL)
})

function setup() {
  const user = userEvent.setup()
  render(<App />)
  return { user }
}

const value = () => screen.getByRole('status', { name: 'Current value' })
const display = () => screen.getByRole('region', { name: 'Display' })
const alert = () => screen.getByRole('alert')
const key = (name: string) => screen.getByRole('button', { name })

async function click(user: ReturnType<typeof userEvent.setup>, ...names: string[]) {
  for (const name of names) await user.click(key(name))
}

describe('calculator', () => {
  it('chains operations left to right, without precedence', async () => {
    const { user } = setup()

    await click(user, '2', 'plus', '3', 'times')
    await waitFor(() => expect(value()).toHaveTextContent('5'))
    expect(display()).toHaveTextContent('5×')

    await click(user, '4', 'equals')
    await waitFor(() => expect(value()).toHaveTextContent('20'))

    expect(calculateMock.mock.calls.map(([op, operands]) => [op, operands])).toEqual([
      ['add', ['2', '3']],
      ['mul', ['5', '4']],
    ])
  })

  it('repeats the last operation on =', async () => {
    const { user } = setup()
    await click(user, '2', 'plus', '3', 'equals')
    await waitFor(() => expect(value()).toHaveTextContent('5'))
    await click(user, 'equals')
    await waitFor(() => expect(value()).toHaveTextContent('8'))
  })

  it('works from the keyboard', async () => {
    const { user } = setup()

    await user.keyboard('12.55{Backspace}*2{Enter}')
    await waitFor(() => expect(value()).toHaveTextContent('25'))
    expect(calculateMock).toHaveBeenCalledWith('mul', ['12.5', '2'], expect.any(AbortSignal))

    await user.keyboard('{Escape}')
    expect(value()).toHaveTextContent(/^0$/)
  })

  it('leaves browser shortcuts and other keys alone', async () => {
    const { user } = setup()
    await user.keyboard('{Control>}5{/Control}{Meta>}1{/Meta}q')
    expect(value()).toHaveTextContent(/^0$/)
  })

  it('does not click a focused key when Enter is pressed', async () => {
    const { user } = setup()
    await click(user, '7') // focus stays on the "7" key
    await user.keyboard('{Enter}')
    expect(value()).toHaveTextContent(/^7$/)
  })

  it('takes a percentage of the left operand after plus', async () => {
    const { user } = setup()
    await click(user, '2', '0', '0', 'plus', '1', '0', 'percent')
    await waitFor(() => expect(value()).toHaveTextContent(/^20$/))
    await click(user, 'equals')
    await waitFor(() => expect(value()).toHaveTextContent('220'))
  })

  it('applies square root to the current value and changes sign', async () => {
    const { user } = setup()
    await click(user, '9', 'plus', '1', '6', 'square root')
    await waitFor(() => expect(value()).toHaveTextContent(/^4$/))
    await click(user, 'change sign', 'equals')
    await waitFor(() => expect(value()).toHaveTextContent(/^5$/))
    expect(calculateMock).toHaveBeenLastCalledWith('add', ['9', '-4'], expect.any(AbortSignal))
  })

  it('shows long results in full', async () => {
    const long = '1.234567890123456789012345678901234E+40'
    calculateMock.mockResolvedValue(long)
    const { user } = setup()
    await click(user, '2', 'power', '9', 'equals')
    await waitFor(() => expect(value()).toHaveTextContent(long))
  })

  it('announces results to screen readers', async () => {
    const { user } = setup()
    await click(user, '2', 'plus')
    expect(screen.getByText('2 plus')).toBeInTheDocument()
    await click(user, '3', 'equals')
    expect(await screen.findByText('Result 5')).toBeInTheDocument()
  })
})

describe('errors', () => {
  it('explains an arithmetic error and keeps the operands', async () => {
    calculateMock.mockRejectedValueOnce(new ApiError('division_by_zero', 'division by zero', 422))
    const { user } = setup()

    await click(user, '5', 'divided by', '0', 'equals')
    await waitFor(() => expect(alert()).toHaveTextContent("Can't divide by zero"))
    expect(display()).toHaveTextContent('5÷')

    await click(user, 'backspace', '2', 'equals')
    await waitFor(() => expect(value()).toHaveTextContent('2.5'))
    expect(alert()).toBeEmptyDOMElement()
  })

  it('recovers from a network failure on retry', async () => {
    calculateMock.mockRejectedValueOnce(new ApiError('network', 'request failed'))
    const { user } = setup()

    await click(user, '2', 'plus', '3', 'equals')
    await waitFor(() => expect(alert()).toHaveTextContent("Can't reach the server"))
    expect(value()).toHaveTextContent(/^3$/)

    await click(user, 'equals')
    await waitFor(() => expect(value()).toHaveTextContent(/^5$/))
    expect(alert()).toBeEmptyDOMElement()
  })

  it('shows a generic message for an unexpected failure', async () => {
    calculateMock.mockRejectedValueOnce(new Error('boom'))
    const { user } = setup()
    await click(user, '4', 'square root')
    await waitFor(() => expect(alert()).toHaveTextContent('Something went wrong'))
  })
})

describe('while a request is in flight', () => {
  it('is busy and ignores input until the result arrives', async () => {
    const pending = deferred<string>()
    calculateMock.mockReturnValueOnce(pending.promise)
    const { user } = setup()

    await click(user, '2', 'plus', '3', 'equals')
    expect(display()).toHaveAttribute('aria-busy', 'true')
    await click(user, '9')
    await user.keyboard('1')

    pending.resolve('5')
    await waitFor(() => expect(display()).toHaveAttribute('aria-busy', 'false'))
    expect(value()).toHaveTextContent(/^5$/)
  })

  it('cancels on AC and ignores the late answer', async () => {
    const pending = deferred<string>()
    calculateMock.mockReturnValueOnce(pending.promise)
    const { user } = setup()

    await click(user, '2', 'plus', '3', 'equals')
    await click(user, 'all clear')
    expect(display()).toHaveAttribute('aria-busy', 'false')
    expect(calculateMock.mock.calls[0][2]?.aborted).toBe(true)

    pending.resolve('5')
    await click(user, '7')
    expect(value()).toHaveTextContent(/^7$/)
  })
})

describe('available operations', () => {
  it('disables keys the server does not offer', async () => {
    getOperationsMock.mockResolvedValue(ALL.filter((o) => o.op !== 'pow' && o.op !== 'sqrt'))
    const { user } = setup()

    await waitFor(() => expect(key('power')).toBeDisabled())
    expect(key('square root')).toBeDisabled()
    expect(key('plus')).toBeEnabled()

    await user.keyboard('2^')
    expect(display()).not.toHaveTextContent('^')
  })

  it('keeps every key enabled if the list cannot be loaded', async () => {
    getOperationsMock.mockRejectedValue(new ApiError('network', 'request failed'))
    setup()
    await waitFor(() => expect(getOperationsMock).toHaveBeenCalled())
    for (const button of within(screen.getByRole('group', { name: 'Keypad' })).getAllByRole('button')) {
      expect(button).toBeEnabled()
    }
  })
})
