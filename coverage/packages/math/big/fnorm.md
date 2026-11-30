# Independent review of `math/big.fnorm`

**Verdict: FAITHFUL**

The pinned helper counts leading zeros in the nonzero top word and shifts the same window left only when needed. The literal control checks an already-normalized word, the maximal shift of a single unit and carry between two words. The native bridge checks both guard words.

The replay passed 61,538 shared pinned Go 1.27.0 fixtures on darwin/arm64 and 123,076 compiled Lean observations across both word widths. Seeds were 17, 2718 and 65537. The independent control passed five 64-bit native and ten Lean literal observations and rejected six altered expectations. The scoped kernel audit passed the registered properties. Scope covers functional behavior for ordinary magnitudes within the registered bounds. The nonempty precondition is observed for fnorm. [Independent control](../../../../difftest/math/big/mantissa/review/main.go)

Run the control with `go run ./difftest/math/big/mantissa/review`.

Evidence SHA-256: `4ba90ac2bd46f6d71e7d569ed07c6e519d6782fc4a3e1eefebe1f78f2c8a70b0`

I independently replayed 1,538 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `697c7ff039cbd82f07f462ca0d6facee66375b9e3deb86052a4635afcccf9ff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c65c03269c5eec460faf838c21ba4089e816fc89b844fff99db5d13bcd089a7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdd95a16379f79cce29a8ab6adf034d9b202d30f41e27ac05004b0cf5147fd59`.
