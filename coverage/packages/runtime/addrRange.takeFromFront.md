# Independent review of `runtime.addrRange.takeFromFront`

**Verdict: FAITHFUL**

Evidence SHA-256: `12348010668059bf6082c64dc53f647352a54487dc4ff58ea992aae2632317e3`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:76–83`. Aligns the raw base upward, adds the length with word wrap, and uses the resulting endpoint for the limit check. Literal cases distinguish exact fit from failure and verify zero-length and wrapping requests.

On darwin/arm64, the targeted Lean build and all 60,285 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked 21 native cases and 42 Lean literal cases across two profiles, with 42 alternative receipts rejected. Native execution was arm64; amd64 offsets were replayed through Lean. [Independent control](../../../difftest/runtime/addr-range-mutations/review/main.go)
