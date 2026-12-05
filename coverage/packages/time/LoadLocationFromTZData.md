# Independent review of `time.LoadLocationFromTZData`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TZif.lean) · [Comparison](../../../difftest/time/tzif/check.go)

Evidence SHA-256: `e0c27dd5b6295c9761d7a1d0748a1d4e207ef7f46a1b52de697f95c3f844d160`

The pinned parser skips the second magic prefix and consumes its independent counts and signed 64-bit payload. A literal two-section fixture rejects revalidating the skipped magic or narrowing the transition to signed 32 bits. An invalid zone index must return the exact malformed sentinel. Fixed-zone fixtures distinguish the default transition, extension folding, and cache reuse versus synthesized zones.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 72,942 rows, including 12,942 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Five fixed reviewer fixtures rejected five altered observations. Cache observations use the synthetic pinned clock; bounded dimensions exclude native allocation overflow and AIX name overrides.
