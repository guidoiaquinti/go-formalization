# Independent review of `go/types.unifier.String`

**Verdict: FAITHFUL**

The pinned method sorts the handle map keys by type-parameter creation ID. It emits each key in that order and dereferences the current type handle for the value. The default type writer emits `<nil>` for an unset handle. The `ordered_frame` theorem specifies the complete text from a sorted permutation of all projected bindings, and `empty` specifies the zero-entry text. Genuine type-parameter IDs are distinct, so duplicate spellings are preserved independently in an unambiguous ascending ID order. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/go/types/unify.go#L155-L183) · [Lean model](../../../../lean/GoLean/Go/Types/UnifierString.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 36,748 deterministic profiles in `make diff TARGET=go/types PACKAGE=go/types SYMBOL=unifier.String`. This includes all ordered subsets of four descriptors and products of six inferred choices per subset, zero value, and an assignment through a shared handle. The independent control passed 13 native calls covering deliberately reversed source positions, duplicate parameter names, current values through nonadjacent shared keys, a separate handle with an equal type before reassignment, preservation of handle bindings, and empty state. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/unifier-string/review`. [Reviewer control](../../../../difftest/go/types/unifier-string/review/main.go)

Three separate Lean mutations failed kernel checking. Sorting descending failed the proof of ascending order. Changing the nil text failed the per-entry framing bridge. Dropping the space after joins failed the full rendering equality. Handle mechanics and arbitrary delegated type rendering are outside kernel scope and exercised by the native fixtures only within their registered domain.

Evidence SHA-256: `e790aea8f9e61a6c00ce62fa580e6ece95be0da755f3ad5a88457679ad5c75f4`
