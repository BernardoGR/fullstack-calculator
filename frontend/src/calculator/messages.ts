// What the user reads for each error code. The API's `message` text is never
// shown: it is meant for developers and may change, while codes are stable.

const MESSAGES: Record<string, string> = {
  division_by_zero: "Can't divide by zero",
  negative_sqrt: "Can't take the square root of a negative number",
  non_integer_exponent: 'The exponent must be a whole number',
  exponent_out_of_range: 'The exponent must be between −1000 and 1000',
  out_of_range: 'That number is out of range',
  invalid_number: "That isn't a valid number",
  unknown_operation: "That operation isn't available",
  network: "Can't reach the server. Check your connection and try again.",
  timeout: 'The server took too long to answer. Try again.',
}

export const FALLBACK_MESSAGE = 'Something went wrong. Try again.'

/** A friendly message for an API or client error code. */
export function messageFor(code: string): string {
  return Object.hasOwn(MESSAGES, code) ? MESSAGES[code] : FALLBACK_MESSAGE
}
