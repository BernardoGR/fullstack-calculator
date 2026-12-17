// Calculator state as a pure reducer: no React, no fetch, no arithmetic.
//
// An action that needs a result puts a `request` into the state; the caller
// (useCalculator) sends it to the API and dispatches `resolved` or `failed`
// with the request's id. While a request is in flight every input except
// `clear` is ignored. A failed request changes nothing but `error`, so the
// user can retry or fix the operand.

export type BinaryOp = 'add' | 'sub' | 'mul' | 'div' | 'pow'
export type ServerOp = BinaryOp | 'percent' | 'sqrt'

/** Digits an entry may hold: the server's precision. */
export const MAX_DIGITS = 34

/**
 * What the display shows, which decides how the next key behaves:
 * - `typing`: a number the user is typing; digits append, Backspace works
 * - `operator`: an operator was just chosen; the next digit starts the
 *   right operand and another operator replaces this one
 * - `result`: a value from the server; the next digit replaces it
 */
export type Mode = 'typing' | 'operator' | 'result'

interface LastOp {
  op: BinaryOp
  operand: string
}

/** What to do with the result of a request. */
type Then =
  | { kind: 'chain'; next: BinaryOp } // result becomes the left operand of `next`
  | { kind: 'equals'; last: LastOp } // result is final; `=` again repeats `last`
  | { kind: 'replace' } // result replaces the entry (√ and %)

export interface CalcRequest {
  id: number
  op: ServerOp
  operands: string[]
  then: Then
}

export interface CalcState {
  entry: string
  mode: Mode
  acc: string | null
  op: BinaryOp | null
  last: LastOp | null
  request: CalcRequest | null
  /** Error code of the last failed request, cleared by the next key. */
  error: string | null
  nextId: number
}

export type Action =
  | { type: 'digit'; digit: string }
  | { type: 'decimal' }
  | { type: 'negate' }
  | { type: 'backspace' }
  | { type: 'clear' }
  | { type: 'operator'; op: BinaryOp }
  | { type: 'equals' }
  | { type: 'percent' }
  | { type: 'sqrt' }
  | { type: 'resolved'; id: number; result: string }
  | { type: 'failed'; id: number; code: string }

export const initialState: CalcState = {
  entry: '0',
  mode: 'typing',
  acc: null,
  op: null,
  last: null,
  request: null,
  error: null,
  nextId: 1,
}

export function reducer(state: CalcState, action: Action): CalcState {
  switch (action.type) {
    case 'clear':
      // Keep nextId so a late response to a cancelled request cannot match
      // a new one.
      return { ...initialState, nextId: state.nextId }
    case 'resolved':
      return state.request?.id === action.id ? settle(state, state.request.then, action.result) : state
    case 'failed':
      return state.request?.id === action.id ? { ...state, request: null, error: action.code } : state
  }
  if (state.request) return state
  return input(state.error === null ? state : { ...state, error: null }, action)
}

function input(s: CalcState, action: Action): CalcState {
  switch (action.type) {
    case 'digit': {
      if (!/^[0-9]$/.test(action.digit)) return s
      if (s.mode !== 'typing') return { ...s, entry: action.digit, mode: 'typing' }
      if (countDigits(s.entry) >= MAX_DIGITS) return s
      if (s.entry === '0') return { ...s, entry: action.digit }
      if (s.entry === '-0') return { ...s, entry: '-' + action.digit }
      return { ...s, entry: s.entry + action.digit }
    }
    case 'decimal':
      if (s.mode !== 'typing') return { ...s, entry: '0.', mode: 'typing' }
      return s.entry.includes('.') ? s : { ...s, entry: s.entry + '.' }
    case 'negate':
      // Flips the sign of the string; no arithmetic.
      if (s.mode === 'operator') return { ...s, entry: '-0', mode: 'typing' }
      if (s.mode === 'result' && s.entry === '0') return s
      return { ...s, entry: s.entry.startsWith('-') ? s.entry.slice(1) : '-' + s.entry }
    case 'backspace': {
      if (s.mode !== 'typing') return s
      const entry = s.entry.slice(0, -1)
      return { ...s, entry: entry === '' || entry === '-' ? '0' : entry }
    }
    case 'operator': {
      if (s.mode === 'operator') return { ...s, op: action.op }
      if (s.acc !== null && s.op !== null) {
        return send(s, s.op, [s.acc, s.entry], { kind: 'chain', next: action.op })
      }
      const acc = toOperand(s.entry)
      if (acc === null) return { ...s, error: 'invalid_number' }
      return { ...s, acc, entry: acc, op: action.op, mode: 'operator', last: null }
    }
    case 'equals': {
      if (s.acc !== null && s.op !== null) {
        const operand = toOperand(s.entry)
        if (operand === null) return { ...s, error: 'invalid_number' }
        return send(s, s.op, [s.acc, operand], { kind: 'equals', last: { op: s.op, operand } })
      }
      if (s.last) return send(s, s.last.op, [s.entry, s.last.operand], { kind: 'equals', last: s.last })
      return s
    }
    case 'percent': {
      // After + or − it is a percentage of the left operand (200 + 10% → 20);
      // otherwise a percentage of 1, i.e. ÷100 (200 × 10% → 0.1).
      const base = s.acc !== null && (s.op === 'add' || s.op === 'sub') ? s.acc : '1'
      return send(s, 'percent', [base, s.entry], { kind: 'replace' })
    }
    case 'sqrt':
      return send(s, 'sqrt', [s.entry], { kind: 'replace' })
  }
  return s
}

function send(s: CalcState, op: ServerOp, values: string[], then: Then): CalcState {
  const operands: string[] = []
  for (const v of values) {
    const operand = toOperand(v)
    if (operand === null) return { ...s, error: 'invalid_number' }
    operands.push(operand)
  }
  return { ...s, request: { id: s.nextId, op, operands, then }, nextId: s.nextId + 1 }
}

function settle(s: CalcState, then: Then, result: string): CalcState {
  const done = { ...s, request: null, entry: result, mode: 'result' as const }
  switch (then.kind) {
    case 'chain':
      return { ...done, acc: result, op: then.next, mode: 'operator' }
    case 'equals':
      return { ...done, acc: null, op: null, last: then.last }
    case 'replace':
      return done
  }
}

// A number the API accepts: what the keypad can type, or a result the
// server sent back (which may be in scientific notation).
const OPERAND = /^-?\d+(\.\d+)?(E[+-]\d+)?$/

/**
 * Returns the entry as an API operand, without a trailing decimal point
 * ("5." → "5"), or null if it is not a well-formed number.
 */
export function toOperand(entry: string): string | null {
  const v = entry.endsWith('.') ? entry.slice(0, -1) : entry
  return OPERAND.test(v) ? v : null
}

function countDigits(entry: string): number {
  return entry.replace(/\D/g, '').length
}
