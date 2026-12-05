# Independent review of `runtime.funcNameForPrint`

**Verdict: FAITHFUL**

Evidence SHA-256: `70e4c7315f2b2136d5806a931b974c11af1ee9980b371fb269ce777d6ac9cc38`

The pinned source concatenates the pieces returned by `funcNamePiecesForPrint`. Within the claim's scope of zero to two balanced outer groups, the depth scanner and the source preserve outside text and replace each outer group once. The bracket-free theorem covers zero groups. The repaired proofs use a grammar for balanced bodies and show that scanning a complete balanced body at positive depth restores the starting depth. The public nested and two-group theorems use that result to produce the ellipses and preserve the literal surrounding text. Malformed brackets, more than two outer groups and invalid UTF-8 are outside scope.

The exact differential passed 60,123 inputs on Go 1.27.0 darwin/arm64. This includes 120 fixed text cases, three function names from runtime metadata, and three groups of 20,000 names from PCG seed pairs `(17,0)`, `(103,0)`, and `(2027,0)`.

The earlier review found that replacing `formatName (depth + 1) tail` with `formatName depth tail` preserved both original proofs. The differential rejected the result at row 3, `[go.shape.[]int]`, where the mutation leaked `int` after the ellipsis. Repeating the mutation after the repair failed to build the balanced-body proof at the nested group induction step.

The independent Go control calls the exact declaration through the same test-only runtime bridge. It verifies two nested outer groups with non-ASCII surrounding text, adjacent balanced groups, a nested slice type and the unparameterized `runtime.gopanic` spelling. It also checks a genuine compiler name generated from `reviewNestedName[map[string][]int]`, requiring that the raw metadata contain nested brackets and that the printed result have exactly one ellipsis.

Run `make diff TARGET=runtime PACKAGE=runtime SYMBOL=funcNameForPrint` and `go run difftest/runtime/function-name/review/main.go`.
