import { useCallback, useEffect, useReducer, useState } from 'react'
import { ApiError, calculate, getOperations } from '../api/client'
import { ALL_OPS, availableOps, type KeyDef } from './keys'
import { initialState, reducer, type ServerOp } from './state'

/**
 * Connects the pure reducer to the API: sends the request the state asks
 * for and feeds the answer back. Also loads the server's operation list,
 * which decides which operator keys are enabled.
 */
export function useCalculator() {
  const [state, dispatch] = useReducer(reducer, initialState)
  // Until the list arrives, or if it cannot be loaded, every key the client
  // knows stays enabled: a server that is down is reported by the next
  // calculation, which is clearer than a keypad that is silently disabled.
  const [available, setAvailable] = useState<ReadonlySet<ServerOp>>(ALL_OPS)

  useEffect(() => {
    const ctrl = new AbortController()
    getOperations(ctrl.signal).then(
      (ops) => setAvailable(availableOps(ops)),
      () => {}, // keep ALL_OPS
    )
    return () => ctrl.abort()
  }, [])

  const { request } = state
  useEffect(() => {
    if (!request) return
    const ctrl = new AbortController()
    calculate(request.op, request.operands, ctrl.signal).then(
      (result) => dispatch({ type: 'resolved', id: request.id, result }),
      (err: unknown) => {
        if (ctrl.signal.aborted) return // cleared, or unmounted
        dispatch({ type: 'failed', id: request.id, code: err instanceof ApiError ? err.code : 'internal' })
      },
    )
    // Runs when the request settles or is cleared; aborting a finished
    // fetch is harmless.
    return () => ctrl.abort()
  }, [request])

  const press = useCallback(
    (key: KeyDef) => {
      if (key.requires && !available.has(key.requires)) return
      dispatch(key.action)
    },
    [available],
  )

  return { state, available, press }
}
