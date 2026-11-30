# Independent review of `runtime.makeslicecopy`

**Verdict: FAITHFUL**

Literal cases distinguish a truncated source from a longer destination padded with zeros or nil. An invalid negative length still raises the length error for zero-width elements. The native bridge checks exact source pointer identity and storage freshness where positive storage is allocated.

Pinned Go 1.27.0 and compiled Lean agreed on 230 boundary and 180,036 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64 across six declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/slice-allocation/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/slice-allocation/review`.

Evidence SHA-256: `d4b390cb79cce3a1a7dc2434854406ba029ebabb73970ae488fece69dd6eb589`
