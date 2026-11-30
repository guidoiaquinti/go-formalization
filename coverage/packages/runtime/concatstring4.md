# Independent review of `runtime.concatstring4`

**Verdict: FAITHFUL**

Evidence SHA-256: `9d9b525b35df99184a326a07203cbfaeefd79dc55991ed2d07d870fa5b0e3ff4`

Reviewed pinned Go 1.27.0 `src/runtime/string.go:74`. The wrapper lists all 4 operands in input order and forwards the original buffer to concatstrings. The native overlay calls the declaration directly. Independent cases use distinct positive operands for ordering and verify empty, sole nonempty, 32-byte and 33-byte cases with the scratch and fallback observations.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/runtime/concat` matched 601,304 direct rows across ten declarations, with 60,000 sampled rows per declaration at seeds 17, 2718 and 65537. `go run ./difftest/runtime/concat/review` independently checks sixty fixed rows and rejects sixty altered outcomes. [Independent control](../../../../difftest/runtime/concat/review/main.go)
