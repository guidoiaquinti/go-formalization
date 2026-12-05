# Independent review of `go/types.assertSortedMethods`

**Verdict: FAITHFUL**

The pinned source declares the debug constant false. The first branch therefore panics with the literal outside-debug message for every list. The universal Lean equation gives that outcome without inspecting method identities. The exact differential passed 34 deterministic profiles. Debug builds and the unreachable sortedness check remain outside the claim. [Model](../../../../lean/GoLean/Go/Types/AssertSortedMethods.lean) · [Comparison](../../../../difftest/go/types/assert-sorted-methods/check.go)

Four independent controls verify the panic payload and unchanged input for nil, sorted, reversed, and duplicate method lists. Checking order before the debug guard fails the reversed case with a different panic. [Reviewer control](../../../../difftest/go/types/assert-sorted-methods/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=assertSortedMethods
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/assert-sorted-methods/review
```

Evidence SHA-256: `c2fc945bb93d2d8b1a49a64d3bcb8bd90cb43a2617b5abf476abc7e408b047a8`
