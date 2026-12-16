// Global test setup: adds jest-dom matchers (toBeInTheDocument, ...) to
// Vitest's expect and unmounts rendered trees after each test.
import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach } from 'vitest'

afterEach(() => {
  cleanup()
})
