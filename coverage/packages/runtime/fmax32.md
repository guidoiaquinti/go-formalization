# Independent review of `runtime.fmax32`

**Verdict: FAITHFUL**

Evidence SHA-256: `6ddfd3111f89b278f5a143524df75ffc0643a3b36f4dfade628f65bc593201bd`

Reviewed pinned Go 1.27.0 `src/runtime/minmax.go:25`. The one-line wrapper delegates both binary32 operands to the generic maximum implementation. The Lean delegation theorem is tested by separate native calls for the concrete wrapper and the generic function instantiated with a named float type. Fixed controls include exact signaling NaN payload and sign, opposite signed zeros, and a subnormal compared with the smallest normal.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/runtime/float-minmax` compared 576 fixed pairs and 60,000 sampled pairs per width at seeds 17, 2718 and 65537. The overlay calls both named generic instantiations and the concrete wrappers directly. `go run ./difftest/runtime/float-minmax/review` requires twelve independent literal pairs and rejects 48 altered storage words across the four columns. [Independent control](../../../../difftest/runtime/float-minmax/review/main.go)
