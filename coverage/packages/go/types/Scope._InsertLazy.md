# Independent review of `go/types.Scope._InsertLazy`

**Verdict: FAITHFUL**

A nil-valued initialized slot permits insertion. A pending lazy slot blocks insertion without running either callback. Native fixtures check the owner pointer, unchanged existing object, and unrelated binding.

Pinned Go 1.27.0 and compiled Lean agreed on 520 exhaustive fixture rows on darwin/arm64 across four declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/scope-lookup/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/scope-lookup/review`.

Evidence SHA-256: `2e432b2499e6045766374c083e02afec968398d9c1a4757c51805b1c71c4f242`
