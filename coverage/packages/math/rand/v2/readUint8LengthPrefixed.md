# Independent review of `math/rand/v2.readUint8LengthPrefixed`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/ChaChaFraming.lean) · [Comparison](../../../../../difftest/math/rand/v2/chacha-framing/check.go)

Evidence SHA-256: `be50dfa49097e66ee98f6682567e494d3b0225c39c0e3dfaa2aada47c3839ad5`

The pinned expression adds one at byte width. A sole 255 byte therefore reaches the reversed slice bounds and panics, while a sole 254 byte returns failure. The reviewer control rejects widening before addition and checks that a zero-length payload and its remainder are nonnil views with the source capacity after the length byte.

The targeted Lean build, independent control and replay of 61,028 Go 1.27.0 darwin/arm64 observations passed. Random seeds were 17, 2718 and 65537.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
