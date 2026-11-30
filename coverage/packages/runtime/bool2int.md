# Independent review of `runtime.bool2int`

**Verdict: FAITHFUL**

Evidence SHA-256: `d83debcfff99048a5cf7afdac2fc02918e8a157b11d62b4346c323a43f86dc45`

Go 1.27.0 reads the byte backing the Boolean through `unsafe.Pointer` and widens it to `int`. The Lean model represents that byte as `UInt8` and proves the result is zero for false and one for true. The comparison covers both well-formed Boolean inputs and exercises the actual private Go declaration through a test-only runtime bridge.

On darwin/arm64, `go run difftest/runtime/bool2int/check.go` matched both values. `go run difftest/runtime/bool2int/review/main.go` replayed the native and Lean values and rejected constant-zero on one input and inversion on both. The recorded scope covers the widened value. Forged representations and generated machine instructions are outside the claim.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
