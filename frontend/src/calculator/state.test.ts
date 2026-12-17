import { describe, expect, it } from 'vitest'
import { type Action, type CalcState, initialState, MAX_DIGITS, reducer, toOperand } from './state'

// A stand-in for the server, so sequences can be written end to end. Small
// integers only: the real arithmetic is the backend's, tested there.
function fakeServer(op: string, [a, b]: number[]): string {
  switch (op) {
    case 'add': return String(a + b)
    case 'sub': return String(a - b)
    case 'mul': return String(a * b)
    case 'div':
      if (b === 0) throw new Error('division_by_zero')
      return String(a / b)
    case 'pow': return String(a ** b)
    case 'percent': return String((a * b) / 100)
    case 'sqrt':
      if (a < 0) throw new Error('negative_sqrt')
      return String(Math.sqrt(a))
  }
  throw new Error('unknown_operation')
}

const TOKENS: Record<string, Action> = {
  '+': { type: 'operator', op: 'add' },
  '-': { type: 'operator', op: 'sub' },
  '*': { type: 'operator', op: 'mul' },
  '/': { type: 'operator', op: 'div' },
  '^': { type: 'operator', op: 'pow' },
  '%': { type: 'percent' },
  '=': { type: 'equals' },
  sqrt: { type: 'sqrt' },
  neg: { type: 'negate' },
  bs: { type: 'backspace' },
  ac: { type: 'clear' },
}

// Presses the space-separated keys ("12.5 + 3 =") and answers every request
// with fakeServer. Returns the final state and the requests, as "add 2 3".
function run(keys: string, from: CalcState = initialState) {
  const requests: string[] = []
  let s = from
  for (const token of keys.split(' ').filter(Boolean)) {
    const actions: Action[] =
      token in TOKENS
        ? [TOKENS[token]]
        : [...token].map((c): Action => (c === '.' ? { type: 'decimal' } : { type: 'digit', digit: c }))
    for (const action of actions) {
      s = reducer(s, action)
      if (s.request) {
        const { id, op, operands } = s.request
        requests.push([op, ...operands].join(' '))
        try {
          s = reducer(s, { type: 'resolved', id, result: fakeServer(op, operands.map(Number)) })
        } catch (e) {
          s = reducer(s, { type: 'failed', id, code: (e as Error).message })
        }
      }
    }
  }
  return { s, requests }
}

describe('entry', () => {
  it.each([
    ['', '0'],
    ['7', '7'],
    ['007', '7'],
    ['12.50', '12.50'],
    ['1.2.3', '1.23'],
    ['.5', '0.5'],
    ['0.', '0.'],
    ['12 bs', '1'],
    ['1 bs', '0'],
    ['1 bs bs', '0'],
    ['12.5 bs bs', '12'],
    ['5 neg', '-5'],
    ['5 neg neg', '5'],
    ['neg 5', '-5'],
    ['5 neg bs', '0'],
    ['neg bs', '0'],
  ])('%j shows %j', (keys, want) => {
    expect(run(keys).s.entry).toBe(want)
  })

  it(`stops at ${MAX_DIGITS} digits`, () => {
    const long = '1'.repeat(MAX_DIGITS)
    expect(run(long + '9').s.entry).toBe(long)
    expect(run('0.' + '1'.repeat(MAX_DIGITS)).s.entry).toBe('0.' + '1'.repeat(MAX_DIGITS - 1))
  })

  it('ignores anything that is not a digit', () => {
    expect(reducer(initialState, { type: 'digit', digit: 'x' })).toBe(initialState)
  })
})

describe('chaining and equals', () => {
  it.each([
    // keys, display, requests sent
    ['2 + 3 =', '5', ['add 2 3']],
    ['0.1 + 0.2 =', '0.30000000000000004', ['add 0.1 0.2']], // fakeServer is float; the API is not
    ['5 + 3 * 2 =', '16', ['add 5 3', 'mul 8 2']], // no precedence
    ['5 + 3 *', '8', ['add 5 3']], // chained result shown at once
    ['5 + * - 2 =', '3', ['sub 5 2']], // last operator wins, nothing sent
    ['2 + 3 = = =', '11', ['add 2 3', 'add 5 3', 'add 8 3']], // = repeats
    ['100 / 2 = =', '25', ['div 100 2', 'div 50 2']],
    ['5 + =', '10', ['add 5 5']], // right operand defaults to the shown value
    ['2 + 3 = * 4 =', '20', ['add 2 3', 'mul 5 4']], // result continues
    ['2 + 3 = 7 =', '10', ['add 2 3', 'add 7 3']], // = repeats on a new number
    ['2 + 3 = 7 + 1 =', '8', ['add 2 3', 'add 7 1']], // a digit starts over
    ['2 ^ 10 =', '1024', ['pow 2 10']],
    ['7 =', '7', []],
    ['5. + 1 =', '6', ['add 5 1']], // trailing point dropped
    ['5 + 3 neg =', '2', ['add 5 -3']],
    ['5 + neg 3 =', '2', ['add 5 -3']],
    ['2 + 3 = neg', '-5', ['add 2 3']],
    ['2 + 3 = bs', '5', ['add 2 3']], // results are not edited
  ])('%j shows %j', (keys, want, requests) => {
    const r = run(keys)
    expect(r.s.entry).toBe(want)
    expect(r.requests).toEqual(requests)
  })

  it('shows the pending operation', () => {
    const { s } = run('12 +')
    expect(s).toMatchObject({ acc: '12', op: 'add', entry: '12', mode: 'operator' })
  })
})

describe('square root and percent', () => {
  it.each([
    ['16 sqrt', '4', ['sqrt 16']],
    ['9 + 16 sqrt =', '13', ['sqrt 16', 'add 9 4']],
    ['9 + 16 sqrt +', '13', ['sqrt 16', 'add 9 4']], // a √ result is an operand
    ['2 + 7 = sqrt', '3', ['add 2 7', 'sqrt 9']],
    ['200 + 10 % =', '220', ['percent 200 10', 'add 200 20']],
    ['200 - 10 % =', '180', ['percent 200 10', 'sub 200 20']],
    ['200 * 10 % =', '20', ['percent 1 10', 'mul 200 0.1']],
    ['200 / 10 % =', '2000', ['percent 1 10', 'div 200 0.1']],
    ['50 %', '0.5', ['percent 1 50']],
    ['200 + 10 %', '20', ['percent 200 10']],
  ])('%j shows %j', (keys, want, requests) => {
    const r = run(keys)
    expect(r.s.entry).toBe(want)
    expect(r.requests).toEqual(requests)
  })
})

describe('clear', () => {
  it('resets everything', () => {
    const { s } = run('2 + 3 = 4 * 5 ac')
    expect(s).toEqual({ ...initialState, nextId: s.nextId })
  })
})

describe('requests', () => {
  it('ignores input while a request is in flight, except clear', () => {
    const pending = reducer(run('2 + 3').s, { type: 'equals' })
    expect(pending.request).toMatchObject({ op: 'add', operands: ['2', '3'] })
    for (const action of [{ type: 'digit', digit: '1' }, { type: 'equals' }, { type: 'backspace' }] as Action[]) {
      expect(reducer(pending, action)).toBe(pending)
    }
    expect(reducer(pending, { type: 'clear' }).request).toBeNull()
  })

  it('ignores a response to a cancelled request', () => {
    const pending = reducer(run('2 + 3').s, { type: 'equals' })
    const id = pending.request!.id
    const cleared = reducer(pending, { type: 'clear' })
    expect(reducer(cleared, { type: 'resolved', id, result: '5' })).toBe(cleared)
    expect(reducer(cleared, { type: 'failed', id, code: 'network' })).toBe(cleared)

    // A new request after clear gets a new id, so the old response still misses.
    const next = reducer(run('1 + 1', cleared).s, { type: 'equals' })
    expect(next.request!.id).not.toBe(id)
    expect(reducer(next, { type: 'resolved', id, result: '5' })).toBe(next)
  })

  it('keeps the state when a request fails, so = retries', () => {
    const before = run('2 + 3').s
    const pending = reducer(before, { type: 'equals' })
    const failed = reducer(pending, { type: 'failed', id: pending.request!.id, code: 'network' })
    expect(failed).toEqual({ ...before, error: 'network', nextId: pending.nextId })

    const retry = run('=', failed)
    expect(retry.requests).toEqual(['add 2 3'])
    expect(retry.s).toMatchObject({ entry: '5', error: null })
  })

  it('lets the user fix the operand after an arithmetic error', () => {
    const failed = run('5 / 0 =')
    expect(failed.s).toMatchObject({ entry: '0', acc: '5', op: 'div', error: 'division_by_zero' })

    const fixed = run('2 =', failed.s)
    expect(fixed.s).toMatchObject({ entry: '2.5', error: null })
  })

  it('clears the error on the next key', () => {
    const { s } = run('9 neg sqrt')
    expect(s.error).toBe('negative_sqrt')
    expect(run('bs', s).s.error).toBeNull()
  })

  it('does not send an operand that is not a number', () => {
    const bad: CalcState = { ...initialState, entry: 'abc', mode: 'result' }
    expect(run('sqrt', bad)).toMatchObject({ requests: [], s: { error: 'invalid_number' } })
    expect(run('+', bad)).toMatchObject({ requests: [], s: { error: 'invalid_number' } })
    expect(run('=', { ...bad, acc: '1', op: 'add' })).toMatchObject({ requests: [], s: { error: 'invalid_number' } })
  })
})

describe('toOperand', () => {
  it.each([
    ['5', '5'],
    ['-5', '-5'],
    ['5.', '5'],
    ['0.25', '0.25'],
    ['-0', '-0'],
    ['1.5E+40', '1.5E+40'],
    ['1E-7', '1E-7'],
    ['', null],
    ['.', null],
    ['-', null],
    ['1e5', null],
    ['NaN', null],
    ['Infinity', null],
    ['1,5', null],
  ])('%j → %j', (entry, want) => {
    expect(toOperand(entry)).toBe(want)
  })
})
