# Independent review of `io.LimitedReader.Read`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,463 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by decrementing the remaining count by the request size.

The exhausted theorem fixes the no-call result and unchanged limit. The forwarding theorem specifies the exact capped request and preserves its delegated result while subtracting the count returned by the reader. Both hypotheses partition the modeled signed limit domain. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L472-L482) · [Lean model](../../../lean/GoLean/IO/LimitedReaderRead.lean)

The differential check passed all 50,463 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Five reviewer cases include exhausted and zero limits, a positive limit with an empty buffer, and short delegated reads with distinct errors and guarded buffers. Skipping the empty-buffer callback contradicted one case. Subtracting the requested count contradicted two cases. Both mutations broke the Lean forwarding theorem. [Comparison](../../../difftest/io/limited-reader-read/check.go) · [Reviewer control](../../../difftest/io/limited-reader-read/review/main.go)

The model projects compliant reads to their counts and errors. The native comparison also checks buffer contents and the callback's observed limit. Nil receivers, invalid counts, and concurrency are outside scope.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=LimitedReader.Read
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/limited-reader-read/review
```

Evidence SHA-256: `7dd419b8720ab333ba0d5f63bc0b939c74a1db09140402fb5c134e0140121cc5`
