# Independent review of `runtime.fmax`

**Verdict: FAITHFUL**

Evidence SHA-256: `9b4101836b93fb8a9346030b12f19715b4983726ecc812220fb1d73ce209288d`

Reviewed pinned Go 1.27.0 `src/runtime/minmax.go:42`. The model follows the source comparison and branch order for both generic widths. The right NaN wins over all other values and the comparison does not change its payload or sign. AND of the zero storage words preserves a negative sign only when both inputs are negative. The fixed controls distinguish signaling NaN from its quieted word and negative zero from the correct positive zero.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/runtime/float-minmax` compared 576 fixed pairs and 60,000 sampled pairs per width at seeds 17, 2718 and 65537. The overlay calls both named generic instantiations and the concrete wrappers directly. `go run ./difftest/runtime/float-minmax/review` requires twelve independent literal pairs and rejects 48 altered storage words across the four columns. [Independent control](../../../../difftest/runtime/float-minmax/review/main.go)
