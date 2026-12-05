# Independent review of `go/types.Checker.singleIndex`

**Verdict: FAITHFUL**

Evidence SHA-256: `522e080dad17500683710428fe46a9f47137306b247533d2c3056173975703d8`

The pinned checker branches on the length of the already parsed index list. An empty list reports `InvalidSyntaxTree` at the original expression and returns nil. One index returns its original AST node without a diagnostic. At least two indexes report `InvalidIndex` at the second node but still return the original first node. The three Lean theorems establish those outcomes, preserve the first node identifier, and quantify over an arbitrary remaining tail.

The native Go 1.27.0 darwin/arm64 comparison passed all 2,808 deterministic profiles. It calls the exact declaration through a same-package overlay, checks pointer identity and the diagnostic code and offsets, and checks that the original wrapper is preserved. The claim excludes expression type checking and generic instantiation.

The runnable reviewer control parses a multiline expression with a Unicode base, a comment before the second index, a qualified type within the second index, and a trailing comma. It asserts the diagnostic start, end and primary position as independent literal byte offsets. Nil and nonnil empty wrapper slices must diagnose the whole expression; one index must be silent; four indexes must diagnose the second, preserving the original first pointer for both nonempty cases. A temporary model mutation using the first index's span for an additional-index error was rejected by the registered theorem.

Run `make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.singleIndex` and `go run difftest/go/types/checker-single-index/review/main.go`.
