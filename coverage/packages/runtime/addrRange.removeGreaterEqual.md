# Independent review of `runtime.addrRange.removeGreaterEqual`

**Verdict: FAITHFUL**

Evidence SHA-256: `16d386104bd4d95e5e56a64b1829e08c0807637e70c53606ea1ef35acc8d2ce1`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:99–106`. Compares the cut in arena-offset order. The native cases distinguish before, equal and strictly inside each endpoint and preserve half-open limit semantics.

On darwin/arm64, the targeted Lean build and all 60,285 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked 21 native cases and 42 Lean literal cases across two profiles, with 42 alternative receipts rejected. Native execution was arm64; amd64 offsets were replayed through Lean. [Independent control](../../../difftest/runtime/addr-range-mutations/review/main.go)
