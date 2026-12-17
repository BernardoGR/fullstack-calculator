import { useEffect } from 'react'
import { KEY_BY_KEYBOARD } from './calculator/keys'
import { useCalculator } from './calculator/useCalculator'
import { Display } from './components/Display'
import { Keypad } from './components/Keypad'

function App() {
  const { state, available, press } = useCalculator()

  // The keyboard works wherever focus is, as on a desktop calculator.
  useEffect(() => {
    function onKeyDown(e: KeyboardEvent) {
      if (e.ctrlKey || e.metaKey || e.altKey) return // leave browser shortcuts alone
      const key = KEY_BY_KEYBOARD.get(e.key)
      if (!key) return
      // Also stops Enter from clicking a focused button on top of "=", and
      // "/" from opening Firefox's quick find.
      e.preventDefault()
      press(key)
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [press])

  return (
    <main className="flex min-h-dvh justify-center bg-black text-white sm:items-center sm:bg-neutral-950">
      <div className="flex min-h-dvh w-full max-w-sm flex-col gap-4 p-4 pb-6 sm:min-h-0 sm:rounded-3xl sm:bg-black sm:p-6 sm:shadow-2xl sm:ring-1 sm:ring-neutral-800">
        <h1 className="sr-only">Calculator</h1>
        <Display state={state} />
        <Keypad available={available} onPress={press} />
      </div>
    </main>
  )
}

export default App
