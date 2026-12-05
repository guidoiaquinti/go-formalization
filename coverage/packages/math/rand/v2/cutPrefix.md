# Independent review of `math/rand/v2.cutPrefix`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/ChaChaFraming.lean) · [Comparison](../../../../../difftest/math/rand/v2/chacha-framing/check.go)

Evidence SHA-256: `ae164ff98f4ea03f091fd1312ed528b93c5f80f5cd3c011f423643fddca6802c`

The pinned function tests the prefix length and compares the exact bytes before either returning the original slice or taking its suffix. The Lean slice descriptor captures nilness and remaining capacity. The reviewer test mutates the returned suffix and confirms it shares the original backing, then checks that a mismatch preserves the original starting address. A same-capacity copied suffix fails the mutation observation.

The targeted Lean build, independent control and replay of 61,028 Go 1.27.0 darwin/arm64 observations passed. Random seeds were 17, 2718 and 65537.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
