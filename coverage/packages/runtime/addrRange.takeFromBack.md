# Independent review of `runtime.addrRange.takeFromBack`

**Verdict: FAITHFUL**

Evidence SHA-256: `6667b8331e91b64e38d50bafff776db3ce4a92aa409d22265cc0af3fc8347383`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:88–95`. Subtracts the length before aligning downward and compares the aligned endpoint against the original base. The literals distinguish failure without mutation, aligned zero-length success and underflow on the flat profile.

On darwin/arm64, the targeted Lean build and all 60,285 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked 21 native cases and 42 Lean literal cases across two profiles, with 42 alternative receipts rejected. Native execution was arm64; amd64 offsets were replayed through Lean. [Independent control](../../../difftest/runtime/addr-range-mutations/review/main.go)
