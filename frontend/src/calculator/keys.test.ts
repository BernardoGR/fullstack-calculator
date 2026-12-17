import { describe, expect, it } from 'vitest'
import { availableOps, KEY_BY_KEYBOARD, KEYPAD } from './keys'
import { messageFor, FALLBACK_MESSAGE } from './messages'

describe('availableOps', () => {
  it('keeps operations the client knows, with the arity it expects', () => {
    const ops = availableOps([
      { op: 'add', arity: 2 },
      { op: 'sqrt', arity: 1 },
      { op: 'mul', arity: 3 }, // arity changed on the server
      { op: 'log', arity: 1 }, // unknown to the client
      { op: 'toString', arity: 2 }, // not an own key
    ])
    expect([...ops].sort()).toEqual(['add', 'sqrt'])
  })
})

describe('keypad', () => {
  it('has unique ids and keyboard shortcuts', () => {
    const ids = KEYPAD.map((k) => k.id)
    expect(new Set(ids).size).toBe(ids.length)
    const shortcuts = KEYPAD.flatMap((k) => k.keys ?? [])
    expect(new Set(shortcuts).size).toBe(shortcuts.length)
    expect(KEY_BY_KEYBOARD.size).toBe(shortcuts.length)
  })

  it('names every key that is not a digit', () => {
    for (const k of KEYPAD) {
      if (!/^[0-9]$/.test(k.symbol)) expect(k.label, k.id).toBeTruthy()
    }
  })
})

describe('messageFor', () => {
  it('maps known codes and falls back for the rest', () => {
    expect(messageFor('division_by_zero')).toBe("Can't divide by zero")
    expect(messageFor('internal')).toBe(FALLBACK_MESSAGE)
    expect(messageFor('constructor')).toBe(FALLBACK_MESSAGE)
  })
})
