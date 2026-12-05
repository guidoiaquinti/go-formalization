# Independent review of `go/types.objectKind`

**Verdict: FAITHFUL**

The registered equations characterize the exact category for each projected object tag, alias and parameter precedence, both receiver states, all variable kinds, and typed nils in categories that inspect metadata. The fixed tags also cover the nil-interface fallback and the result for typed nils that need no metadata. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/object.go#L680-L725) · [Lean model](../../../../lean/GoLean/Go/Types/ObjectKind.lean)

The differential check passed all 282 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64, including all 256 variable-kind encodings. Eleven reviewer cases use the actual checker to produce definitions for a parsed file. The named result and method witnesses distinguish the mutations that conflate results with parameters and methods with functions. The mutations also fail the variable-kind and function-outcome theorems, respectively. [Comparison](../../../../difftest/go/types/object-kind/check.go) · [Reviewer control](../../../../difftest/go/types/object-kind/review/main.go)

The review covers category selection given the projected metadata. Debug-only panic behavior, exact nil panic payload, and delegate implementation details are outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=objectKind
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/object-kind/review
```

Evidence SHA-256: `5c01b446dae6ab9e1bfb43b7e14bbf56c51eeee72b323b49bb05f307b7d134ff`
