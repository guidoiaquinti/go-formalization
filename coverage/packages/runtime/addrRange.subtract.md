# Independent review of `runtime.addrRange.subtract`

**Verdict: FAITHFUL**

Evidence SHA-256: `a0cae2c2d1c3e5a8c382282107bc7e46704253bd38ba5aeeda42d2fbea807232`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:60–71`. Returns the zero range for equality or full coverage, moves only the overlapping endpoint for partial coverage, and preserves both boundaries for touching ranges. The literal strict-interior check exits 2 with the pinned bad prune diagnostic.

On darwin/arm64, the targeted Lean build and all 60,285 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked 21 native cases and 42 Lean literal cases across two profiles, with 42 alternative receipts rejected. Native execution was arm64; amd64 offsets were replayed through Lean. [Independent control](../../../difftest/runtime/addr-range-mutations/review/main.go)
