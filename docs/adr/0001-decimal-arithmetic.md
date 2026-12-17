# ADR 0001: Decimal arithmetic with `cockroachdb/apd/v3`

## Status

Accepted. Decided in chunk 2 (`internal/calc`); written up on 2026-12-17.

## Context

- Users type decimal numbers, and most of them, like `0.1`, have no exact binary representation. With binary floats `0.1 + 0.2` is `0.30000000000000004`, which is not acceptable for a calculator at a fintech.
- Some results can't be exact in any base: `1 ÷ 3`, `√2`. They need a defined precision and a defined rounding rule, applied the same way by every operation.
- NaN and ±Infinity must never reach the API: JSON has no encoding for them, and they are not meaningful answers. Every way an operation can fail has to become an error the HTTP layer can map to a status code.

## Options considered

Checked against the sources of Go 1.27.5 (`math`, `math/big`), `shopspring/decimal` v1.6.0 and `cockroachdb/apd/v3` v3.2.3.

| Option | Exact decimals | sqrt / pow | Precision & rounding | Verdict |
|---|---|---|---|---|
| `float64` | No (binary) | Yes (`math.Sqrt`, `math.Pow`) | Fixed: 53-bit binary, half-even | Rejected |
| `math/big.Float` | No (binary) | `Sqrt` only | Per value, in bits (`SetPrec`, `SetMode`) | Rejected |
| `math/big.Rat` | Yes | No | None: exact fractions; only `FloatString` rounds, for display | Rejected |
| `shopspring/decimal` | Yes | Yes (`Sqrt`, `Pow`) | Places after the point: global `DivisionPrecision` or per call; half away from zero | Rejected |
| `cockroachdb/apd/v3` | Yes | Yes (`Sqrt`, `Pow`, `Exp`, `Ln`) | Per `Context`: significant digits, rounding mode, exponent limits; condition flags | Chosen |

- **`float64`**: can't represent decimal inputs, and NaN/Inf appear silently.
- **`big.Float`**: more bits, but still binary, so `0.1` is still inexact. It has no `Pow`, and operations that would give NaN panic.
- **`big.Rat`**: exact, but has no square root or powers, so `√2` can't be computed at all. Numerators and denominators grow without limit, and `Quo` panics on a zero divisor.
- **`shopspring/decimal`**: precision is a number of places after the decimal point, not significant digits, so tiny results lose digits and huge ones keep too many. Division and square root round half away from zero. There are no condition flags: division by zero and exponent overflow panic.

## Decision

Use `cockroachdb/apd/v3` with the IEEE 754 decimal128 parameters, set once in a single `apd.Context`:

- **Precision:** 34 significant digits.
- **Rounding:** round-half-even. Ties go to the even digit, so rounding errors don't drift in one direction over many operations. It's also the IEEE 754 default rounding.
- **Exponent range:** adjusted exponent from -6143 to 6144 (decimal128's Emin/Emax).
- **No traps.** Every apd call goes through one `compute` function, which reads the returned condition flags and turns them into the package's sentinel errors (`conditionError`): division by zero, overflow and underflow become `ErrDivisionByZero` and `ErrOutOfRange`. `Inexact` and `Rounded` are expected and are not errors.

## Consequences

Good:
- `0.1 + 0.2` is exactly `0.3`; the only rounding is the documented one, and only when a result can't be exact.
- Precision, rounding and range live in one place, and changing them is a one-line change.
- Failures arrive as flags and errors rather than panics, so the arithmetic never needs `recover`.
- apd implements the General Decimal Arithmetic spec (the one behind Python's `decimal`), so its behaviour is specified rather than ad hoc.

Costs:
- A third-party dependency in the core package, and `*apd.Decimal` appears in the `calc` API.
- apd's style (results written into a pointer, methods on a `Context`, flags to check) is more verbose than value types.
- The spec's answers aren't always a calculator's: `0^0` is NaN with an invalid-operation flag, and `0^-n` is Infinity with **no** flag. `Pow` handles a zero base before calling apd (`0^0 = 1`, `0^-n` is `ErrDivisionByZero`), and `compute` keeps a final non-finite check as a backstop for any case like this that was missed.
