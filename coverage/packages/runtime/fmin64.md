# Independent review of `runtime.fmin64`

**Verdict: FAITHFUL**

Evidence SHA-256: `2c454d3347c930190490e6e37c8b5189dd417e2b5d1bd6fb309b03b8e8dd4dc9`

Reviewed pinned Go 1.27.0 `src/runtime/minmax.go:24`. The one-line wrapper delegates both binary64 operands to the generic minimum implementation. The Lean delegation theorem is tested by separate native calls for the concrete wrapper and the generic function instantiated with a named float type. Fixed controls include exact signaling NaN payload and sign, opposite signed zeros, and adjacent representable values that would collapse on conversion to float32.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/runtime/float-minmax` compared 576 fixed pairs and 60,000 sampled pairs per width at seeds 17, 2718 and 65537. The overlay calls both named generic instantiations and the concrete wrappers directly. `go run ./difftest/runtime/float-minmax/review` requires twelve independent literal pairs and rejects 48 altered storage words across the four columns. [Independent control](../../../../difftest/runtime/float-minmax/review/main.go)
