import { KEYPAD, type KeyDef, type KeyKind } from '../calculator/keys'
import type { ServerOp } from '../calculator/state'

const KIND_STYLE: Record<KeyKind, string> = {
  digit: 'bg-neutral-800 text-white hover:bg-neutral-700',
  function: 'bg-neutral-600 text-white hover:bg-neutral-500',
  operator: 'bg-amber-500 text-neutral-950 hover:bg-amber-400',
  equals: 'bg-amber-500 text-neutral-950 hover:bg-amber-400',
}

const SPAN_STYLE = { wide: 'col-span-2', tall: 'row-span-2' } as const

interface Props {
  available: ReadonlySet<ServerOp>
  onPress: (key: KeyDef) => void
}

export function Keypad({ available, onPress }: Props) {
  return (
    <div role="group" aria-label="Keypad" className="grid grid-cols-4 auto-rows-[4rem] gap-3">
      {KEYPAD.map((key) => (
        <button
          key={key.id}
          type="button"
          aria-label={key.label}
          // A key whose operation the server does not offer stays in place,
          // so the grid never shifts.
          disabled={key.requires !== undefined && !available.has(key.requires)}
          onClick={() => onPress(key)}
          className={[
            'rounded-2xl text-2xl font-medium select-none touch-manipulation transition',
            'active:brightness-125 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-amber-300',
            'disabled:cursor-not-allowed disabled:opacity-30',
            KIND_STYLE[key.kind],
            key.span ? SPAN_STYLE[key.span] : '',
          ].join(' ')}
        >
          {key.symbol}
        </button>
      ))}
    </div>
  )
}
