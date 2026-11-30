# Independent review of `runtime.fmax64`

**Verdict: FAITHFUL**

Evidence SHA-256: `6f1737c8f2545a394e783c8bc6ec8d1e89fe451280b19c4c09d026eaeb9b9753`

Reviewed pinned Go 1.27.0 `src/runtime/minmax.go:26`. The one-line wrapper delegates both binary64 operands to the generic maximum implementation. The Lean delegation theorem is tested by separate native calls for the concrete wrapper and the generic function instantiated with a named float type. Fixed controls include exact signaling NaN payload and sign, opposite signed zeros, and adjacent representable values that would collapse on conversion to float32.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/runtime/float-minmax` compared 576 fixed pairs and 60,000 sampled pairs per width at seeds 17, 2718 and 65537. The overlay calls both named generic instantiations and the concrete wrappers directly. `go run ./difftest/runtime/float-minmax/review` requires twelve independent literal pairs and rejects 48 altered storage words across the four columns. [Independent control](../../../../difftest/runtime/float-minmax/review/main.go)
