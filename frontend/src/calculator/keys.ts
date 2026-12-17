// The keypad: every key's symbol, accessible name, action and keyboard
// shortcuts, in layout order. The layout lives here, on the client; the
// server's operation list only decides which operator keys are enabled.

import type { OperationInfo } from '../api/client'
import type { Action, BinaryOp, ServerOp } from './state'

export type KeyKind = 'digit' | 'function' | 'operator' | 'equals'

export interface KeyDef {
  id: string
  /** What the key shows. */
  symbol: string
  /** Accessible name, when the symbol alone would be read badly. */
  label?: string
  kind: KeyKind
  action: Action
  /** The server operation the key needs; disabled if the server lacks it. */
  requires?: ServerOp
  /** `KeyboardEvent.key` values that press this key. */
  keys?: string[]
  span?: 'wide' | 'tall'
}

/** Operations the client knows how to use, with the arity it expects. */
export const SERVER_OPS: Record<ServerOp, number> = {
  add: 2,
  sub: 2,
  mul: 2,
  div: 2,
  pow: 2,
  percent: 2,
  sqrt: 1,
}

export const ALL_OPS: ReadonlySet<ServerOp> = new Set(Object.keys(SERVER_OPS) as ServerOp[])

/** Symbol and spoken name of each binary operator, for the display. */
export const OPERATORS: Record<BinaryOp, { symbol: string; label: string }> = {
  add: { symbol: '+', label: 'plus' },
  sub: { symbol: '−', label: 'minus' },
  mul: { symbol: '×', label: 'times' },
  div: { symbol: '÷', label: 'divided by' },
  pow: { symbol: '^', label: 'to the power of' },
}

/**
 * The operations from the server's list that the client can use: known to
 * the client, with the arity the client expects.
 */
export function availableOps(listed: OperationInfo[]): ReadonlySet<ServerOp> {
  return new Set(
    listed
      .filter((o): o is { op: ServerOp; arity: number } => Object.hasOwn(SERVER_OPS, o.op))
      .filter((o) => SERVER_OPS[o.op] === o.arity)
      .map((o) => o.op),
  )
}

function digit(d: string): KeyDef {
  return { id: d, symbol: d, kind: 'digit', action: { type: 'digit', digit: d }, keys: [d] }
}

function operator(op: BinaryOp, keys: string[]): KeyDef {
  const { symbol, label } = OPERATORS[op]
  return { id: op, symbol, label, kind: 'operator', action: { type: 'operator', op }, requires: op, keys }
}

// 4 columns, 6 rows; `=` spans the last two rows and `0` two columns.
export const KEYPAD: KeyDef[] = [
  { id: 'clear', symbol: 'AC', label: 'all clear', kind: 'function', action: { type: 'clear' }, keys: ['Escape'] },
  { id: 'backspace', symbol: '⌫', label: 'backspace', kind: 'function', action: { type: 'backspace' }, keys: ['Backspace'] },
  { id: 'percent', symbol: '%', label: 'percent', kind: 'function', action: { type: 'percent' }, requires: 'percent', keys: ['%'] },
  operator('div', ['/']),

  { id: 'sqrt', symbol: '√', label: 'square root', kind: 'function', action: { type: 'sqrt' }, requires: 'sqrt' },
  { ...operator('pow', ['^']), symbol: 'xʸ', label: 'power', kind: 'function' },
  { id: 'negate', symbol: '±', label: 'change sign', kind: 'function', action: { type: 'negate' } },
  operator('mul', ['*']),

  digit('7'), digit('8'), digit('9'),
  operator('sub', ['-']),

  digit('4'), digit('5'), digit('6'),
  operator('add', ['+']),

  digit('1'), digit('2'), digit('3'),
  { id: 'equals', symbol: '=', label: 'equals', kind: 'equals', action: { type: 'equals' }, keys: ['Enter', '='], span: 'tall' },

  { ...digit('0'), span: 'wide' },
  { id: 'decimal', symbol: '.', label: 'decimal point', kind: 'digit', action: { type: 'decimal' }, keys: ['.', ','] },
]

/** Keypad keys by `KeyboardEvent.key`. */
export const KEY_BY_KEYBOARD: ReadonlyMap<string, KeyDef> = new Map(
  KEYPAD.flatMap((k) => (k.keys ?? []).map((key) => [key, k] as const)),
)
