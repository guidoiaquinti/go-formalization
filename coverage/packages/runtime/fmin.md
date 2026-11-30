# Independent review of `runtime.fmin`

**Verdict: FAITHFUL**

Evidence SHA-256: `cd7463cfb1fe1d780eba4620dc09ee0d92d2f278a2ee53148312ee2c4e7425eb`

Reviewed pinned Go 1.27.0 `src/runtime/minmax.go:30`. The model follows the source comparison and branch order for both generic widths. The right NaN wins when both NaNs are present, and when only the left is NaN its exact word is returned. OR of the zero storage words preserves a negative sign if either input is negative. The fixed controls distinguish reversed NaN precedence and canonicalized zero.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/runtime/float-minmax` compared 576 fixed pairs and 60,000 sampled pairs per width at seeds 17, 2718 and 65537. The overlay calls both named generic instantiations and the concrete wrappers directly. `go run ./difftest/runtime/float-minmax/review` requires twelve independent literal pairs and rejects 48 altered storage words across the four columns. [Independent control](../../../../difftest/runtime/float-minmax/review/main.go)
