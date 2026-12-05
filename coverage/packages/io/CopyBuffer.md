# Independent review of `io.CopyBuffer`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,464 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by rejecting nil scratch in place of a supplied empty slice.

The repaired dispatch theorem independently specifies every public combination of scratch presence and endpoint capability. A present empty slice panics before either fast path. Otherwise `WriterTo` takes precedence over `ReaderFrom`, and only the buffered route uses the supplied length or the ordinary 32 KiB default. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L398-L431) · [Lean model](../../../lean/GoLean/IO/Copy.lean)

The differential run passed all 50,464 profiles per public function on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. This includes 64 boundaries and 16,800 cases each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The five existing independent controls passed, covering fast-path precedence, empty scratch rejection, nil scratch allocation, and supplied scratch reuse. [Comparison](../../../difftest/io/copy-dispatch/check.go) · [Reviewer control](../../../difftest/io/copy-dispatch/review/main.go)

The earlier review was **HOLLOW**. Redirecting valid nonempty scratch from `WriterTo` to `ReaderFrom` had built with every original theorem and failed control row 1. That mutation now fails the repaired dispatch theorem. Changing the ordinary nil-scratch size to one also fails the theorem.

The comparison covers default allocation for ordinary buffered readers. LimitedReader-specific sizing and delegated copy internals are outside this review.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=CopyBuffer
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/copy-dispatch/review
```

Evidence SHA-256: `ca031c32ac50ff34cee4d1450f828232ec7d7aed7fa3a2dd08718545d4b2e024`
