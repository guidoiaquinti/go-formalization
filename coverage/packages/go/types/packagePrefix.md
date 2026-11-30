# Independent review of `go/types.packagePrefix`

**Verdict: FAITHFUL**

The controls verify fallback package path, callback suppression for nil, and no trailing dot when the callback returns an empty string.

Pinned Go 1.27.0 and compiled Lean agreed on 2,677 exhaustive fixture rows on darwin/arm64 across four declarations. Thirteen literal controls passed and rejected thirteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/package-format/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/package-format/review`.

Evidence SHA-256: `8fd0cd3cdb780d42e6ab592e8017fae47c9847bd68b58c0e248816870e7a5897`
