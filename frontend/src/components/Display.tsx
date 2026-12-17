import { OPERATORS } from '../calculator/keys'
import { messageFor } from '../calculator/messages'
import type { CalcState } from '../calculator/state'

// Values are shown exactly as typed or as the server sent them, never
// rounded on the client. Instead the font steps down with the length; past
// the last step the value wraps (at most about 42 characters, two lines).
function valueSize(value: string): string {
  const n = value.length
  if (n <= 9) return 'text-6xl'
  if (n <= 12) return 'text-5xl'
  if (n <= 16) return 'text-4xl'
  if (n <= 20) return 'text-3xl'
  return 'text-2xl'
}

// What screen readers hear without moving focus: results and the pending
// operation, not every keystroke (the keys announce themselves).
function announcement(state: CalcState): string {
  if (state.request) return ''
  if (state.mode === 'result') return `Result ${state.entry}`
  if (state.mode === 'operator' && state.acc !== null && state.op !== null) {
    return `${state.acc} ${OPERATORS[state.op].label}`
  }
  return ''
}

export function Display({ state }: { state: CalcState }) {
  const busy = state.request !== null

  return (
    <section
      aria-label="Display"
      aria-busy={busy}
      className="flex min-h-32 flex-1 flex-col justify-end gap-1 px-2 text-right sm:min-h-48 sm:flex-none"
    >
      <div className="flex h-7 items-center justify-end gap-1 text-xl text-neutral-400">
        {busy && (
          <span aria-hidden="true" className="mr-auto animate-appear">
            <span className="block size-4 animate-spin rounded-full border-2 border-neutral-500 border-t-amber-400" />
          </span>
        )}
        {state.acc !== null && state.op !== null && (
          <>
            <span className="min-w-0 truncate">{state.acc}</span>
            <span>{OPERATORS[state.op].symbol}</span>
          </>
        )}
      </div>

      {/* aria-live off: the polite region below announces results instead. */}
      <output
        aria-label="Current value"
        aria-live="off"
        className={`${valueSize(state.entry)} font-light leading-tight tabular-nums break-all text-white`}
      >
        {state.entry}
      </output>

      <p role="alert" className="min-h-5 text-sm text-red-400">
        {state.error && messageFor(state.error)}
      </p>
      <p aria-live="polite" className="sr-only">
        {announcement(state)}
      </p>
    </section>
  )
}
