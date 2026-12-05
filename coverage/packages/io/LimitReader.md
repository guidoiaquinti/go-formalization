# Independent review of `io.LimitReader`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,420 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by clamping the initial remaining count to zero.

The two equations fix the initialized reader and signed limit independently of reader representation. The native comparison verifies fresh wrapper identity, exact interface preservation, and absence of reads before returning. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L458-L461) · [Lean model](../../../lean/GoLean/IO/LimitReader.lean)

The differential check passed all 50,420 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Ten independent constructions use a non-comparable slice reader and cross the signed endpoints, zero, and near-zero limits. Clamping negative limits disagreed on four controls and broke the Lean limit equation. [Comparison](../../../difftest/io/limit-reader/check.go) · [Reviewer control](../../../difftest/io/limit-reader/review/main.go)

The Lean state projects initialized fields. Allocation behavior and the absence of reads are checked natively. Later reads are outside scope.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=LimitReader
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/limit-reader/review
```

Evidence SHA-256: `d20ab41be94caadd38ed477ff3be9f4236f5da62206a0a8ff50ef889360c12db`
