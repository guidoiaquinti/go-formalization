# Independent review of `math/big.msb64`

**Verdict: FAITHFUL**

The source returns the top 64-bit word or uses up to two 32-bit words, padding the lower half for a single 32-bit word. The independent control checks the padding distinction and two-word extraction in Lean.

The replay passed 61,538 shared pinned Go 1.27.0 fixtures on darwin/arm64 and 123,076 compiled Lean observations across both word widths. Seeds were 17, 2718 and 65537. The independent control passed five 64-bit native and ten Lean literal observations and rejected six altered expectations. The scoped kernel audit passed the registered properties. Scope covers functional behavior for ordinary magnitudes within the registered bounds. The nonempty precondition is observed for fnorm. [Independent control](../../../../difftest/math/big/mantissa/review/main.go)

Run the control with `go run ./difftest/math/big/mantissa/review`.

Evidence SHA-256: `b42fec9fd0457ed55e506a942cd40d5ef0eae1719724038cf1713612fc2c48d7`

I independently replayed 1,538 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `07d26654d1617625578f749076c0b4c86a2e19327bf21a3162465094cfe2295f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c286ecd9f03b272d19ce7a7c947e47c1845ceec2fa6d44b2ce6803c6b6376e9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44fad7347b38d0d2f05014df65f99abfde39e1ad048c37037734ca4c31bebcb7`.
