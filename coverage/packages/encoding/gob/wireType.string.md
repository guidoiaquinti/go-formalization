# Independent review of `encoding/gob.wireType.string`

**Verdict: FAITHFUL**

The pinned method returns the stored name from the first non-nil descriptor in array, slice, struct, map, Gob encoder, binary marshaler, and text marshaler order. An empty name wins when its descriptor is present. A nil receiver or an all-absent descriptor returns the literal `unknown type`. The two theorems characterize the nil and non-nil cases with an independent ordered search over all seven optional name fields. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L663-L685) · [Lean model](../../../../lean/GoLean/Encoding/Gob/WireTypeString.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 513 deterministic profiles in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=wireType.string`. The Go fixture compares every seven-slot presence mask under four byte-name profiles and the nil receiver. The independent in-package control passed 44 calls, checking every ordered pair of present slots with both a raw-byte and an empty winning name, plus nil and all-absent receivers. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/wire-type-string/review`. All tests construct local metadata only. [Reviewer control](../../../../difftest/encoding/gob/wire-type-string/review/main.go)

Four separate Lean mutations failed kernel checking. Swapping the first two slots, skipping a present empty array name, and dropping the text marshaler slot failed the ordered-search theorem. Changing the fallback literal failed the nil and ordered-search theorems.

On 2026-12-03, the current scoped model, drivers, configuration, fixtures, and reviewer control matched the independently reviewed bytes. The exact replay again passed all 513 profiles and the control passed all 44 calls. The original precedence, empty-name, and fallback mutation conclusions still apply.

Evidence SHA-256: `f6330fef3d57651b1109a37d7a754c5c425a72c28fa22de4866ce18cc8349ffb`
