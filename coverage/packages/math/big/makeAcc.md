# Independent review of `math/big.makeAcc`

**Verdict: FAITHFUL**

The source returns Above for true and Below for false. The native and Lean controls check the exact numeric values, excluding Exact in either case.

The replay passed 61,538 shared pinned Go 1.27.0 fixtures on darwin/arm64 and 123,076 compiled Lean observations across both word widths. Seeds were 17, 2718 and 65537. The independent control passed five 64-bit native and ten Lean literal observations and rejected six altered expectations. The scoped kernel audit passed the registered properties. Scope covers functional behavior for ordinary magnitudes within the registered bounds. The nonempty precondition is observed for fnorm. [Independent control](../../../../difftest/math/big/mantissa/review/main.go)

Run the control with `go run ./difftest/math/big/mantissa/review`.

Evidence SHA-256: `3d90ea62c0548cb46bf7199e7475782636e42829d49af96396d63515da707265`

I independently replayed 1,538 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `39893e64f53d275b7e026100640ab0610592e8439487859eb77edb4fc10d4ec3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `476d6dee89961eab4eb1a9db63dab88c0b8186776161d0ea5de9158756e89ca8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2123b983b9d88a365e683f9b87ec5c2c9cd7e94ef8fbc3a725d6c9627f7bcfb6`.
