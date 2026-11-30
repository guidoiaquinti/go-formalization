# Independent review of `math/big.msb32`

**Verdict: FAITHFUL**

The source returns the entire top word on a 32-bit build, the upper half of the top word on a 64-bit build, and zero when the mantissa is empty. Both width profiles are checked in Lean.

The replay passed 61,538 shared pinned Go 1.27.0 fixtures on darwin/arm64 and 123,076 compiled Lean observations across both word widths. Seeds were 17, 2718 and 65537. The independent control passed five 64-bit native and ten Lean literal observations and rejected six altered expectations. The scoped kernel audit passed the registered properties. Scope covers functional behavior for ordinary magnitudes within the registered bounds. The nonempty precondition is observed for fnorm. [Independent control](../../../../difftest/math/big/mantissa/review/main.go)

Run the control with `go run ./difftest/math/big/mantissa/review`.

Evidence SHA-256: `7d8ab8de2d47fc522215b70905d2a095cd3c3b03ce02c8b72fa23ee89b56e9ce`

I independently replayed 1,538 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `5c19278e14be33ed40e3e4e084fc918ec89fb3020069f8bdbac51ea7b17c440d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bffbe33c82b29a5acc627ccc7424d0fb35b59aa52aa18d620fadd5c34587a4a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94aa0a59c41d89b1453ba6e427b90b074e90e4f67c823273944bc87879d46459`.
